// Package redisclient 负责 String, Hash, List, Set, ZSet 等 5 种核心数据类型的值读取与原地修改
package redisclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/redis/go-redis/v9"
)

// handleGetKey 获取单个 Key 的类型、TTL 及完整值（支持 Stream、二进制探测与大 Key 安全截断标志）
func (t *Tool) handleGetKey(ctx context.Context, key string) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}

	if key == "" {
		return nil, errors.New("请指定待查询的 Key")
	}

	// 1. 获取类型
	kType, err := client.Type(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("获取 Key 类型失败: %w", err)
	}
	if kType == "none" {
		return map[string]any{
			"exists": false,
			"key":    key,
		}, nil
	}

	// 2. 获取 TTL
	ttlDur, _ := client.TTL(ctx, key).Result()
	var ttlSec int64 = -1
	if ttlDur == -1*time.Nanosecond {
		ttlSec = -1
	} else if ttlDur == -2*time.Nanosecond {
		ttlSec = -2
	} else {
		ttlSec = int64(ttlDur.Seconds())
	}

	res := map[string]any{
		"exists":    true,
		"key":       key,
		"type":      kType,
		"ttl":       ttlSec,
		"truncated": false,
	}

	// 3. 按类型分别读取值
	switch kType {
	case "string":
		val, err := client.Get(ctx, key).Result()
		if err != nil && err != redis.Nil {
			return nil, fmt.Errorf("读取 String 失败: %w", err)
		}
		res["value"] = val
		res["size"] = len(val)
		res["isBinary"] = isBinaryString(val)

	case "hash":
		hlen, _ := client.HLen(ctx, key).Result()
		res["size"] = hlen
		if hlen > 500 {
			// 大 Hash 安全保护：分批 HSCAN 读取前 500 项，防止阻塞单线程
			fields, _, err := client.HScan(ctx, key, 0, "*", 500).Result()
			if err != nil {
				return nil, fmt.Errorf("读取 Hash 失败: %w", err)
			}
			m := make(map[string]string)
			for i := 0; i+1 < len(fields); i += 2 {
				m[fields[i]] = fields[i+1]
			}
			res["value"] = m
			res["truncated"] = true
		} else {
			val, err := client.HGetAll(ctx, key).Result()
			if err != nil {
				return nil, fmt.Errorf("读取 Hash 失败: %w", err)
			}
			res["value"] = val
		}

	case "list":
		length, _ := client.LLen(ctx, key).Result()
		// 默认加载前 200 项
		val, err := client.LRange(ctx, key, 0, 199).Result()
		if err != nil {
			return nil, fmt.Errorf("读取 List 失败: %w", err)
		}
		res["value"] = val
		res["size"] = length
		res["truncated"] = length > 200

	case "set":
		card, _ := client.SCard(ctx, key).Result()
		res["size"] = card
		if card > 500 {
			members, _, err := client.SScan(ctx, key, 0, "*", 500).Result()
			if err != nil {
				return nil, fmt.Errorf("读取 Set 失败: %w", err)
			}
			res["value"] = members
			res["truncated"] = true
		} else {
			val, err := client.SMembers(ctx, key).Result()
			if err != nil {
				return nil, fmt.Errorf("读取 Set 失败: %w", err)
			}
			res["value"] = val
		}

	case "zset":
		card, _ := client.ZCard(ctx, key).Result()
		zVals, err := client.ZRangeWithScores(ctx, key, 0, 199).Result()
		if err != nil {
			return nil, fmt.Errorf("读取 ZSet 失败: %w", err)
		}
		members := make([]ZSetMember, len(zVals))
		for i, zv := range zVals {
			members[i] = ZSetMember{
				Member: fmt.Sprint(zv.Member),
				Score:  zv.Score,
			}
		}
		res["value"] = members
		res["size"] = card
		res["truncated"] = card > 200

	case "stream":
		xlen, _ := client.XLen(ctx, key).Result()
		res["size"] = xlen
		entries, err := client.XRevRangeN(ctx, key, "+", "-", 100).Result()
		if err != nil {
			return nil, fmt.Errorf("读取 Stream 失败: %w", err)
		}
		streamList := make([]map[string]any, len(entries))
		for i, e := range entries {
			streamList[i] = map[string]any{
				"id":     e.ID,
				"values": e.Values,
			}
		}
		res["value"] = streamList
		res["truncated"] = xlen > 100

	default:
		res["value"] = fmt.Sprintf("暂不支持直接展示该类型: %s", kType)
		res["size"] = 0
	}

	return res, nil
}

