// Package redisclient 提供「Redis 客户端与调试工具」内置模块：
//
//   - 支持 Standalone Redis 实例连接、密码与 ACL 用户鉴权、TLS 安全加密与多 DB 切换
//   - 基于 SCAN 游标安全分批扫描 Key，杜绝 KEYS * 导致的线上性能抖动
//   - 支持 5 大核心数据结构（String / Hash / List / Set / ZSet）的结构化查看与编辑修改
//   - 支持 TTL 倒计时与过期控制、Key 重命名与批量删除
//   - 提供内置交互式 CLI 控制台，支持原始 Redis 命令即时执行
package redisclient

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"toolbox/internal/tools"
)

const ToolID = "redis-client"

// Action 常量定义
const (
	ActionStatus       = "status"
	ActionConnect      = "connect"
	ActionTestConnect  = "test-connect"
	ActionDisconnect   = "disconnect"
	ActionListDBs      = "list-dbs"
	ActionSelectDB     = "select-db"
	ActionScanKeys     = "scan-keys"
	ActionGetKey       = "get-key"
	ActionSetKey       = "set-key"
	ActionDelKeys      = "del-keys"
	ActionSetTTL       = "set-ttl"
	ActionRenameKey    = "rename-key"
	ActionExecCmd      = "exec-cmd"
	ActionSlowlogGet   = "slowlog-get"
	ActionSlowlogReset = "slowlog-reset"
	ActionFlushDB      = "flush-db"
	ActionClientList   = "client-list"
)

// Tool 实现 tools.Tool 接口
type Tool struct {
	mu        sync.RWMutex
	client    *redis.Client
	connOpts  ConnectOptions
	currentDB int
}

// ConnectOptions 存储连接选项
type ConnectOptions struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	DB       int    `json:"db"`
	UseTLS   bool   `json:"useTls"`
	Timeout  int    `json:"timeout"` // 毫秒
}

// KeyItem 描述单条 Key 概要
type KeyItem struct {
	Key  string `json:"key"`
	Type string `json:"type"`
	TTL  int64  `json:"ttl"` // 秒，-1 为永久，-2 为已过期/不存在
	Size int64  `json:"size"`
}

// DBInfo 描述一个数据库及其 Key 统计
type DBInfo struct {
	DB      int   `json:"db"`
	Keys    int64 `json:"keys"`
	Expires int64 `json:"expires"`
	AvgTTL  int64 `json:"avgTtl"`
}

// ZSetMember 有序集合成员
type ZSetMember struct {
	Member string  `json:"member"`
	Score  float64 `json:"score"`
}

// RequestPayload 统一请求载荷
type RequestPayload struct {
	Action  string         `json:"action"`
	Options ConnectOptions `json:"options"`
	DB      int            `json:"db"`
	Cursor  uint64         `json:"cursor"`
	Pattern string         `json:"pattern"`
	Count   int64          `json:"count"`
	Key     string         `json:"key"`
	Keys    []string       `json:"keys"`
	NewKey  string         `json:"newKey"`
	Type    string         `json:"type"`
	TTL     int64          `json:"ttl"`
	Force   bool           `json:"force"` // 集合长度截断时的强制覆盖确认
	Value   any            `json:"value"`
	Command string         `json:"command"`
}

// New 创建 Tool 实例
func New() *Tool {
	return &Tool{}
}

// Info 返回工具元数据
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "Redis 调试工具",
		Description: "支持 Redis 实例连接调试、多 DB 切换、命名空间树状 Key 浏览器、5大核心数据结构(String/Hash/List/Set/ZSet)可视化编辑、TTL 管理与交互式 CLI 控制台",
		Category:    tools.CatDev,
		Tags:        []string{"Redis", "NoSQL", "缓存", "KV", "数据库"},
		Keywords:    []string{"redis", "cache", "kv", "nosql", "rdm", "db"},
		Icon:        "database",
		Order:       105,
		Runtime:     tools.RuntimeBackend,
		Stage:       tools.StageStable,
		Version:     "1.1.0",
	}
}

