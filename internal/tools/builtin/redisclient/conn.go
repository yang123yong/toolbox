// Package redisclient 负责 Redis 客户端连接池维护、AUTH 认证与实例生命周期管理
package redisclient

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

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
		if _, err := t.client.Ping(infoCtx).Result(); err != nil { return nil, fmt.Errorf("Redis 连接状态检查失败: %w", err) }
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
			MinVersion: tls.VersionTLS12,
			InsecureSkipVerify: opts.SkipTLSVerify,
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
		rOpts.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: opts.SkipTLSVerify}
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
		rOpts.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: opts.SkipTLSVerify}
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
