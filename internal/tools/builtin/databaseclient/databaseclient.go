// Package databaseclient 提供「关系型数据库管理与调试工具」内置模块：
//
//   - 支持 MySQL / MariaDB 与 SQLite（本地文件）双引擎统一连接管理
//   - 支持实例树、多 Database/Schema 切换、数据表 (Tables) 与视图 (Views) 元数据浏览
//   - 提供高性能分页数据表格，支持字段排序、条件搜索、单行增删改
//   - 提供交互式多 Tab SQL 查询控制台，支持快捷执行、语法统计与历史记录
//   - 支持一键导出（CSV / JSON / SQL INSERT）与查看 DDL 建表脚本
package databaseclient

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "modernc.org/sqlite"

	"toolbox/internal/tools"
)

const ToolID = "database-client"

// Action 常量
const (
	ActionTestConnect     = "test-connect"
	ActionConnect         = "connect"
	ActionDisconnect      = "disconnect"
	ActionListDatabases   = "list-databases"
	ActionListTables      = "list-tables"
	ActionGetTableSchema  = "get-table-schema"
	ActionGetTableData    = "get-table-data"
	ActionExecSQL         = "exec-sql"
	ActionUpdateRow       = "update-row"
	ActionInsertRow       = "insert-row"
	ActionDeleteRows      = "delete-rows"
	ActionRenameTable     = "rename-table"
	ActionCopyTable       = "copy-table"
	ActionTruncateTable   = "truncate-table"
	ActionDropTable       = "drop-table"
	ActionCreateDatabase  = "create-database"
	ActionDropDatabase    = "drop-database"
	ActionDumpTableSQL    = "dump-table-sql"
	ActionDumpDatabaseSQL = "dump-database-sql"
	ActionExecSQLScript   = "exec-sql-script"
)

// Tool 实现 tools.Tool 接口
type Tool struct {
	mu          sync.RWMutex
	connections map[string]*activeConnection
}

type activeConnection struct {
	id       string
	dbType   string
	db       *sql.DB
	options  ConnectOptions
	lastUsed time.Time
}

// ConnectOptions 连接配置参数
type ConnectOptions struct {
	ID       string `json:"id"`
	Type     string `json:"type"`     // "mysql" 或 "sqlite"
	Name     string `json:"name"`     // 显示名称
	Host     string `json:"host"`     // MySQL: 主机
	Port     int    `json:"port"`     // MySQL: 端口，默认 3306
	Username string `json:"username"` // MySQL: 用户名
	Password string `json:"password"` // MySQL: 密码
	Database string `json:"database"` // 默认数据库名
	FilePath string `json:"filePath"` // SQLite: 本地文件路径
	Timeout  int    `json:"timeout"`  // 毫秒超时，默认 5000
}

// TableDumpConfig 单表导出配置
type TableDumpConfig struct {
	Table    string `json:"table"`
	DumpType string `json:"dumpType,omitempty"` // "both", "structure" / "schema", "data"
}

// RequestPayload 统一请求结构
type RequestPayload struct {
	Action       string            `json:"action"`
	Options      ConnectOptions    `json:"options"`
	ConnID       string            `json:"connId"`
	Database     string            `json:"database"`
	Table        string            `json:"table"`
	Tables       []string          `json:"tables,omitempty"`       // 指定导出的表名列表
	TableConfigs []TableDumpConfig `json:"tableConfigs,omitempty"` // 针对每张表个性化定制导出配置
	Page         int               `json:"page"`
	PageSize     int               `json:"pageSize"`
	SortCol      string            `json:"sortCol"`
	SortDir      string            `json:"sortDir"`     // "ASC" 或 "DESC"
	Filter       string            `json:"filter"`      // 快速过滤条件或 WHERE 子句
	SQL          string            `json:"sql"`         // 任意 SQL 脚本
	RowData      map[string]any    `json:"rowData"`     // 用于更新或插入
	PKValues     map[string]any    `json:"pkValues"`    // 用于行定位更新/删除
	PKList       []map[string]any  `json:"pkList"`      // 批量删除的主键列表
	NewTable     string            `json:"newTable"`    // 重命名目标表名
	TargetTable  string            `json:"targetTable"` // 复制目标表名
	WithData     bool              `json:"withData"`    // 复制表时是否携带数据
	Charset      string            `json:"charset,omitempty"`
	Collation    string            `json:"collation,omitempty"`
	DumpType     string            `json:"dumpType,omitempty"`  // "both", "structure" / "schema", "data"
	DropTable    *bool             `json:"dropTable,omitempty"` // 是否包含 DROP TABLE 语句，默认 true
	CreateDB     *bool             `json:"createDb,omitempty"`  // 是否包含 CREATE DATABASE 语句，默认 true
}

// ColumnInfo 列定义信息
type ColumnInfo struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	IsNullable   bool   `json:"isNullable"`
	IsPrimaryKey bool   `json:"isPrimaryKey"`
	IsAutoInc    bool   `json:"isAutoInc"`
	DefaultVal   string `json:"defaultVal"`
	Comment      string `json:"comment"`
}

// IndexInfo 索引信息
type IndexInfo struct {
	Name      string   `json:"name"`
	Columns   []string `json:"columns"`
	IsUnique  bool     `json:"isUnique"`
	IsPrimary bool     `json:"isPrimary"`
}

// TableSchema 表结构元数据
type TableSchema struct {
	Table       string       `json:"table"`
	Columns     []ColumnInfo `json:"columns"`
	PrimaryKeys []string     `json:"primaryKeys"`
	Indexes     []IndexInfo  `json:"indexes"`
	DDL         string       `json:"ddl"`
	Comment     string       `json:"comment"`
	Engine      string       `json:"engine,omitempty"`
	Collation   string       `json:"collation,omitempty"`
	Charset     string       `json:"charset,omitempty"`
}

// TableMeta 表概要
type TableMeta struct {
	Name          string `json:"name"`
	Type          string `json:"type"`          // "table" 或 "view"
	Rows          int64  `json:"rows"`          // 行数估计
	DataLength    int64  `json:"dataLength"`    // 数据长度（字节）
	IndexLength   int64  `json:"indexLength"`   // 索引长度（字节）
	Size          int64  `json:"size"`          // 数据+索引总大小（字节）
	Engine        string `json:"engine"`        // 存储引擎
	AutoIncrement int64  `json:"autoIncrement"` // 自动递增值
	CreateTime    string `json:"createTime"`    // 创建日期
	UpdateTime    string `json:"updateTime"`    // 修改日期
	Collation     string `json:"collation"`     // 字符集/排序规则
	Comment       string `json:"comment"`       // 表注释
}

// QueryResult SQL 执行返回结果集
type QueryResult struct {
	Columns      []string         `json:"columns"`
	ColumnTypes  []string         `json:"columnTypes"`
	Rows         []map[string]any `json:"rows"`
	TotalRows    int64            `json:"totalRows"`
	AffectedRows int64            `json:"affectedRows"`
	LastInsertID int64            `json:"lastInsertId"`
	ExecutionMs  int64            `json:"executionMs"`
	IsQuery      bool             `json:"isQuery"`
	Error        string           `json:"error,omitempty"`
}

// New 创建 Tool 实例
func New() *Tool {
	return &Tool{
		connections: make(map[string]*activeConnection),
	}
}

// Info 返回工具元数据
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "数据库管理工具",
		Description: "支持 MySQL 与 SQLite 本地双引擎连接、库表树元数据浏览、分页数据表格与就地编辑、多 Tab SQL 控制台与建表 DDL 查看",
		Category:    tools.CatDev,
		Tags:        []string{"Database", "SQL", "MySQL", "SQLite", "DBA"},
		Keywords:    []string{"db", "database", "mysql", "sqlite", "sql", "navicat", "dbeaver"},
		Icon:        "database",
		Order:       106,
		Runtime:     tools.RuntimeBackend,
		Stage:       tools.StageStable,
		Version:     "1.0.0",
	}
}