// handleSetKey 保存或新建指定类型的 Key（具备 TTL 继承保护、Hash 增量更新与集合截断覆盖拦截）
func (t *Tool) handleSetKey(ctx context.Context, req RequestPayload) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}

	key := req.Key
	if key == "" {
		return nil, errors.New("Key 不能为空")
	}

	// 提前读取当前已有 TTL，以便在未指定新 TTL 时予以保留
	oldTTL, _ := client.TTL(ctx, key).Result()
	var preservedTTL time.Duration
	if oldTTL > 0 {
		preservedTTL = oldTTL
	}

	switch req.Type {
	case "string":
		strVal := fmt.Sprint(req.Value)
		var exp time.Duration
		if req.TTL > 0 {
			exp = time.Duration(req.TTL) * time.Second
		} else if req.TTL == 0 && preservedTTL > 0 {
			// 保留原有过期时间，避免普通文本保存将 TTL 冲掉
			exp = preservedTTL
		}
		if err := client.Set(ctx, key, strVal, exp).Err(); err != nil {
			return nil, fmt.Errorf("写入 String 失败: %w", err)
		}

	case "hash":
		dataBytes, _ := json.Marshal(req.Value)
		var hashData map[string]any
		if err := json.Unmarshal(dataBytes, &hashData); err != nil {
			return nil, fmt.Errorf("解析 Hash 数据失败: %w", err)
		}
		if len(hashData) == 0 {
			return nil, errors.New("Hash 数据不能为空")
		}

		// 增量比较：只 HDEL 删除已被移除的字段，HSET 新增/修改字段，保留原 TTL 和未涉及的字段
		existingFields, _ := client.HKeys(ctx, key).Result()
		delFields := make([]string, 0)
		for _, ef := range existingFields {
			if _, ok := hashData[ef]; !ok {
				delFields = append(delFields, ef)
			}
		}

		pipe := client.Pipeline()
		if len(delFields) > 0 {
			pipe.HDel(ctx, key, delFields...)
		}
		pipe.HSet(ctx, key, hashData)
		if req.TTL > 0 {
			pipe.Expire(ctx, key, time.Duration(req.TTL)*time.Second)
		} else if req.TTL == 0 && preservedTTL > 0 {
			pipe.Expire(ctx, key, preservedTTL)
		} else if req.TTL < 0 && preservedTTL > 0 {
			// 显式传入负数表示设为永久：Hash 增量写入不会清除旧过期时间，需主动 PERSIST
			pipe.Persist(ctx, key)
		}
		if _, err := pipe.Exec(ctx); err != nil {
			return nil, fmt.Errorf("写入 Hash 失败: %w", err)
		}

	case "list":
		dataBytes, _ := json.Marshal(req.Value)
		var listData []string
		if err := json.Unmarshal(dataBytes, &listData); err != nil {
			return nil, fmt.Errorf("解析 List 数据失败: %w", err)
		}

		currentLen, _ := client.LLen(ctx, key).Result()
		if currentLen > int64(len(listData)) && !req.Force {
			return nil, fmt.Errorf("数据安全拦截：当前 List 共有 %d 项，但提交列表仅 %d 项。直接保存将导致未展示数据永久丢失！如确需截断覆盖，请确认强制保存", currentLen, len(listData))
		}

		pipe := client.Pipeline()
		pipe.Del(ctx, key)
		if len(listData) > 0 {
			for _, item := range listData {
				pipe.RPush(ctx, key, item)
			}
		}
		if req.TTL > 0 {
			pipe.Expire(ctx, key, time.Duration(req.TTL)*time.Second)
		} else if req.TTL == 0 && preservedTTL > 0 {
			pipe.Expire(ctx, key, preservedTTL)
		}
		if _, err := pipe.Exec(ctx); err != nil {
			return nil, fmt.Errorf("写入 List 失败: %w", err)
		}

	case "set":
		dataBytes, _ := json.Marshal(req.Value)
		var setData []string
		if err := json.Unmarshal(dataBytes, &setData); err != nil {
			return nil, fmt.Errorf("解析 Set 数据失败: %w", err)
		}

		currentCard, _ := client.SCard(ctx, key).Result()
		if currentCard > int64(len(setData)) && !req.Force {
			return nil, fmt.Errorf("数据安全拦截：当前 Set 共有 %d 个成员，提交仅包含 %d 个。直接保存将导致未展示成员丢失！如确需覆盖，请确认强制保存", currentCard, len(setData))
		}

		pipe := client.Pipeline()
		pipe.Del(ctx, key)
		if len(setData) > 0 {
			pipe.SAdd(ctx, key, setData)
		}
		if req.TTL > 0 {
			pipe.Expire(ctx, key, time.Duration(req.TTL)*time.Second)
		} else if req.TTL == 0 && preservedTTL > 0 {
			pipe.Expire(ctx, key, preservedTTL)
		}
		if _, err := pipe.Exec(ctx); err != nil {
			return nil, fmt.Errorf("写入 Set 失败: %w", err)
		}

	case "zset":
		dataBytes, _ := json.Marshal(req.Value)
		var zsetData []ZSetMember
		if err := json.Unmarshal(dataBytes, &zsetData); err != nil {
			return nil, fmt.Errorf("解析 ZSet 数据失败: %w", err)
		}

		currentCard, _ := client.ZCard(ctx, key).Result()
		if currentCard > int64(len(zsetData)) && !req.Force {
			return nil, fmt.Errorf("数据安全拦截：当前 ZSet 共有 %d 个成员，提交仅包含 %d 个。直接保存将导致未展示成员丢失！如确需覆盖，请确认强制保存", currentCard, len(zsetData))
		}

		pipe := client.Pipeline()
		pipe.Del(ctx, key)
		if len(zsetData) > 0 {
			zItems := make([]redis.Z, len(zsetData))
			for i, zm := range zsetData {
				zItems[i] = redis.Z{
					Score:  zm.Score,
					Member: zm.Member,
				}
			}
			pipe.ZAdd(ctx, key, zItems...)
		}
		if req.TTL > 0 {
			pipe.Expire(ctx, key, time.Duration(req.TTL)*time.Second)
		} else if req.TTL == 0 && preservedTTL > 0 {
			pipe.Expire(ctx, key, preservedTTL)
		}
		if _, err := pipe.Exec(ctx); err != nil {
			return nil, fmt.Errorf("写入 ZSet 失败: %w", err)
		}

	default:
		return nil, fmt.Errorf("不支持直接设置该数据类型: %s", req.Type)
	}

	return map[string]any{"success": true, "key": key}, nil
}

