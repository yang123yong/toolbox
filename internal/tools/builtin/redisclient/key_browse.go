// Package redisclient 负责基于 SCAN 的分批键空间检索、Key 过滤与键前缀目录树结构构建
package redisclient

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// handleScanKeys 使用游标分批安全扫描 Key（带通配符时自动进行多轮迭代避免空返回）
func (t *Tool) handleScanKeys(ctx context.Context, cursor uint64, pattern string, count int64) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}

	if pattern == "" {
		pattern = "*"
	}
	if count <= 0 {
		count = 200
	}

	var allKeys []string
	nextCursor := cursor
	iterations := 0
	maxIterations := 5

	for {
		keys, cur, err := client.Scan(ctx, nextCursor, pattern, count).Result()
		if err != nil {
			return nil, fmt.Errorf("执行 SCAN 失败: %w", err)
		}
		allKeys = append(allKeys, keys...)
		nextCursor = cur
		iterations++

		// 游标归零、已收集到指定数量、或者默认通配符(*)仅单次、或达到最大迭代轮次，退出
		if nextCursor == 0 || len(allKeys) >= int(count) || pattern == "*" || iterations >= maxIterations {
			break
		}
	}

	if len(allKeys) == 0 {
		return map[string]any{
			"cursor": nextCursor,
			"keys":   []KeyItem{},
			"total":  0,
		}, nil
	}

	// 并行流水线获取每个 Key 的类型和 TTL
	pipe := client.Pipeline()
	typeCmds := make([]*redis.StatusCmd, len(allKeys))
	ttlCmds := make([]*redis.DurationCmd, len(allKeys))

	for i, k := range allKeys {
		typeCmds[i] = pipe.Type(ctx, k)
		ttlCmds[i] = pipe.TTL(ctx, k)
	}

	_, _ = pipe.Exec(ctx)

	items := make([]KeyItem, 0, len(allKeys))
	for i, k := range allKeys {
		kType := "unknown"
		if tc := typeCmds[i]; tc != nil && tc.Err() == nil {
			kType = tc.Val()
		}

		var ttlSec int64 = -1
		if tt := ttlCmds[i]; tt != nil && tt.Err() == nil {
			dur := tt.Val()
			if dur == -1*time.Nanosecond {
				ttlSec = -1
			} else if dur == -2*time.Nanosecond {
				ttlSec = -2
			} else {
				ttlSec = int64(dur.Seconds())
			}
		}

		items = append(items, KeyItem{
			Key:  k,
			Type: kType,
			TTL:  ttlSec,
		})
	}

	return map[string]any{
		"cursor": nextCursor,
		"keys":   items,
		"total":  len(items),
	}, nil
}