// Close 释放所有活跃数据库连接
func (t *Tool) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.connections {
		if c.db != nil {
			_ = c.db.Close()
		}
	}
	t.connections = make(map[string]*activeConnection)
	return nil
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
	case ActionTestConnect:
		return t.handleTestConnect(ctx, req.Options)
	case ActionConnect:
		return t.handleConnect(ctx, req.Options)
	case ActionDisconnect:
		return t.handleDisconnect(req.ConnID)
	case ActionListDatabases:
		return t.handleListDatabases(ctx, req.ConnID)
	case ActionListTables:
		return t.handleListTables(ctx, req.ConnID, req.Database)
	case ActionGetTableSchema:
		return t.handleGetTableSchema(ctx, req.ConnID, req.Database, req.Table)
	case ActionGetTableData:
		return t.handleGetTableData(ctx, req)
	case ActionExecSQL:
		return t.handleExecSQL(ctx, req.ConnID, req.Database, req.SQL)
	case ActionUpdateRow:
		return t.handleUpdateRow(ctx, req)
	case ActionInsertRow:
		return t.handleInsertRow(ctx, req)
	case ActionDeleteRows:
		return t.handleDeleteRows(ctx, req)
	case ActionRenameTable:
		return t.handleRenameTable(ctx, req.ConnID, req.Database, req.Table, req.NewTable)
	case ActionCopyTable:
		return t.handleCopyTable(ctx, req.ConnID, req.Database, req.Table, req.TargetTable, req.WithData)
	case ActionTruncateTable:
		return t.handleTruncateTable(ctx, req.ConnID, req.Database, req.Table)
	case ActionDropTable:
		return t.handleDropTable(ctx, req.ConnID, req.Database, req.Table)
	case ActionCreateDatabase:
		return t.handleCreateDatabase(ctx, req.ConnID, req.Database, req.Charset, req.Collation)
	case ActionDropDatabase:
		return t.handleDropDatabase(ctx, req.ConnID, req.Database)
	case ActionDumpTableSQL, ActionDumpDatabaseSQL:
		return t.handleDumpSQL(ctx, req)
	case ActionExecSQLScript:
		return t.handleExecSQLScript(ctx, req.ConnID, req.Database, req.SQL)
	default:
		return nil, fmt.Errorf("未知操作: %s", req.Action)
	}
}

