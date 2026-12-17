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
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/redis/go-redis/v9"

	"toolbox/internal/tools"
)

const ToolID = "redis-client"

// Tool 实现 tools.Tool 接口
type Tool struct {
	lifecycleMu sync.Mutex
	mu          sync.RWMutex
	client      *redis.Client
	connOpts    ConnectOptions
	currentDB   int
}

// Close 在应用退出时断开并释放当前活跃的 Redis 连接池。
func (t *Tool) Close() error {
	_, err := t.handleDisconnect()
	return err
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
		DocPath:     "docs/Redis调试工具使用说明.md",
	}
}

// Run 处理前端调用分发路由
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
