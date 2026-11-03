// Package databaseclient 自动化单元测试：验证各驱动注册、连接池并发与 SQL 语法解析
package databaseclient

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

	// 12. 测试 handleDumpTableSQL 与 handleDumpSQL 多表和不同类型导出
	// 12.1 单表两者皆有
	dumpRes, err := tool.handleDumpTableSQL(ctx, opts.ID, "main", "logs", "both")
	if err != nil {
		t.Fatalf("handleDumpTableSQL failed: %v", err)
	}
	mDump := dumpRes.(map[string]any)
	dumpSQL := mDump["sql"].(string)
	if !strings.Contains(dumpSQL, "CREATE TABLE") || !strings.Contains(dumpSQL, "INSERT INTO `logs`") {
		t.Fatalf("Dump SQL missing expected content: %s", dumpSQL)
	}

	// 12.2 仅结构导出 (structure / schema)
	schemaDumpRes, err := tool.handleDumpSQL(ctx, RequestPayload{
		ConnID:   opts.ID,
		Database: "main",
		Tables:   []string{"logs"},
		DumpType: "structure",
	})
	if err != nil {
		t.Fatalf("Dump structure failed: %v", err)
	}
	mSchema := schemaDumpRes.(map[string]any)
	schemaSQL := mSchema["sql"].(string)
	if !strings.Contains(schemaSQL, "CREATE TABLE") || strings.Contains(schemaSQL, "INSERT INTO `logs`") {
		t.Fatalf("Structure dump should contain CREATE TABLE and NO INSERT INTO: %s", schemaSQL)
	}

	// 12.3 仅数据导出 (data)
	dataDumpRes, err := tool.handleDumpSQL(ctx, RequestPayload{
		ConnID:   opts.ID,
		Database: "main",
		Tables:   []string{"logs"},
		DumpType: "data",
	})
	if err != nil {
		t.Fatalf("Dump data failed: %v", err)
	}
	mDataDump := dataDumpRes.(map[string]any)
	dataSQL := mDataDump["sql"].(string)
	if strings.Contains(dataSQL, "CREATE TABLE") || !strings.Contains(dataSQL, "INSERT INTO `logs`") {
		t.Fatalf("Data dump should contain INSERT INTO and NO CREATE TABLE: %s", dataSQL)
	}

	// 12.4 多表导出 (users + logs)
	multiDumpRes, err := tool.handleDumpSQL(ctx, RequestPayload{
		ConnID:   opts.ID,
		Database: "main",
		Tables:   []string{"users", "logs"},
		DumpType: "both",
	})
	if err != nil {
		t.Fatalf("Dump multi tables failed: %v", err)
	}
	mMulti := multiDumpRes.(map[string]any)
	multiSQL := mMulti["sql"].(string)
	if !strings.Contains(multiSQL, "Table structure for `users`") || !strings.Contains(multiSQL, "Table structure for `logs`") {
		t.Fatalf("Multi table dump missing table sections: %s", multiSQL)
	}
	if mMulti["tableCount"].(int) != 2 {
		t.Fatalf("Expected 2 tables exported, got %v", mMulti["tableCount"])
	}

	// 12.5 针对每张表单独选择导出类型 (users 仅结构, logs 仅数据)
	mixedDumpRes, err := tool.handleDumpSQL(ctx, RequestPayload{
		ConnID:   opts.ID,
		Database: "main",
		TableConfigs: []TableDumpConfig{
			{Table: "users", DumpType: "structure"},
			{Table: "logs", DumpType: "data"},
		},
	})
	if err != nil {
		t.Fatalf("Dump mixed table configs failed: %v", err)
	}
	mMixed := mixedDumpRes.(map[string]any)
	mixedSQL := mMixed["sql"].(string)

	// users 应该有建表 DDL，但没有 INSERT
	if !strings.Contains(mixedSQL, "Table structure for `users`") || strings.Contains(mixedSQL, "Records of `users`") {
		t.Fatalf("Mixed dump: users should have structure only: %s", mixedSQL)
	}
	// logs 应该有 INSERT 数据，但没有建表 DDL
	if strings.Contains(mixedSQL, "Table structure for `logs`") || !strings.Contains(mixedSQL, "Records of `logs`") {
		t.Fatalf("Mixed dump: logs should have data only: %s", mixedSQL)
	}

	// 13. 测试 EXPLAIN 语句与错误 SQL 的优雅返回机制
	// 13.1 正常 EXPLAIN
	explainRes, err := tool.handleExecSQL(ctx, opts.ID, "main", "EXPLAIN SELECT * FROM logs;")
	if err != nil {
		t.Fatalf("EXPLAIN failed with error: %v", err)
	}
	qExplain, ok := explainRes.(*QueryResult)
	if !ok || qExplain.Error != "" || !qExplain.IsQuery || len(qExplain.Rows) == 0 {
		t.Fatalf("EXPLAIN should succeed with rows, got: %+v", explainRes)
	}

	// 14. 测试闲置超时与失效连接静默自动重连机制 (Keep-Alive & Auto-Reconnect)
	// 模拟连接异常断开（手动关闭底层 *sql.DB，并将 lastUsed 设为很久以前）
	c, err := tool.getConn(opts.ID)
	if err != nil {
		t.Fatalf("Failed to get connection: %v", err)
	}
	_ = c.db.Close()                               // 故意关闭底层物理连接句柄模拟网络故障/wait_timeout
	c.lastUsed = time.Now().Add(-60 * time.Second) // 人工模拟闲置超过 30 秒

	// 重新执行 SQL 查询，验证 getConn 会静默 Ping 检测并自动重连成功
	reconRes, err := tool.handleExecSQL(ctx, opts.ID, "main", "SELECT COUNT(*) as cnt FROM users;")
	if err != nil {
		t.Fatalf("Silent auto-reconnect failed with error: %v", err)
	}
	qRecon, ok := reconRes.(*QueryResult)
	if !ok || qRecon.Error != "" {
		t.Fatalf("Query after silent reconnect should succeed, got error: %s", qRecon.Error)
	}
	if len(qRecon.Rows) == 0 {
		t.Fatalf("Query after silent reconnect should return rows")
	}
}

// TestDatabaseClient_BitNormalization 测试 BIT/BOOLEAN 字段类型规范化转换
func TestDatabaseClient_BitNormalization(t *testing.T) {
	cases := []struct {
		val      any
		colType  string
		expected any
	}{
		{true, "bit", int64(1)},
		{false, "bit", int64(0)},
		{"1", "bit(1)", int64(1)},
		{"0", "bit(1)", int64(0)},
		{"b'1'", "bit(1)", int64(1)},
		{"b'0'", "bit(1)", int64(0)},
		{"true", "bit", int64(1)},
		{"false", "bit", int64(0)},
		{"\x01", "bit(1)", int64(1)},
		{"\x00", "bit(1)", int64(0)},
		{"", "bit", nil},
		{nil, "bit", nil},
		{float64(1), "bit", int64(1)},
		{float64(0), "bit", int64(0)},
		{"hello", "varchar(255)", "hello"},
		{123, "int", 123},
	}

	for _, c := range cases {
		actual := normalizeColumnValue(c.val, c.colType)
		if actual != c.expected {
			t.Errorf("normalizeColumnValue(%v, %q) = %v (%T), expected %v (%T)", c.val, c.colType, actual, actual, c.expected, c.expected)
		}
	}
}