// Run 处理前端调用
func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var req RequestPayload
	if strings.TrimSpace(payload) != "" {
		if err := json.Unmarshal([]byte(payload), &req); err != nil {
			return nil, fmt.Errorf("解析请求参数失败: %w", err)
		}
	}

	switch req.Action {
	case "", ActionStatus:
		return t.handleStatus(ctx)
	case ActionConnect:
		return t.handleConnect(ctx, req.Options)
	case ActionTestConnect:
		return t.handleTestConnect(ctx, req.Options)
	case ActionDisconnect:
		return t.handleDisconnect()
	case ActionListDBs:
		return t.handleListDBs(ctx)
	case ActionSelectDB:
		return t.handleSelectDB(ctx, req.DB)
	case ActionScanKeys:
		return t.handleScanKeys(ctx, req.Cursor, req.Pattern, req.Count)
	case ActionGetKey:
		return t.handleGetKey(ctx, req.Key)
	case ActionSetKey:
		return t.handleSetKey(ctx, req)
	case ActionDelKeys:
		return t.handleDelKeys(ctx, req.Keys)
	case ActionSetTTL:
		return t.handleSetTTL(ctx, req.Key, req.TTL)
	case ActionRenameKey:
		return t.handleRenameKey(ctx, req.Key, req.NewKey)
	case ActionExecCmd:
		return t.handleExecCmd(ctx, req.Command)
	case ActionSlowlogGet:
		return t.handleSlowlogGet(ctx, req.Count)
	case ActionSlowlogReset:
		return t.handleSlowlogReset(ctx)
	case ActionFlushDB:
		return t.handleFlushDB(ctx)
	case ActionClientList:
		return t.handleClientList(ctx)
	default:
		return nil, fmt.Errorf("不支持的操作: %s", req.Action)
	}
}

// handleStatus 获取当前连接状态
func (t *Tool) handleStatus(ctx context.Context) (any, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	connected := t.client != nil
	infoMap := make(map[string]string)
	var dbs []DBInfo
	if connected {
		infoCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if infoStr, err := t.client.Info(infoCtx).Result(); err == nil {
			infoMap = parseInfoString(infoStr)
			dbs = parseKeyspace(infoMap)
		}
	}

	return map[string]any{
		"connected": connected,
		"options":   t.connOpts,
		"currentDb": t.currentDB,
		"info":      infoMap,
		"dbs":       dbs,
	}, nil
}

// handleConnect 建立 Redis 连接
func (t *Tool) handleConnect(ctx context.Context, opts ConnectOptions) (any, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	// 先关闭已有连接
	if t.client != nil {
		_ = t.client.Close()
		t.client = nil
	}

	host := strings.TrimSpace(opts.Host)
	if host == "" {
		host = "127.0.0.1"
	}
	port := opts.Port
	if port <= 0 {
		port = 6379
	}
	timeout := time.Duration(opts.Timeout) * time.Millisecond
	if timeout <= 0 {
		timeout = 3 * time.Second
	}

	rOpts := &redis.Options{
		Addr:         fmt.Sprintf("%s:%d", host, port),
		Username:     opts.Username,
		Password:     opts.Password,
		DB:           opts.DB,
		DialTimeout:  timeout,
		ReadTimeout:  timeout,
		WriteTimeout: timeout,
	}

	if opts.UseTLS {
		rOpts.TLSConfig = &tls.Config{
			InsecureSkipVerify: true,
		}
	}

	client := redis.NewClient(rOpts)

	// 测试 PING
	pingCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if _, err := client.Ping(pingCtx).Result(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("连接 Redis 失败 (%s:%d): %w", host, port, err)
	}

	t.client = client
	opts.Host = host
	opts.Port = port
	t.connOpts = opts
	t.currentDB = opts.DB

	// 获取服务器全量信息
	infoMap := make(map[string]string)
	if infoStr, err := client.Info(ctx).Result(); err == nil {
		infoMap = parseInfoString(infoStr)
	}

	dbs := parseKeyspace(infoMap)

	return map[string]any{
		"connected": true,
		"options":   t.connOpts,
		"currentDb": t.currentDB,
		"info":      infoMap,
		"dbs":       dbs,
	}, nil
}

// handleTestConnect 独立测试 Redis 连接可用性（不影响当前会话）
func (t *Tool) handleTestConnect(ctx context.Context, opts ConnectOptions) (any, error) {
	host := strings.TrimSpace(opts.Host)
	if host == "" {
		host = "127.0.0.1"
	}
	port := opts.Port
	if port <= 0 {
		port = 6379
	}
	timeout := time.Duration(opts.Timeout) * time.Millisecond
	if timeout <= 0 {
		timeout = 3 * time.Second
	}

	rOpts := &redis.Options{
		Addr:         fmt.Sprintf("%s:%d", host, port),
		Username:     opts.Username,
		Password:     opts.Password,
		DB:           opts.DB,
		DialTimeout:  timeout,
		ReadTimeout:  timeout,
		WriteTimeout: timeout,
	}
	if opts.UseTLS {
		rOpts.TLSConfig = &tls.Config{InsecureSkipVerify: true}
	}

	testClient := redis.NewClient(rOpts)
	defer testClient.Close()

	pingCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if _, err := testClient.Ping(pingCtx).Result(); err != nil {
		return nil, fmt.Errorf("测试连接失败 (%s:%d): %w", host, port, err)
	}

	return map[string]any{
		"success": true,
		"message": fmt.Sprintf("连接成功 (%s:%d)", host, port),
	}, nil
}