// 构建连接字符串并打开 *sql.DB
func openDB(opts ConnectOptions) (*sql.DB, error) {
	dbType := strings.ToLower(strings.TrimSpace(opts.Type))
	if dbType == "" {
		dbType = "mysql"
	}
	timeoutSec := opts.Timeout / 1000
	if timeoutSec <= 0 {
		timeoutSec = 5
	}

	switch dbType {
	case "sqlite", "sqlite3":
		path := strings.TrimSpace(opts.FilePath)
		if path == "" {
			return nil, errors.New("SQLite 文件路径不能为空")
		}
		// 如果是相对路径，转为绝对路径
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
		if parent := filepath.Dir(path); parent != "" {
			_ = os.MkdirAll(parent, 0755)
		}
		db, err := sql.Open("sqlite", path)
		if err != nil {
			return nil, fmt.Errorf("打开 SQLite 失败: %w", err)
		}
		db.SetMaxOpenConns(5) // 允许适度并发读，由 busy_timeout 协调写锁
		db.SetMaxIdleConns(2)
		_, _ = db.Exec("PRAGMA busy_timeout = 5000; PRAGMA foreign_keys = ON; PRAGMA journal_mode = WAL;")
		return db, nil

	case "mysql", "mariadb":
		host := strings.TrimSpace(opts.Host)
		if host == "" {
			host = "127.0.0.1"
		}
		port := opts.Port
		if port <= 0 {
			port = 3306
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
		addr := fmt.Sprintf("tcp(%s:%d)", host, port)
		dsn := fmt.Sprintf("%s@%s/%s?charset=utf8mb4&allowNativePasswords=true&checkConnLiveness=false&multiStatements=true&timeout=%ds&readTimeout=%ds&writeTimeout=%ds&parseTime=true",
			auth, addr, dbName, timeoutSec, timeoutSec*2, timeoutSec*2)

		db, err := sql.Open("mysql", dsn)
		if err != nil {
			return nil, fmt.Errorf("打开 MySQL 驱动失败: %w", err)
		}
		db.SetMaxOpenConns(10)
		db.SetMaxIdleConns(5)
		db.SetConnMaxLifetime(time.Minute * 10)
		return db, nil

	default:
		return nil, fmt.Errorf("暂不支持的数据库类型: %s", dbType)
	}
}

// handleTestConnect 测试连通性
func (t *Tool) handleTestConnect(ctx context.Context, opts ConnectOptions) (any, error) {
	start := time.Now()
	db, err := openDB(opts)
	if err != nil {
		return map[string]any{"ok": false, "connected": false, "error": err.Error()}, nil
	}
	defer db.Close()

	timeoutCtx, cancel := context.WithTimeout(ctx, time.Duration(opts.Timeout+1000)*time.Millisecond)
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

// handleConnect 正式建立并缓存长连接
func (t *Tool) handleConnect(ctx context.Context, opts ConnectOptions) (any, error) {
	connID := strings.TrimSpace(opts.ID)
	if connID == "" {
		connID = fmt.Sprintf("%s_%d", opts.Type, time.Now().UnixNano())
		opts.ID = connID
	}

	t.mu.Lock()
	// 如果已存在则先关闭旧连接
	if old, exists := t.connections[connID]; exists && old.db != nil {
		_ = old.db.Close()
		delete(t.connections, connID)
	}
	t.mu.Unlock()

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
	t.connections[connID] = &activeConnection{
		id:       connID,
		dbType:   opts.Type,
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

// handleDisconnect 断开连接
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

func (t *Tool) getConn(connID string) (*activeConnection, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	c, exists := t.connections[connID]
	if !exists || c.db == nil {
		return nil, fmt.Errorf("未找到连接实例或连接已断开: %s", connID)
	}
	c.lastUsed = time.Now()
	return c, nil
}

// handleListDatabases 列出当前连接下的所有数据库
func (t *Tool) handleListDatabases(ctx context.Context, connID string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}

	dbType := strings.ToLower(c.dbType)
	var databases []string

	if dbType == "sqlite" || dbType == "sqlite3" {
		databases = []string{"main"}
	} else {
		// MySQL: SHOW DATABASES;
		rows, err := c.db.QueryContext(ctx, "SHOW DATABASES;")
		if err != nil {
			return nil, fmt.Errorf("获取数据库列表失败: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err == nil {
				// 过滤内置只读性能库，排在前面或保留
				databases = append(databases, name)
			}
		}
	}

	return map[string]any{
		"databases": databases,
		"type":      c.dbType,
	}, nil
}

// handleListTables 列出指定数据库下的所有表
func (t *Tool) handleListTables(ctx context.Context, connID, database string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}

	dbType := strings.ToLower(c.dbType)
	var tables []TableMeta

	if dbType == "sqlite" || dbType == "sqlite3" {
		query := `SELECT name, type FROM sqlite_master WHERE type IN ('table', 'view') AND name NOT LIKE 'sqlite_%' ORDER BY name;`
		rows, err := c.db.QueryContext(ctx, query)
		if err != nil {
			return nil, fmt.Errorf("获取 SQLite 表失败: %w", err)
		}

		type rawTable struct {
			name    string
			tblType string
		}
		var rawList []rawTable
		for rows.Next() {
			var name, tblType string
			if err := rows.Scan(&name, &tblType); err == nil {
				rawList = append(rawList, rawTable{name: name, tblType: tblType})
			}
		}
		_ = rows.Close()

		for _, item := range rawList {
			var rowCount int64
			_ = c.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM `%s`;", item.name)).Scan(&rowCount)

			var autoInc int64
			_ = c.db.QueryRowContext(ctx, "SELECT seq FROM sqlite_sequence WHERE name = ?;", item.name).Scan(&autoInc)

			tables = append(tables, TableMeta{
				Name:          item.name,
				Type:          item.tblType,
				Rows:          rowCount,
				Engine:        "SQLite",
				AutoIncrement: autoInc,
			})
		}
	} else {
		// MySQL: 使用 information_schema 获取详细表信息 (表名、引擎、行数、数据长度、自增值、创建/修改时间、注释)
		query := `
			SELECT 
				TABLE_NAME, 
				TABLE_TYPE, 
				IFNULL(ENGINE, ''), 
				IFNULL(TABLE_ROWS, 0), 
				IFNULL(DATA_LENGTH, 0), 
				IFNULL(INDEX_LENGTH, 0), 
				IFNULL(AUTO_INCREMENT, 0), 
				IFNULL(DATE_FORMAT(CREATE_TIME, '%Y-%m-%d %H:%i:%s'), ''), 
				IFNULL(DATE_FORMAT(UPDATE_TIME, '%Y-%m-%d %H:%i:%s'), ''), 
				IFNULL(TABLE_COLLATION, ''), 
				IFNULL(TABLE_COMMENT, '')
			FROM information_schema.TABLES
			WHERE TABLE_SCHEMA = ?
			ORDER BY TABLE_NAME;
		`
		rows, err := c.db.QueryContext(ctx, query, database)
		if err != nil {
			// 回退执行 SHOW TABLES
			return t.fallbackMySQLTables(ctx, c.db, database)
		}
		defer rows.Close()

		for rows.Next() {
			var name, tblType, engine, createTime, updateTime, collation, comment string
			var rowsCount, dataLen, indexLen, autoInc int64
			if err := rows.Scan(&name, &tblType, &engine, &rowsCount, &dataLen, &indexLen, &autoInc, &createTime, &updateTime, &collation, &comment); err == nil {
				tType := "table"
				if strings.Contains(strings.ToUpper(tblType), "VIEW") {
					tType = "view"
				}
				tables = append(tables, TableMeta{
					Name:          name,
					Type:          tType,
					Rows:          rowsCount,
					DataLength:    dataLen,
					IndexLength:   indexLen,
					Size:          dataLen + indexLen,
					Engine:        engine,
					AutoIncrement: autoInc,
					CreateTime:    createTime,
					UpdateTime:    updateTime,
					Collation:     collation,
					Comment:       comment,
				})
			}
		}
	}

	return map[string]any{
		"tables":   tables,
		"database": database,
	}, nil
}

func (t *Tool) fallbackMySQLTables(ctx context.Context, db *sql.DB, database string) (any, error) {
	query := fmt.Sprintf("SHOW FULL TABLES FROM `%s`;", database)
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return map[string]any{"tables": []TableMeta{}, "database": database, "error": err.Error()}, nil
	}
	defer rows.Close()

	var tables []TableMeta
	for rows.Next() {
		var name, tblType string
		if err := rows.Scan(&name, &tblType); err == nil {
			tType := "table"
			if strings.Contains(strings.ToUpper(tblType), "VIEW") {
				tType = "view"
			}
			tables = append(tables, TableMeta{
				Name: name,
				Type: tType,
			})
		}
	}
	return map[string]any{"tables": tables, "database": database}, nil
}

// handleGetTableSchema 获取指定表的字段、主键、索引与 DDL
func (t *Tool) handleGetTableSchema(ctx context.Context, connID, database, table string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}

	dbType := strings.ToLower(c.dbType)
	var schema TableSchema
	schema.Table = table

	if dbType == "sqlite" || dbType == "sqlite3" {
		// SQLite 获取列结构
		colRows, err := c.db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(`%s`);", table))
		if err == nil {
			defer colRows.Close()
			for colRows.Next() {
				var cid int
				var name, dType string
				var notnull, pk int
				var dfltValue *string
				if err := colRows.Scan(&cid, &name, &dType, &notnull, &dfltValue, &pk); err == nil {
					def := ""
					if dfltValue != nil {
						def = *dfltValue
					}
					isPK := pk > 0
					if isPK {
						schema.PrimaryKeys = append(schema.PrimaryKeys, name)
					}
					schema.Columns = append(schema.Columns, ColumnInfo{
						Name:         name,
						Type:         dType,
						IsNullable:   notnull == 0,
						IsPrimaryKey: isPK,
						DefaultVal:   def,
					})
				}
			}
		}

		// SQLite 获取 DDL
		_ = c.db.QueryRowContext(ctx, "SELECT sql FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&schema.DDL)

		// SQLite 获取索引
		idxRows, err := c.db.QueryContext(ctx, fmt.Sprintf("PRAGMA index_list(`%s`);", table))
		if err == nil {
			type rawIdx struct {
				name   string
				unique bool
			}
			var rawIndexes []rawIdx
			for idxRows.Next() {
				var seq int
				var idxName string
				var unique int
				var origin, partial string
				if err := idxRows.Scan(&seq, &idxName, &unique, &origin, &partial); err == nil {
					rawIndexes = append(rawIndexes, rawIdx{name: idxName, unique: unique == 1})
				}
			}
			_ = idxRows.Close()

			for _, ri := range rawIndexes {
				idx := IndexInfo{
					Name:     ri.name,
					IsUnique: ri.unique,
				}
				if colR, err := c.db.QueryContext(ctx, fmt.Sprintf("PRAGMA index_info(`%s`);", ri.name)); err == nil {
					for colR.Next() {
						var seqno, cid int
						var colName string
						if err := colR.Scan(&seqno, &cid, &colName); err == nil {
							idx.Columns = append(idx.Columns, colName)
						}
					}
					_ = colR.Close()
				}
				schema.Indexes = append(schema.Indexes, idx)
			}
		}
	} else {
		// MySQL: 切换库
		if database != "" {
			_, _ = c.db.ExecContext(ctx, fmt.Sprintf("USE `%s`;", database))
		}

		// 列信息 (使用 IFNULL 防范 NULL 导致的 Scan 异常)
		colQuery := `
			SELECT COLUMN_NAME, COLUMN_TYPE, IS_NULLABLE, COLUMN_KEY, IFNULL(COLUMN_DEFAULT, ''), IFNULL(EXTRA, ''), IFNULL(COLUMN_COMMENT, '')
			FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
			ORDER BY ORDINAL_POSITION;
		`
		colRows, err := c.db.QueryContext(ctx, colQuery, database, table)
		if err == nil {
			defer colRows.Close()
			for colRows.Next() {
				var colName, colType, isNull, colKey, defVal, extra, comment string
				if err := colRows.Scan(&colName, &colType, &isNull, &colKey, &defVal, &extra, &comment); err == nil {
					isPK := strings.ToUpper(colKey) == "PRI"
					if isPK {
						schema.PrimaryKeys = append(schema.PrimaryKeys, colName)
					}
					schema.Columns = append(schema.Columns, ColumnInfo{
						Name:         colName,
						Type:         colType,
						IsNullable:   strings.ToUpper(isNull) == "YES",
						IsPrimaryKey: isPK,
						IsAutoInc:    strings.Contains(strings.ToLower(extra), "auto_increment"),
						DefaultVal:   defVal,
						Comment:      comment,
					})
				}
			}
		}

		// DDL (SHOW CREATE TABLE)
		var tblName string
		_ = c.db.QueryRowContext(ctx, fmt.Sprintf("SHOW CREATE TABLE `%s`.`%s`;", database, table)).Scan(&tblName, &schema.DDL)

		// 索引 (优先使用标准的 SHOW INDEX FROM，实时精准且不受元数据权限和缓存限制)
		showIdxQuery := fmt.Sprintf("SHOW INDEX FROM `%s`.`%s`;", database, table)
		idxRows, err := c.db.QueryContext(ctx, showIdxQuery)
		if err == nil {
			defer idxRows.Close()
			indexMap := make(map[string]*IndexInfo)
			indexOrder := make([]string, 0)
			cols, colErr := idxRows.Columns()
			if colErr == nil {
				for idxRows.Next() {
					dest := make([]any, len(cols))
					valPointers := make([]any, len(cols))
					for i := range dest {
						valPointers[i] = &dest[i]
					}
					if err := idxRows.Scan(valPointers...); err == nil {
						var keyName, colName string
						var isUnique bool
						for i, colNameUpper := range cols {
							valStr := ""
							if dest[i] != nil {
								if b, ok := dest[i].([]byte); ok {
									valStr = string(b)
								} else {
									valStr = fmt.Sprintf("%v", dest[i])
								}
							}
							switch strings.ToUpper(colNameUpper) {
							case "KEY_NAME":
								keyName = valStr
							case "NON_UNIQUE":
								isUnique = (valStr == "0")
							case "COLUMN_NAME":
								colName = valStr
							}
						}
						if keyName != "" {
							if _, exists := indexMap[keyName]; !exists {
								indexMap[keyName] = &IndexInfo{
									Name:      keyName,
									IsUnique:  isUnique,
									IsPrimary: keyName == "PRIMARY",
								}
								indexOrder = append(indexOrder, keyName)
							}
							indexMap[keyName].Columns = append(indexMap[keyName].Columns, colName)
						}
					}
				}
				for _, name := range indexOrder {
					if idx, ok := indexMap[name]; ok {
						schema.Indexes = append(schema.Indexes, *idx)
					}
				}
			}
		}

		// 若 SHOW INDEX 未查到，使用 information_schema.STATISTICS 兜底
		if len(schema.Indexes) == 0 {
			statQuery := `
				SELECT INDEX_NAME, NON_UNIQUE, COLUMN_NAME
				FROM information_schema.STATISTICS
				WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
				ORDER BY INDEX_NAME, SEQ_IN_INDEX;
			`
			statRows, err := c.db.QueryContext(ctx, statQuery, database, table)
			if err == nil {
				defer statRows.Close()
				indexMap := make(map[string]*IndexInfo)
				for statRows.Next() {
					var keyName, colName string
					var nonUnique int
					if err := statRows.Scan(&keyName, &nonUnique, &colName); err == nil {
						if _, exists := indexMap[keyName]; !exists {
							indexMap[keyName] = &IndexInfo{
								Name:      keyName,
								IsUnique:  nonUnique == 0,
								IsPrimary: keyName == "PRIMARY",
							}
						}
						indexMap[keyName].Columns = append(indexMap[keyName].Columns, colName)
					}
				}
				for _, idx := range indexMap {
					schema.Indexes = append(schema.Indexes, *idx)
				}
			}
		}

		// 表属性 (Engine, Collation, Comment)
		var engine, collation, tblComment sql.NullString
		_ = c.db.QueryRowContext(ctx, `
			SELECT ENGINE, TABLE_COLLATION, TABLE_COMMENT
			FROM information_schema.TABLES
			WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
			LIMIT 1;
		`, database, table).Scan(&engine, &collation, &tblComment)
		if engine.Valid {
			schema.Engine = engine.String
		}
		if collation.Valid {
			schema.Collation = collation.String
			// 字符集通常为 collation 的前缀，如 utf8mb4_general_ci -> utf8mb4
			if parts := strings.Split(collation.String, "_"); len(parts) > 0 {
				schema.Charset = parts[0]
			}
		}
		if tblComment.Valid {
			schema.Comment = tblComment.String
		}
	}

	return schema, nil
}

// handleGetTableData 获取分页数据
func (t *Tool) handleGetTableData(ctx context.Context, req RequestPayload) (any, error) {
	c, err := t.getConn(req.ConnID)
	if err != nil {
		return nil, err
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 50
	}
	if pageSize > 500 {
		pageSize = 500
	}
	offset := (page - 1) * pageSize

	dbType := strings.ToLower(c.dbType)
	var tableName string
	if dbType == "sqlite" || dbType == "sqlite3" {
		tableName = fmt.Sprintf("`%s`", req.Table)
	} else {
		if req.Database != "" {
			tableName = fmt.Sprintf("`%s`.`%s`", req.Database, req.Table)
		} else {
			tableName = fmt.Sprintf("`%s`", req.Table)
		}
	}

	// 查询主键列表
	var primaryKeys []string
	if dbType == "sqlite" || dbType == "sqlite3" {
		colRows, _ := c.db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(`%s`);", req.Table))
		if colRows != nil {
			for colRows.Next() {
				var cid, notnull, pk int
				var name, dType string
				var dflt *string
				if err := colRows.Scan(&cid, &name, &dType, &notnull, &dflt, &pk); err == nil && pk > 0 {
					primaryKeys = append(primaryKeys, name)
				}
			}
			_ = colRows.Close()
		}
	} else {
		pkQuery := `
			SELECT COLUMN_NAME
			FROM information_schema.KEY_COLUMN_USAGE
			WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? AND CONSTRAINT_NAME = 'PRIMARY'
			ORDER BY ORDINAL_POSITION;
		`
		pkRows, _ := c.db.QueryContext(ctx, pkQuery, req.Database, req.Table)
		if pkRows != nil {
			for pkRows.Next() {
				var pkCol string
				if err := pkRows.Scan(&pkCol); err == nil {
					primaryKeys = append(primaryKeys, pkCol)
				}
			}
			_ = pkRows.Close()
		}
	}

	// 排序
	orderClause := ""
	if req.SortCol != "" {
		dir := "ASC"
		if strings.ToUpper(req.SortDir) == "DESC" {
			dir = "DESC"
		}
		orderClause = fmt.Sprintf("ORDER BY `%s` %s", req.SortCol, dir)
	}

	// 搜索过滤
	whereClause := ""
	if strings.TrimSpace(req.Filter) != "" {
		f := strings.TrimSpace(req.Filter)
		if !strings.HasPrefix(strings.ToUpper(f), "WHERE") {
			whereClause = "WHERE " + f
		} else {
			whereClause = f
		}
	}

	// 统计总数
	var totalCount int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM %s %s;", tableName, whereClause)
	_ = c.db.QueryRowContext(ctx, countSQL).Scan(&totalCount)

	// 分页查询数据
	dataSQL := fmt.Sprintf("SELECT * FROM %s %s %s LIMIT %d OFFSET %d;", tableName, whereClause, orderClause, pageSize, offset)

	start := time.Now()
	rows, err := c.db.QueryContext(ctx, dataSQL)
	if err != nil {
		return nil, fmt.Errorf("执行查询失败: %w", err)
	}
	defer rows.Close()

	res, err := scanRowsToResult(rows)
	if err != nil {
		return nil, err
	}
	res.TotalRows = totalCount
	res.ExecutionMs = time.Since(start).Milliseconds()
	res.IsQuery = true

	return map[string]any{
		"ok":          true,
		"columns":     res.Columns,
		"columnTypes": res.ColumnTypes,
		"primaryKeys": primaryKeys,
		"rows":        res.Rows,
		"totalRows":   totalCount,
		"executionMs": res.ExecutionMs,
		"result":      res,
		"page":        page,
		"pageSize":    pageSize,
		"database":    req.Database,
		"table":       req.Table,
	}, nil
}

// handleExecSQL 执行任意自定义 SQL
func (t *Tool) handleExecSQL(ctx context.Context, connID, database, sqlText string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}

	sqlText = strings.TrimSpace(sqlText)
	if sqlText == "" {
		return nil, errors.New("SQL 语句不能为空")
	}

	if c.dbType == "mysql" && database != "" {
		_, _ = c.db.ExecContext(ctx, fmt.Sprintf("USE `%s`;", database))
	}

	start := time.Now()
	trimmedUpper := strings.ToUpper(sqlText)

	// 判断是否为查询类语句 (SELECT / SHOW / EXPLAIN / DESC / PRAGMA)
	isQuery := strings.HasPrefix(trimmedUpper, "SELECT") ||
		strings.HasPrefix(trimmedUpper, "SHOW") ||
		strings.HasPrefix(trimmedUpper, "EXPLAIN") ||
		strings.HasPrefix(trimmedUpper, "DESCRIBE") ||
		strings.HasPrefix(trimmedUpper, "DESC ") ||
		strings.HasPrefix(trimmedUpper, "PRAGMA")

	if isQuery {
		rows, err := c.db.QueryContext(ctx, sqlText)
		if err != nil {
			return nil, fmt.Errorf("SQL 查询失败: %w", err)
		}
		defer rows.Close()

		res, err := scanRowsToResult(rows)
		if err != nil {
			return nil, err
		}
		res.ExecutionMs = time.Since(start).Milliseconds()
		res.IsQuery = true
		res.TotalRows = int64(len(res.Rows))
		return res, nil
	}

	// 否则作为 DML / DDL 执行
	execRes, err := c.db.ExecContext(ctx, sqlText)
	if err != nil {
		return nil, fmt.Errorf("SQL 执行失败: %w", err)
	}

	affected, _ := execRes.RowsAffected()
	lastID, _ := execRes.LastInsertId()
	return QueryResult{
		AffectedRows: affected,
		LastInsertID: lastID,
		ExecutionMs:  time.Since(start).Milliseconds(),
		IsQuery:      false,
	}, nil
}