// handleDelKeys 删除一个或多个 Key
func (t *Tool) handleDelKeys(ctx context.Context, keys []string) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}
	if len(keys) == 0 {
		return map[string]any{"deleted": 0}, nil
	}

	n, err := client.Del(ctx, keys...).Result()
	if err != nil {
		return nil, fmt.Errorf("删除 Key 失败: %w", err)
	}
	return map[string]any{"deleted": n}, nil
}

// handleSetTTL 设置或取消 Key 过期时间
func (t *Tool) handleSetTTL(ctx context.Context, key string, ttl int64) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}

	if key == "" {
		return nil, errors.New("Key 不能为空")
	}

	if ttl == 0 {
		// Redis 的 EXPIRE key 0 会立即删除 Key，必须拦截避免误操作
		return nil, errors.New("TTL 不能为 0（EXPIRE 0 会立即删除 Key）；如需设为永久请使用 -1")
	}

	if ttl < 0 {
		// 取消过期时间，设为持久化
		ok, err := client.Persist(ctx, key).Result()
		if err != nil {
			return nil, fmt.Errorf("持久化 Key 失败: %w", err)
		}
		if !ok {
			// PERSIST 对「已永久」和「Key 不存在」均返回 0，用 EXISTS 区分，避免已永久 Key 被误报失败
			if exists, existErr := client.Exists(ctx, key).Result(); existErr == nil && exists > 0 {
				ok = true
			}
		}
		return map[string]any{"success": ok, "ttl": -1}, nil
	}

	ok, err := client.Expire(ctx, key, time.Duration(ttl)*time.Second).Result()
	if err != nil {
		return nil, fmt.Errorf("设置 TTL 失败: %w", err)
	}
	return map[string]any{"success": ok, "ttl": ttl}, nil
}

// handleRenameKey 重命名 Key
func (t *Tool) handleRenameKey(ctx context.Context, oldKey, newKey string) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}
	if oldKey == "" || newKey == "" {
		return nil, errors.New("原 Key 与新 Key 均不能为空")
	}

	if err := client.Rename(ctx, oldKey, newKey).Err(); err != nil {
		return nil, fmt.Errorf("重命名失败: %w", err)
	}
	return map[string]any{"success": true, "key": newKey}, nil
}

// isBinaryString 探测字符串是否包含非法 UTF-8 或二进制控制字符
func isBinaryString(s string) bool {
	if !utf8.ValidString(s) {
		return true
	}
	for _, r := range s {
		if r == 0 || (r < 32 && r != '\t' && r != '\n' && r != '\r') {
			return true
		}
	}
	return false
}
