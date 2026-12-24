// Package databaseclient 连接生命周期与连接池管理
package databaseclient

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "modernc.org/sqlite"
)

func isSQLiteType(dbType string) bool {
	t := strings.ToLower(strings.TrimSpace(dbType))
	return t == "sqlite" || t == "sqlite3"
}

// normalizeDBType 将驱动别名归一化为标准类型（sqlite / mysql），便于各分支统一判断
func normalizeDBType(dbType string) string {
	switch strings.ToLower(strings.TrimSpace(dbType)) {
	case "sqlite", "sqlite3":
		return "sqlite"
	case "", "mysql", "mariadb":
		return "mysql"
	default:
		return strings.ToLower(strings.TrimSpace(dbType))
	}
}

const (
	tableMetaCacheTTL        = 60 * time.Second
	maxTableMetaCacheEntries = 500
)

// pruneMetaCacheLocked 在持有 metaMu 写锁时清理过期及超限的元数据缓存条目，防止长期运行中内存无限膨胀
func (c *activeConnection) pruneMetaCacheLocked(now time.Time) {
	for k, entry := range c.metaCache {
		if entry == nil || now.Sub(entry.fetchedAt) > tableMetaCacheTTL {
			delete(c.metaCache, k)
		}
	}
	for len(c.metaCache) > maxTableMetaCacheEntries {
		var oldestKey string
		var oldestTime time.Time
		for k, entry := range c.metaCache {
			if oldestKey == "" || entry.fetchedAt.Before(oldestTime) {
				oldestKey = k
				oldestTime = entry.fetchedAt
			}
		}
		if oldestKey == "" {
			break
		}
		delete(c.metaCache, oldestKey)
	}
}

type tableMetaCacheEntry struct {
	primaryKeys    []string
	columnComments map[string]string
	colTypes       map[string]string
	hasGridMeta    bool
	hasColTypes    bool
	fetchedAt      time.Time
}

// activeConnection 活跃数据库连接运行时包装实例
type activeConnection struct {
	id        string                          // 运行时唯一连接标识
	dbType    string                          // 数据库驱动类型: "mysql" 或 "sqlite"
	db        *sql.DB                         // 底层 database/sql 连接池句柄
	options   ConnectOptions                  // 创建此连接时使用的原始配置信息
	lastUsed  time.Time                       // 最后一次执行操作的时间戳（用于空闲检测）
	metaMu    sync.RWMutex                    // 保护表级元数据缓存
	metaCache map[string]*tableMetaCacheEntry // key: "database\x00table"
}

func makeMetaCacheKey(database, table string) string {
	return database + "\x00" + table
}

func (c *activeConnection) getCachedMeta(database, table string) (*tableMetaCacheEntry, bool) {
	c.metaMu.RLock()
	defer c.metaMu.RUnlock()
	if c.metaCache == nil {
		return nil, false
	}
	entry, ok := c.metaCache[makeMetaCacheKey(database, table)]
	if !ok || entry == nil || time.Since(entry.fetchedAt) > tableMetaCacheTTL {
		return nil, false
	}
	return entry, true
}

func (c *activeConnection) setGridMetaCache(database, table string, pks []string, comments map[string]string) {
	c.metaMu.Lock()
	defer c.metaMu.Unlock()
	if c.metaCache == nil {
		c.metaCache = make(map[string]*tableMetaCacheEntry)
	}
	key := makeMetaCacheKey(database, table)
	entry := c.metaCache[key]
	if entry == nil || time.Since(entry.fetchedAt) > tableMetaCacheTTL {
		entry = &tableMetaCacheEntry{}
		c.metaCache[key] = entry
	}
	entry.primaryKeys = append([]string(nil), pks...)
	cpComments := make(map[string]string, len(comments))
	for k, v := range comments {
		cpComments[k] = v
	}
	entry.columnComments = cpComments
	entry.hasGridMeta = true
	now := time.Now()
	entry.fetchedAt = now
	c.pruneMetaCacheLocked(now)
}

func (c *activeConnection) setColTypesCache(database, table string, colTypes map[string]string) {
	c.metaMu.Lock()
	defer c.metaMu.Unlock()
	if c.metaCache == nil {
		c.metaCache = make(map[string]*tableMetaCacheEntry)
	}
	key := makeMetaCacheKey(database, table)
	entry := c.metaCache[key]
	if entry == nil || time.Since(entry.fetchedAt) > tableMetaCacheTTL {
		entry = &tableMetaCacheEntry{}
		c.metaCache[key] = entry
	}
	cpTypes := make(map[string]string, len(colTypes))
	for k, v := range colTypes {
		cpTypes[k] = v
	}
	entry.colTypes = cpTypes
	entry.hasColTypes = true
	now := time.Now()
	entry.fetchedAt = now
	c.pruneMetaCacheLocked(now)
}