// handleUpdateRow 就地编辑单元格更新行
func (t *Tool) handleUpdateRow(ctx context.Context, req RequestPayload) (any, error) {
	c, err := t.getConn(req.ConnID)
	if err != nil {
		return nil, err
	}
	if len(req.RowData) == 0 || len(req.PKValues) == 0 {
		return nil, errors.New("缺少更新数据或主键定位信息")
	}

	var tableName string
	if c.dbType == "sqlite" {
		tableName = fmt.Sprintf("`%s`", req.Table)
	} else {
		tableName = fmt.Sprintf("`%s`.`%s`", req.Database, req.Table)
	}

	// 构建 SET 字段
	var setClauses []string
	var args []any
	for k, v := range req.RowData {
		setClauses = append(setClauses, fmt.Sprintf("`%s` = ?", k))
		args = append(args, v)
	}

	// 构建 WHERE 主键条件
	var whereClauses []string
	for k, v := range req.PKValues {
		whereClauses = append(whereClauses, fmt.Sprintf("`%s` = ?", k))
		args = append(args, v)
	}

	sqlText := fmt.Sprintf("UPDATE %s SET %s WHERE %s;", tableName, strings.Join(setClauses, ", "), strings.Join(whereClauses, " AND "))
	res, err := c.db.ExecContext(ctx, sqlText, args...)
	if err != nil {
		return nil, fmt.Errorf("更新数据失败: %w", err)
	}
	affected, _ := res.RowsAffected()
	return map[string]any{"ok": true, "affectedRows": affected}, nil
}

