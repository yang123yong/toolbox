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

	scriptRes, err := tool.handleExecSQLScript(ctx, opts.ID, "main", script, false)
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

// TestDatabaseClient_BatchCommit 测试单事务批量提交的原子性成功与异常整体回滚
func TestDatabaseClient_BatchCommit(t *testing.T) {
	ctx := context.Background()
	tool := New()
	defer tool.Close()

	dbPath := filepath.Join(t.TempDir(), "batch_commit.db")
	opts := ConnectOptions{
		ID:       "conn_batch_test",
		Type:     "sqlite",
		Name:     "Batch SQLite",
		FilePath: dbPath,
	}
	if _, err := tool.handleConnect(ctx, opts); err != nil {
		t.Fatalf("connect failed: %v", err)
	}
	_, err := tool.handleExecSQL(ctx, opts.ID, "main", `
		CREATE TABLE items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			qty INTEGER NOT NULL
		);
		INSERT INTO items (id, name, qty) VALUES (1, 'apple', 10), (2, 'banana', 20);
	`)
	if err != nil {
		t.Fatalf("create table failed: %v", err)
	}

	// 1. 正常单事务批量更新 + 新增
	resAny, err := tool.handleBatchCommit(ctx, RequestPayload{
		ConnID: opts.ID,
		Table:  "items",
		Updates: []BatchUpdateItem{
			{PKValues: map[string]any{"id": 1}, RowData: map[string]any{"qty": 99}},
		},
		Inserts: []map[string]any{
			{"name": "cherry", "qty": 30},
			{"name": "date", "qty": 40},
		},
	})
	if err != nil {
		t.Fatalf("batchCommit expected success, got error: %v", err)
	}
	resMap := resAny.(map[string]any)
	if resMap["updatedCount"].(int) != 1 || resMap["insertedCount"].(int) != 2 {
		t.Fatalf("unexpected batchCommit counts: %+v", resMap)
	}

	// 2. 事务原子回滚测试：第1条更新合法，但第2条插入违反 NOT NULL 约束，应整体回滚
	_, err = tool.handleBatchCommit(ctx, RequestPayload{
		ConnID: opts.ID,
		Table:  "items",
		Updates: []BatchUpdateItem{
			{PKValues: map[string]any{"id": 1}, RowData: map[string]any{"name": "mutated_apple"}},
		},
		Inserts: []map[string]any{
			{"name": nil, "qty": 50},
		},
	})
	if err == nil {
		t.Fatalf("expected batchCommit error on NOT NULL violation")
	}

	// 校验 id=1 的 name 未被前一条 UPDATE 污染（已被整体回滚）
	checkRes, err := tool.handleExecSQL(ctx, opts.ID, "main", "SELECT name, qty FROM items WHERE id = 1;")
	if err != nil {
		t.Fatalf("query verify failed: %v", err)
	}
	qr := checkRes.(*QueryResult)
	if len(qr.Rows) != 1 || qr.Rows[0]["name"] != "apple" || qr.Rows[0]["qty"].(int64) != 99 {
		t.Fatalf("rollback check failed, got row: %+v", qr.Rows)
	}
}

// TestDatabaseClient_StreamDumpToFile 测试大库/多表 SQL 流式直接落盘导出与 SQLite 快速列表
func TestDatabaseClient_StreamDumpToFile(t *testing.T) {
	ctx := context.Background()
	tool := New()
	defer tool.Close()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "stream_dump.db")
	opts := ConnectOptions{
		ID:       "conn_stream_test",
		Type:     "sqlite",
		Name:     "Stream SQLite",
		FilePath: dbPath,
	}
	if _, err := tool.handleConnect(ctx, opts); err != nil {
		t.Fatalf("connect failed: %v", err)
	}
	_, err := tool.handleExecSQL(ctx, opts.ID, "main", `
		CREATE TABLE records (id INTEGER PRIMARY KEY AUTOINCREMENT, title TEXT, body TEXT);
		INSERT INTO records (title, body) VALUES ('first', 'line1\nline2'), ('second', 'hello ''world''');
		ANALYZE;
	`)
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	// 验证 ANALYZE 后 sqlite_stat1 一次性批量读取表估算行数
	tblRes, err := tool.handleListTables(ctx, opts.ID, "main")
	if err != nil {
		t.Fatalf("list tables failed: %v", err)
	}
	tables := tblRes.(map[string]any)["tables"].([]TableMeta)
	if len(tables) == 0 {
		t.Fatalf("expected tables in SQLite")
	}

	outSQLPath := filepath.Join(tmpDir, "export_out.sql")
	dumpRes, err := tool.handleDumpSQL(ctx, RequestPayload{
		ConnID:     opts.ID,
		Database:   "main",
		Tables:     []string{"records"},
		DumpType:   "both",
		SaveToFile: true,
		FilePath:   outSQLPath,
	})
	if err != nil {
		t.Fatalf("stream dump failed: %v", err)
	}
	resMap := dumpRes.(map[string]any)
	if !resMap["ok"].(bool) || resMap["filePath"].(string) != outSQLPath {
		t.Fatalf("unexpected stream dump response: %+v", resMap)
	}
	if resMap["rowCount"].(int) != 2 {
		t.Fatalf("expected 2 exported rows, got %v", resMap["rowCount"])
	}

	raw, err := os.ReadFile(outSQLPath)
	if err != nil {
		t.Fatalf("read dumped sql file failed: %v", err)
	}
	content := string(raw)
	if !strings.Contains(content, "CREATE TABLE") || !strings.Contains(content, "INSERT INTO `records`") {
		t.Fatalf("dumped file missing expected SQL content: %s", content)
	}
}

