// Package redisclient 负责 Redis 客户端连接池维护、AUTH 认证与实例生命周期管理
package redisclient

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

func buildRedisOptions(opts ConnectOptions) (ConnectOptions, time.Duration, *redis.Options, error) {
	host := strings.TrimSpace(opts.Host)
	if host == "" {
		host = "127.0.0.1"
	}
	host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	if host == "" {
		return ConnectOptions{}, 0, nil, errors.New("Redis 主机地址不能为空")
	}

	port := opts.Port
	if port == 0 {
		port = 6379
	}
	if port < 1 || port > 65535 {
		return ConnectOptions{}, 0, nil, fmt.Errorf("无效端口号：%d（须为 1-65535）", port)
	}
	if opts.DB < 0 {
		return ConnectOptions{}, 0, nil, fmt.Errorf("无效数据库编号：%d", opts.DB)
	}

	timeout := time.Duration(opts.Timeout) * time.Millisecond
	if timeout <= 0 {
		timeout = 3 * time.Second
	}

	normalized := opts
	normalized.Host = host
	normalized.Port = port
	if normalized.Timeout <= 0 {
		normalized.Timeout = int(timeout / time.Millisecond)
	}

	rOpts := &redis.Options{
		Addr:         net.JoinHostPort(host, strconv.Itoa(port)),
		Username:     normalized.Username,
		Password:     normalized.Password,
		DB:           normalized.DB,
		DialTimeout:  timeout,
		ReadTimeout:  timeout,
		WriteTimeout: timeout,
	}
	if normalized.UseTLS {
		rOpts.TLSConfig = &tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: normalized.SkipTLSVerify,
		}
	}
	return normalized, timeout, rOpts, nil
}

// handleStatus 获取当前连接状态
func (t *Tool) handleStatus(ctx context.Context) (any, error) {
	t.mu.RLock()
	client := t.client
	connOpts := t.connOpts
	currentDB := t.currentDB
	t.mu.RUnlock()

	connected := client != nil
	infoMap := make(map[string]string)
	var dbs []DBInfo
	if connected {
		infoCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if _, err := client.Ping(infoCtx).Result(); err != nil {
			return nil, fmt.Errorf("Redis 连接状态检查失败: %w", err)
		}
		if infoStr, err := client.Info(infoCtx).Result(); err == nil {
			infoMap = parseInfoString(infoStr)
			dbs = parseKeyspace(infoMap)
		}
	}

	return map[string]any{
		"connected": connected,
		"options":   connOpts,
		"currentDb": currentDB,
		"info":      infoMap,
		"dbs":       dbs,
	}, nil
}

// handleConnect 建立 Redis 连接
func (t *Tool) handleConnect(ctx context.Context, opts ConnectOptions) (any, error) {
	t.lifecycleMu.Lock()
	defer t.lifecycleMu.Unlock()

	normOpts, timeout, rOpts, err := buildRedisOptions(opts)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(rOpts)

	// 测试 PING
	pingCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if _, err := client.Ping(pingCtx).Result(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("连接 Redis 失败 (%s:%d): %w", normOpts.Host, normOpts.Port, err)
	}

	// 获取服务器全量信息（使用有界超时上下文）
	infoCtx, infoCancel := context.WithTimeout(ctx, timeout)
	defer infoCancel()
	infoMap := make(map[string]string)
	if infoStr, err := client.Info(infoCtx).Result(); err == nil {
		infoMap = parseInfoString(infoStr)
	}
	dbs := parseKeyspace(infoMap)

	t.mu.Lock()
	if t.client != nil {
		_ = t.client.Close()
	}
	t.client = client
	t.connOpts = normOpts
	t.currentDB = normOpts.DB
	t.mu.Unlock()

	return map[string]any{
		"connected": true,
		"options":   normOpts,
		"currentDb": normOpts.DB,
		"info":      infoMap,
		"dbs":       dbs,
	}, nil
}

// handleTestConnect 独立测试 Redis 连接可用性（不影响当前会话）
func (t *Tool) handleTestConnect(ctx context.Context, opts ConnectOptions) (any, error) {
	normOpts, timeout, rOpts, err := buildRedisOptions(opts)
	if err != nil {
		return nil, err
	}

	testClient := redis.NewClient(rOpts)
	defer testClient.Close()

	pingCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if _, err := testClient.Ping(pingCtx).Result(); err != nil {
		return nil, fmt.Errorf("测试连接失败 (%s:%d): %w", normOpts.Host, normOpts.Port, err)
	}

	return map[string]any{
		"success": true,
		"message": fmt.Sprintf("连接成功 (%s:%d)", normOpts.Host, normOpts.Port),
	}, nil
}

// handleDisconnect 断开连接
func (t *Tool) handleDisconnect() (any, error) {
	t.lifecycleMu.Lock()
	defer t.lifecycleMu.Unlock()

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
	t.lifecycleMu.Lock()
	defer t.lifecycleMu.Unlock()

	t.mu.RLock()
	hasClient := t.client != nil
	opts := t.connOpts
	t.mu.RUnlock()

	if !hasClient {
		return nil, errors.New("Redis 尚未连接")
	}

	opts.DB = db
	normOpts, timeout, rOpts, err := buildRedisOptions(opts)
	if err != nil {
		return nil, err
	}

	newClient := redis.NewClient(rOpts)
	pingCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if _, err := newClient.Ping(pingCtx).Result(); err != nil {
		_ = newClient.Close()
		return nil, fmt.Errorf("切换至 DB %d 失败: %w", db, err)
	}

	t.mu.Lock()
	if t.client != nil {
		_ = t.client.Close()
	}
	t.client = newClient
	t.connOpts = normOpts
	t.currentDB = db
	t.mu.Unlock()

	return map[string]any{
		"currentDb": db,
		"connected": true,
	}, nil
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