// handleInsertRow 插入新行
func (t *Tool) handleInsertRow(ctx context.Context, req RequestPayload) (any, error) {
	c, err := t.getConn(req.ConnID)
	if err != nil {
		return nil, err
	}
	if len(req.RowData) == 0 {
		return nil, errors.New("插入数据不能为空")
	}

	var tableName string
	if c.dbType == "sqlite" {
		tableName = fmt.Sprintf("`%s`", req.Table)
	} else {
		tableName = fmt.Sprintf("`%s`.`%s`", req.Database, req.Table)
	}

	var cols []string
	var placeholders []string
	var args []any
	for k, v := range req.RowData {
		cols = append(cols, fmt.Sprintf("`%s`", k))
		placeholders = append(placeholders, "?")
		args = append(args, v)
	}

	sqlText := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s);", tableName, strings.Join(cols, ", "), strings.Join(placeholders, ", "))
	res, err := c.db.ExecContext(ctx, sqlText, args...)
	if err != nil {
		return nil, fmt.Errorf("插入行失败: %w", err)
	}
	lastID, _ := res.LastInsertId()
	return map[string]any{"ok": true, "affectedRows": 1, "lastInsertId": lastID}, nil
}

// handleDeleteRows 批量/单条删除行
func (t *Tool) handleDeleteRows(ctx context.Context, req RequestPayload) (any, error) {
	c, err := t.getConn(req.ConnID)
	if err != nil {
		return nil, err
	}

	targets := req.PKList
	if len(targets) == 0 && len(req.PKValues) > 0 {
		targets = []map[string]any{req.PKValues}
	}
	if len(targets) == 0 {
		return nil, errors.New("未指定要删除的行主键")
	}

	var tableName string
	if c.dbType == "sqlite" {
		tableName = fmt.Sprintf("`%s`", req.Table)
	} else {
		tableName = fmt.Sprintf("`%s`.`%s`", req.Database, req.Table)
	}

	var totalAffected int64
	for _, pkMap := range targets {
		var whereClauses []string
		var args []any
		for k, v := range pkMap {
			whereClauses = append(whereClauses, fmt.Sprintf("`%s` = ?", k))
			args = append(args, v)
		}
		if len(whereClauses) == 0 {
			continue
		}
		sqlText := fmt.Sprintf("DELETE FROM %s WHERE %s LIMIT 1;", tableName, strings.Join(whereClauses, " AND "))
		if c.dbType == "sqlite" {
			sqlText = fmt.Sprintf("DELETE FROM %s WHERE %s;", tableName, strings.Join(whereClauses, " AND "))
		}
		res, err := c.db.ExecContext(ctx, sqlText, args...)
		if err != nil {
			return nil, fmt.Errorf("删除失败: %w", err)
		}
		aff, _ := res.RowsAffected()
		totalAffected += aff
	}

	return map[string]any{"ok": true, "affectedRows": totalAffected, "deletedCount": totalAffected}, nil
}

// 通用扫描结果集行到 QueryResult 结构
func scanRowsToResult(rows *sql.Rows) (*QueryResult, error) {
	colTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}

	columns := make([]string, len(colTypes))
	typeNames := make([]string, len(colTypes))
	for i, ct := range colTypes {
		columns[i] = ct.Name()
		typeNames[i] = ct.DatabaseTypeName()
	}

	var resultRows []map[string]any
	for rows.Next() {
		values := make([]any, len(columns))
		valuePtrs := make([]any, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		rowMap := make(map[string]any, len(columns))
		for i, col := range columns {
			val := values[i]
			// 如果是 []byte 则转为 UTF-8 字符串
			if b, ok := val.([]byte); ok {
				rowMap[col] = string(b)
			} else {
				rowMap[col] = val
			}
		}
		resultRows = append(resultRows, rowMap)
	}

	return &QueryResult{
		Columns:     columns,
		ColumnTypes: typeNames,
		Rows:        resultRows,
	}, nil
}

// 辅助函数判断文件是否存在
func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

// handleRenameTable 重命名表
func (t *Tool) handleRenameTable(ctx context.Context, connID, database, oldTable, newTable string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}
	oldTable = strings.TrimSpace(oldTable)
	newTable = strings.TrimSpace(newTable)
	if oldTable == "" || newTable == "" {
		return nil, errors.New("原表名与新表名均不能为空")
	}

	var sqlText string
	if c.dbType == "sqlite" || c.dbType == "sqlite3" {
		sqlText = fmt.Sprintf("ALTER TABLE `%s` RENAME TO `%s`;", oldTable, newTable)
	} else {
		if database != "" {
			sqlText = fmt.Sprintf("RENAME TABLE `%s`.`%s` TO `%s`.`%s`;", database, oldTable, database, newTable)
		} else {
			sqlText = fmt.Sprintf("RENAME TABLE `%s` TO `%s`;", oldTable, newTable)
		}
	}

	if _, err := c.db.ExecContext(ctx, sqlText); err != nil {
		return nil, fmt.Errorf("重命名表失败: %w", err)
	}
	return map[string]any{"ok": true, "message": fmt.Sprintf("表已成功重命名为 %s", newTable)}, nil
}