// handleDisconnect 断开连接
func (t *Tool) handleDisconnect() (any, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.client != nil {
		_ = t.client.Close()
		t.client = nil
	}
	return map[string]any{"connected": false}, nil
}

// handleListDBs 列出所有 DB 信息
func (t *Tool) handleListDBs(ctx context.Context) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}

	infoStr, err := client.Info(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("获取 Keyspace 失败: %w", err)
	}

	infoMap := parseInfoString(infoStr)
	dbs := parseKeyspace(infoMap)
	return map[string]any{"dbs": dbs, "info": infoMap}, nil
}

// handleSelectDB 切换 DB
func (t *Tool) handleSelectDB(ctx context.Context, db int) (any, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.client == nil {
		return nil, errors.New("Redis 尚未连接")
	}

	// 重新构建配置并创建当前库的连接
	opts := t.connOpts
	opts.DB = db

	rOpts := &redis.Options{
		Addr:         fmt.Sprintf("%s:%d", opts.Host, opts.Port),
		Username:     opts.Username,
		Password:     opts.Password,
		DB:           db,
		DialTimeout:  3 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	}
	if opts.UseTLS {
		rOpts.TLSConfig = &tls.Config{InsecureSkipVerify: true}
	}

	newClient := redis.NewClient(rOpts)
	if _, err := newClient.Ping(ctx).Result(); err != nil {
		_ = newClient.Close()
		return nil, fmt.Errorf("切换至 DB %d 失败: %w", db, err)
	}

	_ = t.client.Close()
	t.client = newClient
	t.connOpts = opts
	t.currentDB = db

	return map[string]any{
		"currentDb": db,
		"connected": true,
	}, nil
}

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

// handleGetKey 获取单个 Key 的类型、TTL 及完整值（支持 Stream、二进制探测与大 Key 安全截断标志）
func (t *Tool) handleGetKey(ctx context.Context, key string) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}

	key = strings.TrimSpace(key)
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

	key := strings.TrimSpace(req.Key)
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
		} else if preservedTTL > 0 {
			pipe.Expire(ctx, key, preservedTTL)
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
		} else if preservedTTL > 0 {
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
		} else if preservedTTL > 0 {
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
		} else if preservedTTL > 0 {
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

	key = strings.TrimSpace(key)
	if key == "" {
		return nil, errors.New("Key 不能为空")
	}

	if ttl < 0 {
		// 取消过期时间，设为持久化
		ok, err := client.Persist(ctx, key).Result()
		if err != nil {
			return nil, fmt.Errorf("持久化 Key 失败: %w", err)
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
	oldKey = strings.TrimSpace(oldKey)
	newKey = strings.TrimSpace(newKey)
	if oldKey == "" || newKey == "" {
		return nil, errors.New("原 Key 与新 Key 均不能为空")
	}

	if err := client.Rename(ctx, oldKey, newKey).Err(); err != nil {
		return nil, fmt.Errorf("重命名失败: %w", err)
	}
	return map[string]any{"success": true, "key": newKey}, nil
}

// handleExecCmd 执行命令行控制台原始命令
func (t *Tool) handleExecCmd(ctx context.Context, command string) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}

	command = strings.TrimSpace(command)
	if command == "" {
		return nil, errors.New("命令不能为空")
	}

	args := parseCommandLine(command)
	if len(args) == 0 {
		return nil, errors.New("无效的命令参数")
	}

	start := time.Now()
	iArgs := make([]any, len(args))
	for i, a := range args {
		iArgs[i] = a
	}

	cmdResult := client.Do(ctx, iArgs...)
	duration := float64(time.Since(start).Microseconds()) / 1000.0

	if err := cmdResult.Err(); err != nil {
		return map[string]any{
			"success":    false,
			"error":      err.Error(),
			"durationMs": duration,
		}, nil
	}

	val := cmdResult.Val()
	formatted := formatRedisOutput(val)

	return map[string]any{
		"success":    true,
		"result":     formatted,
		"raw":        val,
		"durationMs": duration,
	}, nil
}