func (c *activeConnection) invalidateTableMeta(database, table string) {
	c.metaMu.Lock()
	defer c.metaMu.Unlock()
	if c.metaCache != nil {
		delete(c.metaCache, makeMetaCacheKey(database, table))
	}
}

func (c *activeConnection) invalidateAllMeta() {
	c.metaMu.Lock()
	defer c.metaMu.Unlock()
	c.metaCache = nil
}

// openDB 根据连接配置初始化驱动并打开底层 *sql.DB 连接池
func openDB(opts ConnectOptions) (*sql.DB, error) {
	dbType := normalizeDBType(opts.Type)
	timeoutSec := opts.Timeout / 1000
	if timeoutSec <= 0 {
		timeoutSec = 5
	}

	switch dbType {
	case "sqlite":
		path := strings.TrimSpace(opts.FilePath)
		if path == "" {
			return nil, errors.New("SQLite 文件路径不能为空")
		}
		// 如果是相对路径，自动转换为操作系统绝对路径
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
		// 确保 SQLite 所在父级目录存在
		if parent := filepath.Dir(path); parent != "" {
			_ = os.MkdirAll(parent, 0755)
		}
		db, err := sql.Open("sqlite", path)
		if err != nil {
			return nil, fmt.Errorf("打开 SQLite 驱动失败: %w", err)
		}
		// 配置 SQLite 连接池与 WAL 模式，确保并发安全
		db.SetMaxOpenConns(5) // 允许适度并发读，由 busy_timeout 协调写锁
		db.SetMaxIdleConns(2)
		_, _ = db.Exec("PRAGMA busy_timeout = 5000; PRAGMA foreign_keys = ON; PRAGMA journal_mode = WAL;")
		return db, nil

	case "mysql":
		host := strings.TrimSpace(opts.Host)
		if host == "" {
			host = "127.0.0.1"
		}
		host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
		port := opts.Port
		if port == 0 {
			port = 3306
		}
		if port < 1 || port > 65535 {
			return nil, fmt.Errorf("MySQL 端口必须在 1-65535 之间（当前为 %d）", port)
		}
		user := strings.TrimSpace(opts.Username)
		if user == "" {
			user = "root"
		}
		dbName := strings.TrimSpace(opts.Database)

		// 格式: user:password@tcp(host:port)/dbname?charset=utf8mb4&parseTime=true&timeout=5s
		var auth string
		if opts.Password != "" {
			auth = fmt.Sprintf("%s:%s", user, opts.Password)
		} else {
			auth = user
		}
		addr := fmt.Sprintf("tcp(%s)", net.JoinHostPort(host, strconv.Itoa(port)))
		dsn := fmt.Sprintf("%s@%s/%s?charset=utf8mb4&allowNativePasswords=true&checkConnLiveness=false&multiStatements=true&timeout=%ds&readTimeout=%ds&writeTimeout=%ds&parseTime=true",
			auth, addr, dbName, timeoutSec, timeoutSec*2, timeoutSec*2)

		db, err := sql.Open("mysql", dsn)
		if err != nil {
			return nil, fmt.Errorf("打开 MySQL 驱动失败: %w", err)
		}
		// 设置连接池连接复用参数
		db.SetMaxOpenConns(10)
		db.SetMaxIdleConns(5)
		db.SetConnMaxLifetime(time.Minute * 10)
		return db, nil

	default:
		return nil, fmt.Errorf("暂不支持的数据库类型: %s", dbType)
	}
}

// handleTestConnect 测试指定参数的数据库网络与认证连通性
func (t *Tool) handleTestConnect(ctx context.Context, opts ConnectOptions) (any, error) {
	start := time.Now()
	db, err := openDB(opts)
	if err != nil {
		return map[string]any{"ok": false, "connected": false, "error": err.Error()}, nil
	}
	defer db.Close()

	timeoutMs := opts.Timeout
	if timeoutMs <= 0 {
		timeoutMs = 5000
	}
	timeoutCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutMs+1000)*time.Millisecond)
	defer cancel()

	if err := db.PingContext(timeoutCtx); err != nil {
		return map[string]any{
			"ok":        false,
			"connected": false,
			"error":     fmt.Sprintf("连接失败: %v", err),
		}, nil
	}

	latencyMs := time.Since(start).Milliseconds()
	return map[string]any{
		"ok":        true,
		"connected": true,
		"latencyMs": latencyMs,
		"message":   fmt.Sprintf("连接成功，响应耗时 %d ms", latencyMs),
	}, nil
}