// handleCopyTable 复制表 (支持仅结构或结构+数据)
func (t *Tool) handleCopyTable(ctx context.Context, connID, database, sourceTable, targetTable string, withData bool) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}
	sourceTable = strings.TrimSpace(sourceTable)
	targetTable = strings.TrimSpace(targetTable)
	if sourceTable == "" || targetTable == "" {
		return nil, errors.New("源表名与目标表名均不能为空")
	}

	if c.dbType == "sqlite" || c.dbType == "sqlite3" {
		var ddl string
		err := c.db.QueryRowContext(ctx, "SELECT sql FROM sqlite_master WHERE type='table' AND name=?;", sourceTable).Scan(&ddl)
		if err != nil {
			return nil, fmt.Errorf("读取源表建表语句失败: %w", err)
		}
		newDDL := strings.Replace(ddl, fmt.Sprintf("`%s`", sourceTable), fmt.Sprintf("`%s`", targetTable), 1)
		if newDDL == ddl {
			newDDL = strings.Replace(ddl, sourceTable, targetTable, 1)
		}
		if _, err := c.db.ExecContext(ctx, newDDL); err != nil {
			return nil, fmt.Errorf("创建副本表失败: %w", err)
		}
		if withData {
			copySQL := fmt.Sprintf("INSERT INTO `%s` SELECT * FROM `%s`;", targetTable, sourceTable)
			_, _ = c.db.ExecContext(ctx, copySQL)
		}
	} else {
		var createSQL, insertSQL string
		if database != "" {
			createSQL = fmt.Sprintf("CREATE TABLE `%s`.`%s` LIKE `%s`.`%s`;", database, targetTable, database, sourceTable)
			insertSQL = fmt.Sprintf("INSERT INTO `%s`.`%s` SELECT * FROM `%s`.`%s`;", database, targetTable, database, sourceTable)
		} else {
			createSQL = fmt.Sprintf("CREATE TABLE `%s` LIKE `%s`;", targetTable, sourceTable)
			insertSQL = fmt.Sprintf("INSERT INTO `%s` SELECT * FROM `%s`;", targetTable, sourceTable)
		}

		if _, err := c.db.ExecContext(ctx, createSQL); err != nil {
			return nil, fmt.Errorf("复制表结构失败: %w", err)
		}
		if withData {
			if _, err := c.db.ExecContext(ctx, insertSQL); err != nil {
				return nil, fmt.Errorf("复制表数据失败: %w", err)
			}
		}
	}

	return map[string]any{"ok": true, "message": fmt.Sprintf("成功创建副本表 %s", targetTable)}, nil
}

// handleTruncateTable 清空表数据
func (t *Tool) handleTruncateTable(ctx context.Context, connID, database, table string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}
	table = strings.TrimSpace(table)
	if table == "" {
		return nil, errors.New("表名不能为空")
	}

	if c.dbType == "sqlite" || c.dbType == "sqlite3" {
		_, err := c.db.ExecContext(ctx, fmt.Sprintf("DELETE FROM `%s`;", table))
		if err != nil {
			return nil, fmt.Errorf("清空表失败: %w", err)
		}
		_, _ = c.db.ExecContext(ctx, fmt.Sprintf("DELETE FROM sqlite_sequence WHERE name = '%s';", table))
	} else {
		var sqlText string
		if database != "" {
			sqlText = fmt.Sprintf("TRUNCATE TABLE `%s`.`%s`;", database, table)
		} else {
			sqlText = fmt.Sprintf("TRUNCATE TABLE `%s`;", table)
		}
		if _, err := c.db.ExecContext(ctx, sqlText); err != nil {
			return nil, fmt.Errorf("清空表失败: %w", err)
		}
	}

	return map[string]any{"ok": true, "message": fmt.Sprintf("表 %s 数据已清空", table)}, nil
}

// handleDropTable 删除数据表
func (t *Tool) handleDropTable(ctx context.Context, connID, database, table string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}
	table = strings.TrimSpace(table)
	if table == "" {
		return nil, errors.New("表名不能为空")
	}

	var sqlText string
	if c.dbType == "sqlite" || c.dbType == "sqlite3" {
		sqlText = fmt.Sprintf("DROP TABLE IF EXISTS `%s`;", table)
	} else {
		if database != "" {
			sqlText = fmt.Sprintf("DROP TABLE IF EXISTS `%s`.`%s`;", database, table)
		} else {
			sqlText = fmt.Sprintf("DROP TABLE IF EXISTS `%s`;", table)
		}
	}

	if _, err := c.db.ExecContext(ctx, sqlText); err != nil {
		return nil, fmt.Errorf("删除表失败: %w", err)
	}
	return map[string]any{"ok": true, "message": fmt.Sprintf("表 %s 已成功删除", table)}, nil
}

// handleCreateDatabase 创建数据库 (仅限 MySQL)
func (t *Tool) handleCreateDatabase(ctx context.Context, connID, database, charset, collation string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}
	if c.dbType == "sqlite" || c.dbType == "sqlite3" {
		return nil, errors.New("SQLite 数据库为单文件存储，不支持创建独立数据库")
	}
	database = strings.TrimSpace(database)
	if database == "" {
		return nil, errors.New("数据库名称不能为空")
	}
	charset = strings.TrimSpace(charset)
	if charset == "" {
		charset = "utf8mb4"
	}
	collation = strings.TrimSpace(collation)
	if collation == "" {
		collation = "utf8mb4_general_ci"
	}

	sqlText := fmt.Sprintf("CREATE DATABASE `%s` CHARACTER SET %s COLLATE %s;", strings.ReplaceAll(database, "`", "``"), charset, collation)
	if _, err := c.db.ExecContext(ctx, sqlText); err != nil {
		return nil, fmt.Errorf("创建数据库失败: %w", err)
	}
	return map[string]any{"ok": true, "database": database, "message": fmt.Sprintf("数据库 %s 创建成功", database)}, nil
}

// handleDropDatabase 删除数据库 (仅限 MySQL)
func (t *Tool) handleDropDatabase(ctx context.Context, connID, database string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}
	if c.dbType == "sqlite" || c.dbType == "sqlite3" {
		return nil, errors.New("SQLite 数据库不支持删除数据库操作")
	}
	database = strings.TrimSpace(database)
	if database == "" {
		return nil, errors.New("数据库名称不能为空")
	}
	lowerDb := strings.ToLower(database)
	if lowerDb == "information_schema" || lowerDb == "mysql" || lowerDb == "performance_schema" || lowerDb == "sys" {
		return nil, fmt.Errorf("禁止删除系统内置保护数据库: %s", database)
	}

	sqlText := fmt.Sprintf("DROP DATABASE `%s`;", strings.ReplaceAll(database, "`", "``"))
	if _, err := c.db.ExecContext(ctx, sqlText); err != nil {
		return nil, fmt.Errorf("删除数据库失败: %w", err)
	}
	return map[string]any{"ok": true, "database": database, "message": fmt.Sprintf("数据库 %s 已被彻底删除", database)}, nil
}

// handleDumpTableSQL 导出整表 SQL 脚本 (保留兼容)
func (t *Tool) handleDumpTableSQL(ctx context.Context, connID, database, table, dumpType string) (any, error) {
	return t.handleDumpSQL(ctx, RequestPayload{
		ConnID:   connID,
		Database: database,
		Table:    table,
		DumpType: dumpType,
	})
}