// parseInfoString 将 INFO 命令返回的纯文本按 key:value 解析为字典
func parseInfoString(s string) map[string]string {
	result := make(map[string]string)
	lines := strings.Split(s, "\n")
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		parts := strings.SplitN(l, ":", 2)
		if len(parts) == 2 {
			result[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}
	return result
}

// parseKeyspace 从 INFO 结果中提取 db0 ~ db15 的 Keys 数量与过期统计及平均 TTL
func parseKeyspace(infoMap map[string]string) []DBInfo {
	dbs := make([]DBInfo, 16)
	for i := 0; i < 16; i++ {
		dbs[i] = DBInfo{DB: i, Keys: 0, Expires: 0, AvgTTL: 0}
		dbKey := fmt.Sprintf("db%d", i)
		if val, ok := infoMap[dbKey]; ok {
			// 格式示例: keys=12,expires=1,avg_ttl=12345
			parts := strings.Split(val, ",")
			for _, p := range parts {
				kv := strings.Split(p, "=")
				if len(kv) == 2 {
					if kv[0] == "keys" {
						dbs[i].Keys, _ = strconv.ParseInt(kv[1], 10, 64)
					} else if kv[0] == "expires" {
						dbs[i].Expires, _ = strconv.ParseInt(kv[1], 10, 64)
					} else if kv[0] == "avg_ttl" {
						dbs[i].AvgTTL, _ = strconv.ParseInt(kv[1], 10, 64)
					}
				}
			}
		}
	}
	return dbs
}

// parseCommandLine 解析 CLI 命令（支持引号参数）
func parseCommandLine(s string) []string {
	var args []string
	var current strings.Builder
	inQuote := false
	quoteChar := rune(0)

	for _, r := range s {
		switch {
		case inQuote:
			if r == quoteChar {
				inQuote = false
			} else {
				current.WriteRune(r)
			}
		case r == '\'' || r == '"':
			inQuote = true
			quoteChar = r
		case r == ' ' || r == '\t':
			if current.Len() > 0 {
				args = append(args, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}
	if current.Len() > 0 {
		args = append(args, current.String())
	}
	return args
}

// formatRedisOutput 格式化 Redis 任意返回类型为清晰的输出字符串
func formatRedisOutput(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case int64:
		return fmt.Sprintf("(integer) %d", val)
	case []any:
		var sb strings.Builder
		for i, item := range val {
			sb.WriteString(fmt.Sprintf("%d) %s\n", i+1, formatRedisOutput(item)))
		}
		return strings.TrimRight(sb.String(), "\n")
	case nil:
		return "(nil)"
	default:
		return fmt.Sprintf("%v", val)
	}
}

// handleSlowlogGet 获取慢查询日志列表
func (t *Tool) handleSlowlogGet(ctx context.Context, count int64) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}

	if count <= 0 {
		count = 50
	}

	logs, err := client.SlowLogGet(ctx, count).Result()
	if err != nil {
		return nil, fmt.Errorf("获取慢查询日志失败: %w", err)
	}

	items := make([]map[string]any, 0, len(logs))
	for _, entry := range logs {
		items = append(items, map[string]any{
			"id":         entry.ID,
			"time":       entry.Time.Format("2006-01-02 15:04:05"),
			"durationMs": float64(entry.Duration.Microseconds()) / 1000.0,
			"cmd":        strings.Join(entry.Args, " "),
			"clientAddr": entry.ClientAddr,
		})
	}

	return map[string]any{
		"logs":  items,
		"total": len(items),
	}, nil
}

// handleSlowlogReset 重置清空慢查询日志
func (t *Tool) handleSlowlogReset(ctx context.Context) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}

	if err := client.Do(ctx, "SLOWLOG", "RESET").Err(); err != nil {
		return nil, fmt.Errorf("重置慢日志失败: %w", err)
	}
	return map[string]any{"success": true}, nil
}

// handleFlushDB 清空当前选中的数据库（需二次安全确认）
func (t *Tool) handleFlushDB(ctx context.Context) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}

	if err := client.FlushDB(ctx).Err(); err != nil {
		return nil, fmt.Errorf("清空当前数据库失败: %w", err)
	}
	return map[string]any{"success": true}, nil
}

// handleClientList 获取连入 Redis 的活跃客户端列表
func (t *Tool) handleClientList(ctx context.Context) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}

	out, err := client.ClientList(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("获取客户端列表失败: %w", err)
	}

	lines := strings.Split(out, "\n")
	clients := make([]map[string]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		cMap := make(map[string]string)
		for _, f := range fields {
			parts := strings.SplitN(f, "=", 2)
			if len(parts) == 2 {
				cMap[parts[0]] = parts[1]
			}
		}
		if len(cMap) > 0 {
			clients = append(clients, cMap)
		}
	}

	return map[string]any{
		"clients": clients,
		"total":   len(clients),
	}, nil
}

// isBinaryString 探测字符串是否包含不可见二进制控制字符或空字节
func isBinaryString(s string) bool {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b == 0 {
			return true
		}
	}
	return false
}
