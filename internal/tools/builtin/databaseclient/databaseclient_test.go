package databaseclient

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDatabaseClient_SQLiteFlow(t *testing.T) {
	ctx := context.Background()
	tool := New()
	defer tool.Close()

	// 1. 创建临时 sqlite 文件
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_app.db")

	opts := ConnectOptions{
		ID:       "conn_test_sqlite",
		Type:     "sqlite",
		Name:     "Test SQLite",
		FilePath: dbPath,
	}

	// 2. 测试连接
	testRes, err := tool.handleTestConnect(ctx, opts)
	if err != nil {
		t.Fatalf("handleTestConnect failed: %v", err)
	}
	mTest := testRes.(map[string]any)
	if !mTest["ok"].(bool) {
		t.Fatalf("Test connect not ok: %v", mTest["error"])
	}

	// 3. 正式连接
	connRes, err := tool.handleConnect(ctx, opts)
	if err != nil {
		t.Fatalf("handleConnect failed: %v", err)
	}
	mConn := connRes.(map[string]any)
	if !mConn["ok"].(bool) {
		t.Fatalf("Connect not ok: %v", connRes)
	}

	// 4. 执行 DDL 建表
	createSQL := `
		CREATE TABLE users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL,
			email TEXT,
			age INTEGER,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`
	_, err = tool.handleExecSQL(ctx, opts.ID, "main", createSQL)
	if err != nil {
		t.Fatalf("Create table failed: %v", err)
	}

	// 5. 列出表
	tblRes, err := tool.handleListTables(ctx, opts.ID, "main")
	if err != nil {
		t.Fatalf("List tables failed: %v", err)
	}
	mTbl := tblRes.(map[string]any)
	tables := mTbl["tables"].([]TableMeta)
	if len(tables) == 0 || tables[0].Name != "users" {
		t.Fatalf("Expected table 'users', got: %+v", tables)
	}

	// 6. 获取表结构与 DDL
	schemaRes, err := tool.handleGetTableSchema(ctx, opts.ID, "main", "users")
	if err != nil {
		t.Fatalf("Get schema failed: %v", err)
	}
	schema := schemaRes.(TableSchema)
	if len(schema.Columns) < 4 {
		t.Fatalf("Expected at least 4 columns, got: %+v", schema.Columns)
	}

	// 7. 插入行测试
	insRes, err := tool.handleInsertRow(ctx, RequestPayload{
		ConnID: opts.ID,
		Table:  "users",
		RowData: map[string]any{
			"username": "alice",
			"email":    "alice@example.com",
			"age":      28,
		},
	})
	if err != nil {
		t.Fatalf("Insert row failed: %v", err)
	}
	mIns := insRes.(map[string]any)
	if !mIns["ok"].(bool) {
		t.Fatalf("Insert row not ok: %+v", insRes)
	}

	// 8. 分页查询
	dataRes, err := tool.handleGetTableData(ctx, RequestPayload{
		ConnID:   opts.ID,
		Table:    "users",
		Page:     1,
		PageSize: 10,
	})
	if err != nil {
		t.Fatalf("Get table data failed: %v", err)
	}
	mData := dataRes.(map[string]any)
	qResult := mData["result"].(*QueryResult)
	if len(qResult.Rows) != 1 {
		t.Fatalf("Expected 1 row, got %d", len(qResult.Rows))
	}
	if qResult.Rows[0]["username"] != "alice" {
		t.Fatalf("Expected username alice, got %v", qResult.Rows[0]["username"])
	}

	// 9. 更新行测试
	_, err = tool.handleUpdateRow(ctx, RequestPayload{
		ConnID: opts.ID,
		Table:  "users",
		RowData: map[string]any{
			"age": 29,
		},
		PKValues: map[string]any{
			"id": 1,
		},
	})
	if err != nil {
		t.Fatalf("Update row failed: %v", err)
	}

	// 10. 删除行测试
	_, err = tool.handleDeleteRows(ctx, RequestPayload{
		ConnID: opts.ID,
		Table:  "users",
		PKValues: map[string]any{
			"id": 1,
		},
	})
	if err != nil {
		t.Fatalf("Delete row failed: %v", err)
	}

	// 验证删除后为空
	emptyRes, _ := tool.handleGetTableData(ctx, RequestPayload{
		ConnID: opts.ID,
		Table:  "users",
	})
	mEmpty := emptyRes.(map[string]any)
	qEmpty := mEmpty["result"].(*QueryResult)
	if len(qEmpty.Rows) != 0 {
		t.Fatalf("Expected 0 rows after delete, got %d", len(qEmpty.Rows))
	}

	// 验证文件存在
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("Database file not found: %v", err)
	}

	// 11. 测试 splitSQLStatements 与 handleExecSQLScript
	script := `
		-- 创建测试表
		CREATE TABLE logs (id INTEGER PRIMARY KEY, msg TEXT);
		INSERT INTO logs (id, msg) VALUES (1, 'hello;world');
		INSERT INTO logs (id, msg) VALUES (2, 'line2');
	`
	stmts := splitSQLStatements(script)
	if len(stmts) != 3 {
		t.Fatalf("Expected 3 statements from script, got %d: %+v", len(stmts), stmts)
	}

	scriptRes, err := tool.handleExecSQLScript(ctx, opts.ID, "main", script)
	if err != nil {
		t.Fatalf("handleExecSQLScript failed: %v", err)
	}
	mScript := scriptRes.(map[string]any)
	if !mScript["ok"].(bool) || mScript["success"].(int) != 3 {
		t.Fatalf("Script exec unexpected result: %+v", mScript)
	}

	// 12. 测试 handleDumpTableSQL
	dumpRes, err := tool.handleDumpTableSQL(ctx, opts.ID, "main", "logs", "both")
	if err != nil {
		t.Fatalf("handleDumpTableSQL failed: %v", err)
	}
	mDump := dumpRes.(map[string]any)
	dumpSQL := mDump["sql"].(string)
	if !strings.Contains(dumpSQL, "CREATE TABLE") || !strings.Contains(dumpSQL, "INSERT INTO `logs`") {
		t.Fatalf("Dump SQL missing expected content: %s", dumpSQL)
	}
}