// handleDumpSQL 导出数据库或指定表的 SQL 脚本 (支持选择多个表、针对每张表个性化配置结构/数据、是否带 DROP TABLE)
func (t *Tool) handleDumpSQL(ctx context.Context, req RequestPayload) (any, error) {
	c, err := t.getConn(req.ConnID)
	if err != nil {
		return nil, err
	}

	database := strings.TrimSpace(req.Database)
	if c.dbType == "mysql" && database != "" {
		_, _ = c.db.ExecContext(ctx, fmt.Sprintf("USE `%s`;", database))
	}

	// 全局默认 dumpType 分析
	globalDumpType := strings.ToLower(strings.TrimSpace(req.DumpType))
	if globalDumpType == "" || globalDumpType == "all" {
		globalDumpType = "both"
	}
	globalIncludeStructure := (globalDumpType == "both" || globalDumpType == "structure" || globalDumpType == "schema")
	globalIncludeData := (globalDumpType == "both" || globalDumpType == "data")

	includeDrop := true
	if req.DropTable != nil {
		includeDrop = *req.DropTable
	}

	type resolvedTableDump struct {
		name             string
		dumpType         string
		includeStructure bool
		includeData      bool
	}

	var targetTables []resolvedTableDump

	// 1. 优先从针对各表的独立配置 TableConfigs 中获取
	if len(req.TableConfigs) > 0 {
		for _, cfg := range req.TableConfigs {
			tbl := strings.TrimSpace(cfg.Table)
			if tbl == "" {
				continue
			}
			tDumpType := strings.ToLower(strings.TrimSpace(cfg.DumpType))
			if tDumpType == "" {
				tDumpType = globalDumpType
			}
			incStruct := (tDumpType == "both" || tDumpType == "structure" || tDumpType == "schema")
			incData := (tDumpType == "both" || tDumpType == "data")
			if !incStruct && !incData {
				incStruct = true
				incData = true
				tDumpType = "both"
			}
			targetTables = append(targetTables, resolvedTableDump{
				name:             tbl,
				dumpType:         tDumpType,
				includeStructure: incStruct,
				includeData:      incData,
			})
		}
	} else if len(req.Tables) > 0 {
		for _, tbl := range req.Tables {
			tbl = strings.TrimSpace(tbl)
			if tbl != "" {
				targetTables = append(targetTables, resolvedTableDump{
					name:             tbl,
					dumpType:         globalDumpType,
					includeStructure: globalIncludeStructure,
					includeData:      globalIncludeData,
				})
			}
		}
	} else if strings.TrimSpace(req.Table) != "" {
		tbl := strings.TrimSpace(req.Table)
		targetTables = []resolvedTableDump{
			{
				name:             tbl,
				dumpType:         globalDumpType,
				includeStructure: globalIncludeStructure,
				includeData:      globalIncludeData,
			},
		}
	} else {
		// 未指定表，则默认导出该库下所有表
		if c.dbType == "sqlite" {
			rows, err := c.db.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name;")
			if err != nil {
				return nil, fmt.Errorf("读取 SQLite 数据表失败: %w", err)
			}
			defer rows.Close()
			for rows.Next() {
				var name string
				if err := rows.Scan(&name); err == nil && name != "" {
					targetTables = append(targetTables, resolvedTableDump{
						name:             name,
						dumpType:         globalDumpType,
						includeStructure: globalIncludeStructure,
						includeData:      globalIncludeData,
					})
				}
			}
		} else {
			rows, err := c.db.QueryContext(ctx, "SELECT TABLE_NAME FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? AND TABLE_TYPE = 'BASE TABLE' ORDER BY TABLE_NAME;", database)
			if err != nil {
				// 回退使用 SHOW TABLES
				qFallback := fmt.Sprintf("SHOW TABLES FROM `%s`;", database)
				fbRows, fbErr := c.db.QueryContext(ctx, qFallback)
				if fbErr != nil {
					return nil, fmt.Errorf("读取 MySQL 数据表失败: %w", fbErr)
				}
				defer fbRows.Close()
				for fbRows.Next() {
					var name string
					if err := fbRows.Scan(&name); err == nil && name != "" {
						targetTables = append(targetTables, resolvedTableDump{
							name:             name,
							dumpType:         globalDumpType,
							includeStructure: globalIncludeStructure,
							includeData:      globalIncludeData,
						})
					}
				}
			} else {
				defer rows.Close()
				for rows.Next() {
					var name string
					if err := rows.Scan(&name); err == nil && name != "" {
						targetTables = append(targetTables, resolvedTableDump{
							name:             name,
							dumpType:         globalDumpType,
							includeStructure: globalIncludeStructure,
							includeData:      globalIncludeData,
						})
					}
				}
			}
		}
	}

	if len(targetTables) == 0 {
		return nil, errors.New("未选择或未找到任何可导出的数据表")
	}

	var sb strings.Builder
	sb.WriteString("-- ========================================================\n")
	sb.WriteString("-- Toolbox Database Client SQL Dump\n")
	if database != "" {
		sb.WriteString(fmt.Sprintf("-- Database: %s\n", database))
	}
	sb.WriteString(fmt.Sprintf("-- Export Date: %s\n", time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("-- Server Type: %s\n", strings.ToUpper(c.dbType)))
	sb.WriteString(fmt.Sprintf("-- Global Default Dump Type: %s\n", globalDumpType))
	sb.WriteString(fmt.Sprintf("-- Tables Count: %d\n", len(targetTables)))
	sb.WriteString("-- ========================================================\n\n")

	if c.dbType == "mysql" {
		sb.WriteString("SET NAMES utf8mb4;\n")
		sb.WriteString("SET FOREIGN_KEY_CHECKS = 0;\n\n")

		includeCreateDB := true
		if req.CreateDB != nil {
			includeCreateDB = *req.CreateDB
		}

		if database != "" {
			if includeCreateDB {
				sb.WriteString(fmt.Sprintf("-- ----------------------------\n-- Database structure for `%s`\n-- ----------------------------\n", database))
				var dbName, createDBSQL string
				err := c.db.QueryRowContext(ctx, fmt.Sprintf("SHOW CREATE DATABASE `%s`;", database)).Scan(&dbName, &createDBSQL)
				if err == nil && createDBSQL != "" {
					if !strings.Contains(strings.ToUpper(createDBSQL), "IF NOT EXISTS") {
						createDBSQL = strings.Replace(createDBSQL, "CREATE DATABASE", "CREATE DATABASE IF NOT EXISTS", 1)
					}
					sb.WriteString(createDBSQL)
					sb.WriteString(";\n")
				} else {
					sb.WriteString(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET utf8mb4;\n", database))
				}
				sb.WriteString(fmt.Sprintf("USE `%s`;\n\n", database))
			} else {
				sb.WriteString(fmt.Sprintf("USE `%s`;\n\n", database))
			}
		}
	} else {
		sb.WriteString("PRAGMA foreign_keys = OFF;\n\n")
	}

	totalRowCount := 0
	exportedTableNames := make([]string, 0, len(targetTables))

	for _, target := range targetTables {
		table := target.name
		exportedTableNames = append(exportedTableNames, table)

		// 3.1 表结构 (DDL)
		if target.includeStructure {
			sb.WriteString(fmt.Sprintf("-- ----------------------------\n-- Table structure for `%s` (mode: %s)\n-- ----------------------------\n", table, target.dumpType))
			if includeDrop {
				sb.WriteString(fmt.Sprintf("DROP TABLE IF EXISTS `%s`;\n", table))
			}
			if c.dbType == "mysql" {
				var tblName, createDDL string
				var query string
				if database != "" {
					query = fmt.Sprintf("SHOW CREATE TABLE `%s`.`%s`;", database, table)
				} else {
					query = fmt.Sprintf("SHOW CREATE TABLE `%s`;", table)
				}
				err := c.db.QueryRowContext(ctx, query).Scan(&tblName, &createDDL)
				if err != nil {
					return nil, fmt.Errorf("获取表 %s 建表 DDL 失败: %w", table, err)
				}
				sb.WriteString(createDDL)
				sb.WriteString(";\n\n")
			} else {
				var createDDL string
				err := c.db.QueryRowContext(ctx, "SELECT sql FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&createDDL)
				if err != nil {
					return nil, fmt.Errorf("获取 SQLite 表 %s 建表 DDL 失败: %w", table, err)
				}
				sb.WriteString(createDDL)
				sb.WriteString(";\n\n")
			}
		}

		// 3.2 表数据 (INSERT)
		if target.includeData {
			sb.WriteString(fmt.Sprintf("-- ----------------------------\n-- Records of `%s`\n-- ----------------------------\n", table))
			var selectSQL string
			if c.dbType == "mysql" && database != "" {
				selectSQL = fmt.Sprintf("SELECT * FROM `%s`.`%s`;", database, table)
			} else {
				selectSQL = fmt.Sprintf("SELECT * FROM `%s`;", table)
			}
			rows, err := c.db.QueryContext(ctx, selectSQL)
			if err != nil {
				return nil, fmt.Errorf("查询表 %s 数据失败: %w", table, err)
			}

			cols, err := rows.Columns()
			if err != nil {
				rows.Close()
				return nil, err
			}

			escapedCols := make([]string, len(cols))
			for i, col := range cols {
				escapedCols[i] = fmt.Sprintf("`%s`", strings.ReplaceAll(col, "`", "``"))
			}
			colsPart := strings.Join(escapedCols, ", ")

			batchSize := 100
			var currentBatchValues []string
			tableRowCount := 0

			for rows.Next() {
				tableRowCount++
				totalRowCount++
				dest := make([]any, len(cols))
				valPointers := make([]any, len(cols))
				for i := range dest {
					valPointers[i] = &dest[i]
				}
				if err := rows.Scan(valPointers...); err != nil {
					rows.Close()
					return nil, fmt.Errorf("扫描表 %s 行数据失败: %w", table, err)
				}

				valStrs := make([]string, len(cols))
				for i, v := range dest {
					if v == nil {
						valStrs[i] = "NULL"
					} else {
						switch val := v.(type) {
						case []byte:
							s := string(val)
							s = strings.ReplaceAll(s, "\\", "\\\\")
							s = strings.ReplaceAll(s, "'", "\\'")
							s = strings.ReplaceAll(s, "\r", "\\r")
							s = strings.ReplaceAll(s, "\n", "\\n")
							valStrs[i] = fmt.Sprintf("'%s'", s)
						case string:
							s := val
							s = strings.ReplaceAll(s, "\\", "\\\\")
							s = strings.ReplaceAll(s, "'", "\\'")
							s = strings.ReplaceAll(s, "\r", "\\r")
							s = strings.ReplaceAll(s, "\n", "\\n")
							valStrs[i] = fmt.Sprintf("'%s'", s)
						case time.Time:
							valStrs[i] = fmt.Sprintf("'%s'", val.Format("2006-01-02 15:04:05"))
						case bool:
							if val {
								valStrs[i] = "1"
							} else {
								valStrs[i] = "0"
							}
						case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
							valStrs[i] = fmt.Sprintf("%d", val)
						case float32, float64:
							valStrs[i] = fmt.Sprintf("%v", val)
						default:
							valStrs[i] = fmt.Sprintf("'%v'", val)
						}
					}
				}
				currentBatchValues = append(currentBatchValues, fmt.Sprintf("(%s)", strings.Join(valStrs, ", ")))

				if len(currentBatchValues) >= batchSize {
					sb.WriteString(fmt.Sprintf("INSERT INTO `%s` (%s) VALUES\n  %s;\n", table, colsPart, strings.Join(currentBatchValues, ",\n  ")))
					currentBatchValues = currentBatchValues[:0]
				}
			}
			rows.Close()

			if len(currentBatchValues) > 0 {
				sb.WriteString(fmt.Sprintf("INSERT INTO `%s` (%s) VALUES\n  %s;\n", table, colsPart, strings.Join(currentBatchValues, ",\n  ")))
			}
			if tableRowCount == 0 {
				sb.WriteString(fmt.Sprintf("-- Table `%s` has no records.\n", table))
			}
			sb.WriteString("\n")
		}
	}

	if c.dbType == "mysql" {
		sb.WriteString("SET FOREIGN_KEY_CHECKS = 1;\n")
	} else {
		sb.WriteString("PRAGMA foreign_keys = ON;\n")
	}

	return map[string]any{
		"ok":         true,
		"sql":        sb.String(),
		"rowCount":   totalRowCount,
		"tableCount": len(targetTables),
		"tables":     exportedTableNames,
		"database":   database,
		"dumpType":   globalDumpType,
	}, nil
}

// splitSQLStatements 将一段可能包含多条语句、注释与引号的 SQL 文本智能拆分为单条语句切片
func splitSQLStatements(script string) []string {
	var statements []string
	var current strings.Builder
	inSingleQuote := false
	inDoubleQuote := false
	inBacktick := false
	inLineComment := false
	inBlockComment := false
	runes := []rune(script)
	n := len(runes)

	for i := 0; i < n; i++ {
		r := runes[i]
		next := rune(0)
		if i+1 < n {
			next = runes[i+1]
		}

		// 单行注释 -- 或 #
		if inLineComment {
			if r == '\n' {
				inLineComment = false
			}
			continue
		}

		// 块注释 /* ... */
		if inBlockComment {
			if r == '*' && next == '/' {
				inBlockComment = false
				i++ // 跳过 '/'
			}
			continue
		}

		// 字符串与标识符内部
		if inSingleQuote {
			current.WriteRune(r)
			if r == '\\' && i+1 < n {
				i++
				current.WriteRune(runes[i])
			} else if r == '\'' {
				inSingleQuote = false
			}
			continue
		}
		if inDoubleQuote {
			current.WriteRune(r)
			if r == '\\' && i+1 < n {
				i++
				current.WriteRune(runes[i])
			} else if r == '"' {
				inDoubleQuote = false
			}
			continue
		}
		if inBacktick {
			current.WriteRune(r)
			if r == '`' {
				inBacktick = false
			}
			continue
		}

		// 检查注释开始
		if r == '-' && next == '-' {
			inLineComment = true
			i++
			continue
		}
		if r == '#' {
			inLineComment = true
			continue
		}
		if r == '/' && next == '*' {
			inBlockComment = true
			i++
			continue
		}

		// 检查引号开始
		if r == '\'' {
			inSingleQuote = true
			current.WriteRune(r)
			continue
		}
		if r == '"' {
			inDoubleQuote = true
			current.WriteRune(r)
			continue
		}
		if r == '`' {
			inBacktick = true
			current.WriteRune(r)
			continue
		}

		// 分号作为语句分隔符
		if r == ';' {
			stmt := strings.TrimSpace(current.String())
			if stmt != "" {
				statements = append(statements, stmt)
			}
			current.Reset()
			continue
		}

		current.WriteRune(r)
	}

	if stmt := strings.TrimSpace(current.String()); stmt != "" {
		statements = append(statements, stmt)
	}

	return statements
}

// handleExecSQLScript 运行多条 SQL 脚本
func (t *Tool) handleExecSQLScript(ctx context.Context, connID, database, scriptText string) (any, error) {
	c, err := t.getConn(connID)
	if err != nil {
		return nil, err
	}
	if c.dbType == "mysql" && database != "" {
		_, _ = c.db.ExecContext(ctx, fmt.Sprintf("USE `%s`;", database))
	}

	statements := splitSQLStatements(scriptText)
	if len(statements) == 0 {
		return nil, errors.New("未检测到有效的 SQL 语句")
	}

	start := time.Now()
	successCount := 0
	errorCount := 0
	var errorDetails []string

	for idx, stmt := range statements {
		_, err := c.db.ExecContext(ctx, stmt)
		if err != nil {
			errorCount++
			preview := stmt
			if len(preview) > 60 {
				preview = preview[:60] + "..."
			}
			errorDetails = append(errorDetails, fmt.Sprintf("第 %d 条语句执行失败 [%s]: %v", idx+1, preview, err))
		} else {
			successCount++
		}
	}

	return map[string]any{
		"ok":          errorCount == 0,
		"total":       len(statements),
		"success":     successCount,
		"failed":      errorCount,
		"errors":      errorDetails,
		"executionMs": time.Since(start).Milliseconds(),
	}, nil
}