// handleConnect 正式建立数据库连接并缓存到全局连接池中
func (t *Tool) handleConnect(ctx context.Context, opts ConnectOptions) (any, error) {
	connID := strings.TrimSpace(opts.ID)
	if connID == "" {
		connID = fmt.Sprintf("%s_%d", opts.Type, time.Now().UnixNano())
		opts.ID = connID
	}

	db, err := openDB(opts)
	if err != nil {
		return map[string]any{"ok": false, "connected": false, "error": err.Error()}, nil
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	if err := db.PingContext(timeoutCtx); err != nil {
		_ = db.Close()
		return map[string]any{
			"ok":        false,
			"connected": false,
			"error":     fmt.Sprintf("连接失败: %v", err),
		}, nil
	}

	t.mu.Lock()
	// 新连接就绪后再关闭并替换旧连接，避免新配置连接失败时把原本可用的旧连接也释放掉
	if old, exists := t.connections[connID]; exists && old != nil && old.db != nil {
		_ = old.db.Close()
	}
	t.connections[connID] = &activeConnection{
		id:       connID,
		dbType:   normalizeDBType(opts.Type),
		db:       db,
		options:  opts,
		lastUsed: time.Now(),
	}
	t.mu.Unlock()

	return map[string]any{
		"ok":        true,
		"connected": true,
		"connId":    connID,
		"name":      opts.Name,
		"type":      opts.Type,
	}, nil
}

// handleDisconnect 主动断开并释放指定的数据库连接
func (t *Tool) handleDisconnect(connID string) (any, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if c, exists := t.connections[connID]; exists {
		if c.db != nil {
			_ = c.db.Close()
		}
		delete(t.connections, connID)
	}
	return map[string]any{"ok": true}, nil
}

// getConn 从连接池中安全获取活跃连接包装对象，带有空闲心跳检测与静默自动重连 (Keep-Alive & Auto-Reconnect)
func (t *Tool) getConn(connID string) (*activeConnection, error) {
	t.mu.RLock()
	c, exists := t.connections[connID]
	var lastUsed time.Time
	if exists && c != nil {
		lastUsed = c.lastUsed
	}
	t.mu.RUnlock()

	if !exists || c == nil || c.db == nil {
		return nil, fmt.Errorf("未找到连接实例或连接已释放: %s", connID)
	}

	// 如果距离上次使用超过 30 秒，先进行静默 Ping 检测连接有效性
	// 防止由于 MySQL wait_timeout 或远程网络波动导致查询直接报 broken pipe / invalid connection
	now := time.Now()
	if now.Sub(lastUsed) > 30*time.Second {
		pingCtx, pingCancel := context.WithTimeout(context.Background(), 2*time.Second)
		err := c.db.PingContext(pingCtx)
		pingCancel()

		// 若 Ping 失败，则尝试自动静默重连
		if err != nil {
			t.mu.Lock()
			cur, curExists := t.connections[connID]
			if !curExists || cur == nil || cur.db == nil {
				t.mu.Unlock()
				return nil, fmt.Errorf("未找到连接实例或连接已释放: %s", connID)
			}
			// 其他并发请求已完成重连时直接复用新连接，避免重复关闭重连
			if time.Since(cur.lastUsed) <= 30*time.Second {
				t.mu.Unlock()
				return cur, nil
			}
			// 关闭旧失效连接并根据原连接 options 重新建立连接
			_ = cur.db.Close()
			newDB, openErr := openDB(cur.options)
			if openErr == nil {
				testCtx, testCancel := context.WithTimeout(context.Background(), 3*time.Second)
				if pingErr := newDB.PingContext(testCtx); pingErr == nil {
					testCancel()
					// 用新结构体替换连接表条目，避免并发读取旧结构体 db 字段产生数据竞争
					reconnected := &activeConnection{
						id:       cur.id,
						dbType:   cur.dbType,
						db:       newDB,
						options:  cur.options,
						lastUsed: time.Now(),
					}
					t.connections[connID] = reconnected
					t.mu.Unlock()
					return reconnected, nil
				}
				testCancel()
				_ = newDB.Close()
			}
			t.mu.Unlock()
			// 如果静默重连依然失败，返回原始连接检测异常
			return nil, fmt.Errorf("连接健康检测失败且自动重连失败: %w", err)
		}
	}

	t.mu.Lock()
	if cur, curExists := t.connections[connID]; curExists && cur == c {
		c.lastUsed = now
	}
	t.mu.Unlock()
	return c, nil
}

// fileExists 辅助函数：判断文件路径是否存在且不是目录
func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}