func TestIsReadQuerySQLAndScriptSplit(t *testing.T) {
	readQueries := []string{
		"-- 头部注释\n/* 块注释 */\nWITH cte AS (SELECT 1 AS n) SELECT * FROM cte;",
		"  (SELECT 1) ",
		"PRAGMA table_info(`users`);",
		"VALUES (1, 2);",
	}
	for _, sql := range readQueries {
		if !isReadQuerySQL(sql) {
			t.Fatalf("期望识别为查询语句：%q", sql)
		}
	}
	for _, sql := range []string{"WITHDRAWAL FROM x;", "UPDATE users SET a=1;", "-- only comment"} {
		if isReadQuerySQL(sql) {
			t.Fatalf("不应误判为查询语句：%q", sql)
		}
	}

	// SQLite 脚本反斜杠结尾路径不会吞并闭合单引号
	sqliteScript := `INSERT INTO logs (msg) VALUES ('C:\temp\'); INSERT INTO logs (msg) VALUES ('it''s;ok');`
	stmts := splitSQLStatementsDialect(sqliteScript, false)
	if len(stmts) != 2 {
		t.Fatalf("期望拆分为 2 句 SQL，实际 %d：%v", len(stmts), stmts)
	}

	// 端口范围校验
	if _, err := openDB(ConnectOptions{Type: "mysql", Host: "127.0.0.1", Port: 70000}); err == nil {
		t.Fatal("超范围 MySQL 端口应报错")
	}
}

