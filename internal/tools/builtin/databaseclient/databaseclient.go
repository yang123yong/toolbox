// Package databaseclient 提供「关系型数据库管理与调试工具」内置模块：
//
//   - 支持 MySQL / MariaDB 与 SQLite（本地文件）双引擎统一连接管理
//   - 支持实例树、多 Database/Schema 切换、数据表 (Tables) 与视图 (Views) 元数据浏览
//   - 提供高性能分页数据表格，支持字段排序、条件搜索、单行增删改
//   - 提供交互式多 Tab SQL 查询控制台，支持快捷执行、语法统计与历史记录
//   - 支持一键导出（CSV / JSON / SQL INSERT / DDL 建表脚本）与 SQL 脚本流式执行
//
// 架构拆分说明：
//   - databaseclient.go: 工具元数据定义、初始化构造与动作请求路由分发 (Router/Dispatcher)
//   - types.go: 统一领域模型、连接参数、元数据 DTO 与请求响应结构体定义
//   - conn.go: 驱动初始化、数据库连通性测试与长连接池生命周期管理
//   - metadata.go: 数据库、数据表、视图列表检索及列结构、索引、DDL 元数据提取
//   - data_ops.go: 高性能分页查询、单句 SQL 交互执行、就地行编辑与增删改
//   - table_ops.go: 表与库级 DDL 调度（重命名、复制表、清空表、删除表、新建/删除库）
//   - dump.go: 库/表级 SQL 转储与备份导出引擎（DDL 生成与批量 INSERT 构建）
//   - script_runner.go: 复杂 SQL 脚本语句分词器与流式批次执行引擎
package databaseclient

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"toolbox/internal/tools"
)

// ToolID 工具唯一注册标识符
const ToolID = "database-client"

// Action 常量定义：定义前端与后端调度交互的全部原子指令
const (
	ActionTestConnect     = "test-connect"      // 测试数据库连通性
	ActionConnect         = "connect"           // 建立并缓存长连接
	ActionDisconnect      = "disconnect"        // 断开并释放指定连接
	ActionListDatabases   = "list-databases"    // 获取数据库 / Schema 列表
	ActionListTables      = "list-tables"       // 获取指定库下的数据表与视图列表
	ActionGetTableSchema  = "get-table-schema"  // 获取表字段、索引与 DDL 结构
	ActionGetTableData    = "get-table-data"    // 获取表内分页数据与过滤统计
	ActionExecSQL         = "exec-sql"          // 执行自定义 SQL 语句
	ActionUpdateRow       = "update-row"        // 单行就地单元格更新
	ActionInsertRow       = "insert-row"        // 插入新数据行
	ActionBatchCommit     = "batch-commit"      // 单事务批量提交修改与新增行
	ActionDeleteRows      = "delete-rows"       // 批量或按主键删除数据行
	ActionRenameTable     = "rename-table"      // 重命名数据表
	ActionCopyTable       = "copy-table"        // 复制数据表（结构或结构+数据）
	ActionTruncateTable   = "truncate-table"    // 清空数据表数据
	ActionDropTable       = "drop-table"        // 删除数据表
	ActionCreateDatabase  = "create-database"   // 创建新数据库
	ActionDropDatabase    = "drop-database"     // 删除指定数据库
	ActionDumpTableSQL    = "dump-table-sql"    // 导出单表 SQL 转储脚本
	ActionDumpDatabaseSQL = "dump-database-sql" // 导出整库或批量表 SQL 转储脚本
	ActionExecSQLScript   = "exec-sql-script"   // 流式执行多条 SQL 脚本文件
)

// Tool 实现 tools.Tool 接口，承载关系型数据库管理工具的核心运行时
type Tool struct {
	mu          sync.RWMutex                 // 保护 connections 连接映射表的全局读写锁
	connections map[string]*activeConnection // 活跃连接实例注册表 (以 connID 为键)
}

// New 创建并初始化 Tool 工具实例
func New() *Tool {
	return &Tool{
		connections: make(map[string]*activeConnection),
	}
}

// Info 返回该工具在客户端展示与注册所需的完整元数据说明
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "数据库管理工具",
		Description: "支持 MySQL 与 SQLite 本地双引擎连接、库表树元数据浏览、分页数据表格与就地编辑、多 Tab SQL 控制台与建表 DDL 查看",
		Category:    tools.CatDev,
		Tags:        []string{"Database", "SQL", "MySQL", "SQLite", "DBA"},
		Keywords:    []string{"db", "database", "mysql", "sqlite", "sql", "navicat", "dbeaver"},
		Icon:        "database",
		Order:       30,
		Runtime:     tools.RuntimeBackend,
		Stage:       tools.StageStable,
		Version:     "1.0.0",
		DocPath:     "docs/数据库客户端使用说明.md",
	}
}

// Close 释放关闭当前工具实例所持有的所有活跃数据库长连接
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

// Run 统一处理前端 RPC 调用，负责 JSON 参数反序列化并路由分发到专属领域方法
func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var req RequestPayload
	if strings.TrimSpace(payload) != "" {
		if err := json.Unmarshal([]byte(payload), &req); err != nil {
			return nil, fmt.Errorf("解析请求参数失败: %w", err)
		}
	}

	switch req.Action {
	// 1. 连接生命周期管理 (conn.go)
	case ActionTestConnect:
		return t.handleTestConnect(ctx, req.Options)
	case ActionConnect:
		return t.handleConnect(ctx, req.Options)
	case ActionDisconnect:
		return t.handleDisconnect(req.ConnID)

	// 2. 库表与字段元数据查询 (metadata.go)
	case ActionListDatabases:
		return t.handleListDatabases(ctx, req.ConnID)
	case ActionListTables:
		return t.handleListTables(ctx, req.ConnID, req.Database)
	case ActionGetTableSchema:
		return t.handleGetTableSchema(ctx, req.ConnID, req.Database, req.Table)

	// 3. 数据网格查询与原地编辑 (data_ops.go)
	case ActionGetTableData:
		return t.handleGetTableData(ctx, req)
	case ActionExecSQL:
		return t.handleExecSQL(ctx, req.ConnID, req.Database, req.SQL)
	case ActionUpdateRow:
		return t.handleUpdateRow(ctx, req)
	case ActionInsertRow:
		return t.handleInsertRow(ctx, req)
	case ActionBatchCommit:
		return t.handleBatchCommit(ctx, req)
	case ActionDeleteRows:
		return t.handleDeleteRows(ctx, req)

	// 4. 表结构与数据库 DDL 操作 (table_ops.go)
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

	// 5. SQL 转储导出 (dump.go)
	case ActionDumpTableSQL, ActionDumpDatabaseSQL:
		return t.handleDumpSQL(ctx, req)

	// 6. 批次脚本流式执行 (script_runner.go)
	case ActionExecSQLScript:
		return t.handleExecSQLScript(ctx, req.ConnID, req.Database, req.SQL, req.StopOnError)

	default:
		return nil, fmt.Errorf("未知操作: %s", req.Action)
	}
}