// TestDatabaseClient_SQLiteDumpEscapingAndDelete 验证 sqlite3 类型归一化、含反引号标识符删除与 SQLite 转储字符串转义可正确回放
func TestDatabaseClient_SQLiteDumpEscapingAndDelete(t *testing.T) {
	ctx := context.Background()
	tool := New()
	defer tool.Close()

	dir := t.TempDir()
	dbPath := filepath.Join(dir, "dump_src.db")
	if _, err := tool.handleConnect(ctx, ConnectOptions{ID: "src", Type: "sqlite3", FilePath: dbPath}); err != nil {
		t.Fatalf("connect failed: %v", err)
	}
	tool.mu.RLock()
	src := tool.connections["src"]
	tool.mu.RUnlock()
	if src == nil || src.dbType != "sqlite" {
		t.Fatalf("sqlite3 类型应归一化为 sqlite: %+v", src)
	}

	weirdTable := "we`ird"
	if _, err := tool.handleExecSQL(ctx, "src", "", "CREATE TABLE \"we`ird\" (id INTEGER PRIMARY KEY, \"val`ue\" TEXT);"); err != nil {
		t.Fatalf("create table failed: %v", err)
	}
	if _, err := tool.handleExecSQL(ctx, "src", "", `INSERT INTO "we`+"`"+`ird" (id, "val`+"`"+`ue") VALUES (1, 'O''Brien \ path'), (2, 'line1' || char(10) || 'line2');`); err != nil {
		t.Fatalf("insert failed: %v", err)
	}

	// 删除单行：表名与列名含反引号需正确转义，且 SQLite 不应拼接 LIMIT 1
	delRes, err := tool.handleDeleteRows(ctx, RequestPayload{ConnID: "src", Table: weirdTable, PKList: []map[string]any{{"id": 2}}})
	if err != nil {
		t.Fatalf("delete rows failed: %v", err)
	}
	if m := delRes.(map[string]any); m["deletedCount"] != int64(1) {
		t.Fatalf("unexpected delete result: %+v", m)
	}

	outPath := filepath.Join(dir, "dump.sql")
	if _, err := tool.handleDumpSQL(ctx, RequestPayload{
		ConnID: "src", Database: "main", Tables: []string{weirdTable}, DumpType: "both", SaveToFile: true, FilePath: outPath,
	}); err != nil {
		t.Fatalf("dump failed: %v", err)
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read dump failed: %v", err)
	}
	if !strings.Contains(string(raw), "'O''Brien \\ path'") {
		t.Fatalf("SQLite 转储应按双单引号转义且保留反斜杠: %s", string(raw))
	}

	// 将转储脚本回放到新库，验证语法与数据完全一致
	dstPath := filepath.Join(dir, "dump_dst.db")
	if _, err := tool.handleConnect(ctx, ConnectOptions{ID: "dst", Type: "sqlite", FilePath: dstPath}); err != nil {
		t.Fatalf("connect dst failed: %v", err)
	}
	scriptRes, err := tool.handleExecSQLScript(ctx, "dst", "main", string(raw), false)
	if err != nil {
		t.Fatalf("exec dump script failed: %v", err)
	}
	if m := scriptRes.(map[string]any); !m["ok"].(bool) || m["failed"].(int) != 0 {
		t.Fatalf("转储脚本回放失败: %+v", m)
	}
	queryRes, err := tool.handleExecSQL(ctx, "dst", "main", `SELECT id, "val`+"`"+`ue" AS v FROM "we`+"`"+`ird" ORDER BY id;`)
	if err != nil {
		t.Fatalf("query dst failed: %v", err)
	}
	q := queryRes.(*QueryResult)
	if len(q.Rows) != 1 || q.Rows[0]["v"] != `O'Brien \ path` {
		t.Fatalf("回放数据不一致: %+v", q.Rows)
	}
}

func TestDatabaseClient_ExecSQLScriptStopOnError(t *testing.T) {
	ctx := context.Background()
	tool := New()
	defer tool.Close()
	dbPath := filepath.Join(t.TempDir(), "script_stop.db")
	if _, err := tool.handleConnect(ctx, ConnectOptions{ID: "script_stop", Type: "sqlite", FilePath: dbPath}); err != nil {
		t.Fatalf("connect failed: %v", err)
	}

	script := `
		CREATE TABLE items (id INTEGER PRIMARY KEY);
		INSERT INTO items (id) VALUES (1);
		INSERT INTO missing_table (id) VALUES (1);
		INSERT INTO items (id) VALUES (2);
	`

	stopRes, err := tool.handleExecSQLScript(ctx, "script_stop", "main", script, true)
	if err != nil {
		t.Fatalf("exec script stop failed: %v", err)
	}
	mStop := stopRes.(map[string]any)
	if !mStop["ok"].(bool) || mStop["allSuccess"].(bool) {
		t.Fatalf("script report should be ok=true allSuccess=false: %+v", mStop)
	}
	if mStop["success"].(int) != 2 || mStop["failed"].(int) != 1 || mStop["skipped"].(int) != 1 || !mStop["stopped"].(bool) {
		t.Fatalf("unexpected stop-on-error report: %+v", mStop)
	}

	// 继续执行模式：出错后仍执行后续语句
	continueRes, err := tool.handleExecSQLScript(ctx, "script_stop", "main", "INSERT INTO missing_table (id) VALUES (2); INSERT INTO items (id) VALUES (3);", false)
	if err != nil {
		t.Fatalf("exec script continue failed: %v", err)
	}
	mContinue := continueRes.(map[string]any)
	if mContinue["success"].(int) != 1 || mContinue["failed"].(int) != 1 || mContinue["skipped"].(int) != 0 || mContinue["stopped"].(bool) {
		t.Fatalf("unexpected continue report: %+v", mContinue)
	}

	qRes, err := tool.handleExecSQL(ctx, "script_stop", "main", "SELECT COUNT(*) AS cnt FROM items;")
	if err != nil {
		t.Fatalf("count items failed: %v", err)
	}
	q := qRes.(*QueryResult)
	if len(q.Rows) != 1 || q.Rows[0]["cnt"] != int64(2) {
		t.Fatalf("expected 2 rows (ids 1 and 3), got %+v", q.Rows)
	}
}
