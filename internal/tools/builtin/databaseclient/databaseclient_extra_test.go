package databaseclient

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newSQLiteTestTool(t *testing.T) (*Tool, string) {
	t.Helper()
	dir := t.TempDir()
	tool := New()
	t.Cleanup(func() { _ = tool.Close() })
	dbPath := filepath.Join(dir, "nested", "extra.db")
	res, err := tool.handleConnect(context.Background(), ConnectOptions{
		ID:       "conn_extra",
		Type:     "sqlite",
		Name:     "Extra SQLite",
		FilePath: dbPath,
	})
	if err != nil {
		t.Fatalf("handleConnect failed: %v", err)
	}
	m := res.(map[string]any)
	if ok, _ := m["ok"].(bool); !ok {
		t.Fatalf("connect not ok: %+v", m)
	}
	return tool, dbPath
}

func runDatabaseTool(t *testing.T, tool *Tool, req RequestPayload) (any, error) {
	t.Helper()
	b, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	return tool.Run(context.Background(), string(b))
}

func TestDatabaseClient_InfoAndDispatchErrors(t *testing.T) {
	tool := New()
	defer tool.Close()

	info := tool.Info()
	if info.ID != ToolID || info.DocPath == "" || info.Name == "" {
		t.Fatalf("unexpected info: %+v", info)
	}

	if _, err := tool.Run(context.Background(), "{bad json"); err == nil {
		t.Fatal("expected JSON parse error")
	}
	if _, err := tool.Run(context.Background(), `{"action":"nope"}`); err == nil || !strings.Contains(err.Error(), "未知操作") {
		t.Fatalf("expected unknown action error, got %v", err)
	}
	if _, err := tool.Run(context.Background(), ""); err == nil {
		t.Fatal("expected error for empty action")
	}
}

func TestDatabaseClient_OpenDBAndConnHelpers(t *testing.T) {
	if !isSQLiteType("sqlite") || !isSQLiteType(" SQLITE3 ") || isSQLiteType("mysql") {
		t.Fatal("isSQLiteType mismatch")
	}

	if _, err := openDB(ConnectOptions{Type: "sqlite"}); err == nil || !strings.Contains(err.Error(), "文件路径不能为空") {
		t.Fatalf("expected sqlite empty path error, got %v", err)
	}
	if _, err := openDB(ConnectOptions{Type: "mysql", Port: 70000}); err == nil || !strings.Contains(err.Error(), "1-65535") {
		t.Fatalf("expected mysql port error, got %v", err)
	}
	if _, err := openDB(ConnectOptions{Type: "oracle"}); err == nil || !strings.Contains(err.Error(), "暂不支持") {
		t.Fatalf("expected unsupported type error, got %v", err)
	}
	// 默认 mysql 配置（延迟连接，不实际拨号）
	db, err := openDB(ConnectOptions{Type: "mariadb", Host: "[::1]", Timeout: 1000})
	if err != nil {
		t.Fatalf("openDB mysql failed: %v", err)
	}
	_ = db.Close()

	dir := t.TempDir()
	existing := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(existing, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !fileExists(existing) {
		t.Fatal("fileExists should be true for file")
	}
	if fileExists(dir) || fileExists(filepath.Join(dir, "missing.txt")) {
		t.Fatal("fileExists should be false for dir or missing path")
	}

	if key := makeMetaCacheKey("db", "tbl"); key != "db\x00tbl" {
		t.Fatalf("unexpected cache key %q", key)
	}

	conn := &activeConnection{}
	if _, ok := conn.getCachedMeta("db", "tbl"); ok {
		t.Fatal("empty cache should miss")
	}
	conn.setGridMetaCache("db", "tbl", []string{"id"}, map[string]string{"name": "名称"})
	conn.setColTypesCache("db", "tbl", map[string]string{"flag": "bit(1)"})
	entry, ok := conn.getCachedMeta("db", "tbl")
	if !ok || !entry.hasGridMeta || !entry.hasColTypes {
		t.Fatalf("expected cache hit with both metas, got %+v ok=%v", entry, ok)
	}
	if len(entry.primaryKeys) != 1 || entry.columnComments["name"] != "名称" || entry.colTypes["flag"] != "bit(1)" {
		t.Fatalf("unexpected cache content: %+v", entry)
	}
	// 超过 TTL 后应视为未命中
	conn.metaMu.Lock()
	conn.metaCache[makeMetaCacheKey("db", "tbl")].fetchedAt = time.Now().Add(-2 * time.Minute)
	conn.metaMu.Unlock()
	if _, ok := conn.getCachedMeta("db", "tbl"); ok {
		t.Fatal("expired cache entry should miss")
	}
	conn.setGridMetaCache("db", "tbl", nil, nil)
	conn.invalidateTableMeta("db", "tbl")
	if _, ok := conn.getCachedMeta("db", "tbl"); ok {
		t.Fatal("invalidated entry should miss")
	}
	conn.setGridMetaCache("db", "tbl2", nil, nil)
	conn.invalidateAllMeta()
	if _, ok := conn.getCachedMeta("db", "tbl2"); ok {
		t.Fatal("invalidateAllMeta should clear cache")
	}
}

func TestDatabaseClient_ConnectDisconnectAndReconnect(t *testing.T) {
	ctx := context.Background()
	tool := New()
	defer tool.Close()

	// 测试连接：SQLite 空路径返回 ok=false 而非错误
	res, err := tool.handleTestConnect(ctx, ConnectOptions{Type: "sqlite"})
	if err != nil {
		t.Fatalf("handleTestConnect returned error: %v", err)
	}
	if m := res.(map[string]any); m["ok"].(bool) || m["connected"].(bool) {
		t.Fatalf("expected failed test connect, got %+v", m)
	}

	dbPath := filepath.Join(t.TempDir(), "conn.db")
	okRes, err := tool.handleTestConnect(ctx, ConnectOptions{Type: "sqlite", FilePath: dbPath})
	if err != nil {
		t.Fatalf("handleTestConnect valid sqlite error: %v", err)
	}
	if m := okRes.(map[string]any); !m["ok"].(bool) {
		t.Fatalf("expected ok test connect, got %+v", m)
	}

	// 未指定 ID 时自动生成
	connRes, err := tool.handleConnect(ctx, ConnectOptions{Type: "sqlite", FilePath: dbPath})
	if err != nil {
		t.Fatalf("handleConnect auto id failed: %v", err)
	}
	mConn := connRes.(map[string]any)
	connID, _ := mConn["connId"].(string)
	if !mConn["ok"].(bool) || connID == "" {
		t.Fatalf("expected generated connId, got %+v", mConn)
	}

	// 相同 ID 重连会关闭旧连接并替换
	if _, err := tool.handleConnect(ctx, ConnectOptions{ID: connID, Type: "sqlite", FilePath: dbPath}); err != nil {
		t.Fatalf("reconnect failed: %v", err)
	}

	// 不支持的类型返回 ok=false
	badRes, err := tool.handleConnect(ctx, ConnectOptions{ID: "bad", Type: "oracle"})
	if err != nil {
		t.Fatalf("handleConnect unsupported returned error: %v", err)
	}
	if m := badRes.(map[string]any); m["ok"].(bool) {
		t.Fatalf("expected failed connect, got %+v", m)
	}

	if _, err := tool.getConn("missing"); err == nil {
		t.Fatal("expected error for missing connection")
	}

	// 超过 30 秒未使用触发静默 Ping 与重连
	tool.mu.RLock()
	c := tool.connections[connID]
	tool.mu.RUnlock()
	if c == nil {
		t.Fatal("connection not stored")
	}
	tool.mu.Lock()
	c.lastUsed = time.Now().Add(-time.Minute)
	tool.mu.Unlock()
	if _, err := tool.getConn(connID); err != nil {
		t.Fatalf("getConn stale reconnect failed: %v", err)
	}

	discRes, err := tool.handleDisconnect(connID)
	if err != nil {
		t.Fatalf("handleDisconnect failed: %v", err)
	}
	if m := discRes.(map[string]any); !m["ok"].(bool) {
		t.Fatalf("disconnect not ok: %+v", m)
	}
	// 重复断开保持幂等
	if _, err := tool.handleDisconnect(connID); err != nil {
		t.Fatalf("second disconnect failed: %v", err)
	}
	if _, err := tool.getConn(connID); err == nil {
		t.Fatal("connection should be removed after disconnect")
	}

	// Run 分发 test-connect / connect / disconnect
	payload, _ := json.Marshal(RequestPayload{Action: ActionTestConnect, Options: ConnectOptions{Type: "sqlite", FilePath: dbPath}})
	runRes, err := tool.Run(ctx, string(payload))
	if err != nil {
		t.Fatalf("Run test-connect failed: %v", err)
	}
	if m := runRes.(map[string]any); !m["ok"].(bool) {
		t.Fatalf("Run test-connect not ok: %+v", m)
	}
	payload, _ = json.Marshal(RequestPayload{Action: ActionConnect, Options: ConnectOptions{ID: "run_conn", Type: "sqlite", FilePath: dbPath}})
	if _, err := tool.Run(ctx, string(payload)); err != nil {
		t.Fatalf("Run connect failed: %v", err)
	}
	payload, _ = json.Marshal(RequestPayload{Action: ActionDisconnect, ConnID: "run_conn"})
	if _, err := tool.Run(ctx, string(payload)); err != nil {
		t.Fatalf("Run disconnect failed: %v", err)
	}
}

func TestDatabaseClient_TableOpsSQLite(t *testing.T) {
	ctx := context.Background()
	tool, _ := newSQLiteTestTool(t)
	connID := "conn_extra"

	if !isSafeIdentifierToken("utf8mb4_0900_ai_ci") || isSafeIdentifierToken("") || isSafeIdentifierToken("bad-name") || isSafeIdentifierToken("a b") {
		t.Fatal("isSafeIdentifierToken mismatch")
	}

	if _, err := tool.handleExecSQL(ctx, connID, "", "CREATE TABLE users (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT);"); err != nil {
		t.Fatalf("create table failed: %v", err)
	}
	if _, err := tool.handleExecSQL(ctx, connID, "", "INSERT INTO users (name) VALUES ('alice'), ('bob');"); err != nil {
		t.Fatalf("insert failed: %v", err)
	}

	// 重命名
	renameRes, err := runDatabaseTool(t, tool, RequestPayload{Action: ActionRenameTable, ConnID: connID, Table: "users", NewTable: "members"})
	if err != nil {
		t.Fatalf("rename table failed: %v", err)
	}
	if m := renameRes.(map[string]any); !m["ok"].(bool) {
		t.Fatalf("rename not ok: %+v", m)
	}
	if _, err := tool.handleRenameTable(ctx, connID, "", "members", ""); err == nil {
		t.Fatal("expected error for empty new table name")
	}
	if _, err := tool.handleRenameTable(ctx, connID, "", "missing", "other"); err == nil {
		t.Fatal("expected rename failure for missing table")
	}

	// 复制表（结构 + 数据）
	copyRes, err := runDatabaseTool(t, tool, RequestPayload{Action: ActionCopyTable, ConnID: connID, Table: "members", TargetTable: "members_copy", WithData: true})
	if err != nil {
		t.Fatalf("copy table failed: %v", err)
	}
	if m := copyRes.(map[string]any); !m["ok"].(bool) {
		t.Fatalf("copy not ok: %+v", m)
	}
	dataRes, err := tool.handleGetTableData(ctx, RequestPayload{ConnID: connID, Table: "members_copy"})
	if err != nil {
		t.Fatalf("query copied table failed: %v", err)
	}
	if q := dataRes.(map[string]any)["result"].(*QueryResult); len(q.Rows) != 2 {
		t.Fatalf("expected 2 copied rows, got %d", len(q.Rows))
	}
	// 仅复制结构
	if _, err := tool.handleCopyTable(ctx, connID, "", "members", "members_struct", false); err != nil {
		t.Fatalf("copy structure failed: %v", err)
	}
	structData, err := tool.handleGetTableData(ctx, RequestPayload{ConnID: connID, Table: "members_struct"})
	if err != nil {
		t.Fatalf("query struct copy failed: %v", err)
	}
	if q := structData.(map[string]any)["result"].(*QueryResult); len(q.Rows) != 0 {
		t.Fatalf("expected empty structure copy, got %d rows", len(q.Rows))
	}
	if _, err := tool.handleCopyTable(ctx, connID, "", "members", "", true); err == nil {
		t.Fatal("expected error for empty target table")
	}
	if _, err := tool.handleCopyTable(ctx, connID, "", "not_exists", "target", true); err == nil {
		t.Fatal("expected error for missing source table")
	}

	// 清空
	truncRes, err := runDatabaseTool(t, tool, RequestPayload{Action: ActionTruncateTable, ConnID: connID, Table: "members_copy"})
	if err != nil {
		t.Fatalf("truncate failed: %v", err)
	}
	if m := truncRes.(map[string]any); !m["ok"].(bool) {
		t.Fatalf("truncate not ok: %+v", m)
	}
	afterTrunc, _ := tool.handleGetTableData(ctx, RequestPayload{ConnID: connID, Table: "members_copy"})
	if q := afterTrunc.(map[string]any)["result"].(*QueryResult); len(q.Rows) != 0 {
		t.Fatalf("expected 0 rows after truncate, got %d", len(q.Rows))
	}
	if _, err := tool.handleTruncateTable(ctx, connID, "", ""); err == nil {
		t.Fatal("expected error for empty table name")
	}

	// 删除
	dropRes, err := runDatabaseTool(t, tool, RequestPayload{Action: ActionDropTable, ConnID: connID, Table: "members_copy"})
	if err != nil {
		t.Fatalf("drop table failed: %v", err)
	}
	if m := dropRes.(map[string]any); !m["ok"].(bool) {
		t.Fatalf("drop not ok: %+v", m)
	}
	if _, err := tool.handleDropTable(ctx, connID, "", "  "); err == nil {
		t.Fatal("expected error for empty drop table name")
	}

	// SQLite 不支持库级操作
	if _, err := runDatabaseTool(t, tool, RequestPayload{Action: ActionCreateDatabase, ConnID: connID, Database: "newdb"}); err == nil {
		t.Fatal("expected create database error on sqlite")
	}
	if _, err := runDatabaseTool(t, tool, RequestPayload{Action: ActionDropDatabase, ConnID: connID, Database: "newdb"}); err == nil {
		t.Fatal("expected drop database error on sqlite")
	}
	if _, err := tool.handleCreateDatabase(ctx, "missing", "db", "", ""); err == nil {
		t.Fatal("expected missing connection error")
	}
	if _, err := tool.handleDropDatabase(ctx, "missing", "db"); err == nil {
		t.Fatal("expected missing connection error")
	}
}

func TestDatabaseClient_DataMutateHelpers(t *testing.T) {
	cases := []struct {
		name    string
		val     any
		colType string
		want    any
	}{
		{"nil", nil, "bit(1)", nil},
		{"bit true", "true", "bit(1)", int64(1)},
		{"bit false", "false", "bit(1)", int64(0)},
		{"bit b1", "b'1'", "bit(1)", int64(1)},
		{"bit b101", "b'101'", "bit(3)", int64(5)},
		{"bit empty", "  ", "bit(1)", nil},
		{"bit numeric", "2", "bit(2)", int64(2)},
		{"bit invalid", "abc", "bit(1)", "abc"},
		{"bool", true, "bit(1)", int64(1)},
		{"bool false", false, "bit(1)", int64(0)},
		{"float", float64(1), "bit(1)", int64(1)},
		{"int", 1, "bit(1)", int64(1)},
		{"int64", int64(3), "bit(1)", int64(3)},
		{"uint64", uint64(4), "bit(1)", int64(4)},
		{"non bit", "true", "varchar(10)", "true"},
	}
	for _, tc := range cases {
		if got := normalizeColumnValue(tc.val, tc.colType); got != tc.want {
			t.Errorf("%s: normalizeColumnValue(%v, %q) = %v, want %v", tc.name, tc.val, tc.colType, got, tc.want)
		}
	}

	if got := resolveTableIdent("sqlite", "main", "t"); got != "`t`" {
		t.Fatalf("resolveTableIdent sqlite = %q", got)
	}
	if got := resolveTableIdent("mysql", "db", "t"); got != "`db`.`t`" {
		t.Fatalf("resolveTableIdent mysql = %q", got)
	}
	if got := resolveTableIdent("mysql", "", "t"); got != "`t`" {
		t.Fatalf("resolveTableIdent empty db = %q", got)
	}
	if got := resolveTableIdent("mysql", "d`b", "t`b"); got != "`d``b`.`t``b`" {
		t.Fatalf("resolveTableIdent escaping = %q", got)
	}

	keys := sortedMapKeys(map[string]any{"b": 1, "a": 2, "c": 3})
	if strings.Join(keys, ",") != "a,b,c" {
		t.Fatalf("sortedMapKeys = %v", keys)
	}

	colTypes := map[string]string{"flag": "bit(1)"}
	sqlText, args := buildUpdateStatement("`t`", map[string]any{"name": "x", "flag": "true"}, map[string]any{"id": 1}, colTypes)
	if sqlText != "UPDATE `t` SET `flag` = ?, `name` = ? WHERE `id` = ?;" {
		t.Fatalf("buildUpdateStatement sql = %q", sqlText)
	}
	if len(args) != 3 || args[0] != int64(1) || args[1] != "x" {
		t.Fatalf("buildUpdateStatement args = %#v", args)
	}
	insSQL, insArgs := buildInsertStatement("`t`", map[string]any{"name": "a", "flag": "false"}, colTypes)
	if insSQL != "INSERT INTO `t` (`flag`, `name`) VALUES (?, ?);" {
		t.Fatalf("buildInsertStatement sql = %q", insSQL)
	}
	if len(insArgs) != 2 || insArgs[0] != int64(0) || insArgs[1] != "a" {
		t.Fatalf("buildInsertStatement args = %#v", insArgs)
	}
}

func TestDatabaseClient_RowHandlersAndErrors(t *testing.T) {
	ctx := context.Background()
	tool, _ := newSQLiteTestTool(t)
	connID := "conn_extra"

	if _, err := tool.handleExecSQL(ctx, connID, "", "CREATE TABLE items (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT, qty INTEGER);"); err != nil {
		t.Fatalf("create table failed: %v", err)
	}

	insRes, err := runDatabaseTool(t, tool, RequestPayload{
		Action:  ActionInsertRow,
		ConnID:  connID,
		Table:   "items",
		RowData: map[string]any{"name": "apple", "qty": 2},
	})
	if err != nil {
		t.Fatalf("insert-row failed: %v", err)
	}
	if m := insRes.(map[string]any); !m["ok"].(bool) || m["lastInsertId"].(int64) != 1 {
		t.Fatalf("unexpected insert result: %+v", m)
	}

	updRes, err := runDatabaseTool(t, tool, RequestPayload{
		Action:   ActionUpdateRow,
		ConnID:   connID,
		Table:    "items",
		RowData:  map[string]any{"qty": 5},
		PKValues: map[string]any{"id": 1},
	})
	if err != nil {
		t.Fatalf("update-row failed: %v", err)
	}
	if m := updRes.(map[string]any); !m["ok"].(bool) || m["affectedRows"].(int64) != 1 {
		t.Fatalf("unexpected update result: %+v", m)
	}

	batchRes, err := runDatabaseTool(t, tool, RequestPayload{
		Action: ActionBatchCommit,
		ConnID: connID,
		Table:  "items",
		Updates: []BatchUpdateItem{
			{PKValues: map[string]any{"id": 1}, RowData: map[string]any{"qty": 7}},
		},
		Inserts: []map[string]any{
			{"name": "banana", "qty": 3},
			{},
		},
	})
	if err != nil {
		t.Fatalf("batch-commit failed: %v", err)
	}
	if m := batchRes.(map[string]any); !m["ok"].(bool) || m["updatedCount"].(int) != 1 || m["insertedCount"].(int) != 1 {
		t.Fatalf("unexpected batch result: %+v", m)
	}

	// 批量删除：PKList + 空条件跳过
	delRes, err := runDatabaseTool(t, tool, RequestPayload{
		Action: ActionDeleteRows,
		ConnID: connID,
		Table:  "items",
		PKList: []map[string]any{{"id": 2}, {}},
	})
	if err != nil {
		t.Fatalf("delete-rows failed: %v", err)
	}
	if m := delRes.(map[string]any); m["deletedCount"].(int64) != 1 {
		t.Fatalf("unexpected delete result: %+v", m)
	}

	// 参数校验错误
	if _, err := tool.handleUpdateRow(ctx, RequestPayload{ConnID: connID, Table: "items"}); err == nil {
		t.Fatal("expected update-row missing data error")
	}
	if _, err := tool.handleInsertRow(ctx, RequestPayload{ConnID: connID, Table: "items"}); err == nil {
		t.Fatal("expected insert-row empty error")
	}
	if _, err := tool.handleBatchCommit(ctx, RequestPayload{ConnID: connID, Table: "items"}); err == nil {
		t.Fatal("expected batch-commit empty error")
	}
	if _, err := tool.handleBatchCommit(ctx, RequestPayload{
		ConnID:  connID,
		Table:   "items",
		Updates: []BatchUpdateItem{{RowData: map[string]any{"qty": 1}}},
	}); err == nil {
		t.Fatal("expected batch-commit missing pk error")
	}
	if _, err := tool.handleDeleteRows(ctx, RequestPayload{ConnID: connID, Table: "items"}); err == nil {
		t.Fatal("expected delete-rows missing pk error")
	}

	// 批量事务失败整体回滚
	_, err = tool.handleBatchCommit(ctx, RequestPayload{
		ConnID: connID,
		Table:  "items",
		Updates: []BatchUpdateItem{
			{PKValues: map[string]any{"id": 1}, RowData: map[string]any{"qty": 99}},
		},
		Inserts: []map[string]any{{"no_such_column": "x"}},
	})
	if err == nil || !strings.Contains(err.Error(), "回滚") {
		t.Fatalf("expected rollback error, got %v", err)
	}
	dataRes, err := tool.handleGetTableData(ctx, RequestPayload{ConnID: connID, Table: "items"})
	if err != nil {
		t.Fatalf("get table data failed: %v", err)
	}
	q := dataRes.(map[string]any)["result"].(*QueryResult)
	if len(q.Rows) != 1 || q.Rows[0]["qty"] != int64(7) {
		t.Fatalf("rollback did not restore qty: %+v", q.Rows)
	}

	// SQL 控制台错误路径
	if _, err := tool.handleExecSQL(ctx, connID, "", "   "); err == nil {
		t.Fatal("expected empty SQL error")
	}
	badQuery, err := tool.handleExecSQL(ctx, connID, "", "SELECT * FROM no_such_table;")
	if err != nil {
		t.Fatalf("query error should be embedded in result, got err %v", err)
	}
	if qr, ok := badQuery.(*QueryResult); !ok || qr.Error == "" || !qr.IsQuery {
		t.Fatalf("expected query error result, got %#v", badQuery)
	}
	badExec, err := tool.handleExecSQL(ctx, connID, "", "UPDATE no_such_table SET x = 1;")
	if err != nil {
		t.Fatalf("exec error should be embedded in result, got err %v", err)
	}
	if qr, ok := badExec.(*QueryResult); !ok || qr.Error == "" || qr.IsQuery {
		t.Fatalf("expected exec error result, got %#v", badExec)
	}
	okQuery, err := tool.handleExecSQL(ctx, connID, "", "/* c */ SELECT id, name FROM items;")
	if err != nil {
		t.Fatalf("select failed: %v", err)
	}
	if qr, ok := okQuery.(*QueryResult); !ok || !qr.IsQuery || qr.TotalRows != 1 || len(qr.Columns) != 2 {
		t.Fatalf("unexpected select result: %#v", okQuery)
	}
}

func TestDatabaseClient_MetadataAndGridQueries(t *testing.T) {
	ctx := context.Background()
	tool, _ := newSQLiteTestTool(t)
	connID := "conn_extra"

	if _, err := tool.handleExecSQL(ctx, connID, "", `CREATE TABLE products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL DEFAULT 'x',
		price INTEGER
	);`); err != nil {
		t.Fatalf("create table failed: %v", err)
	}
	if _, err := tool.handleExecSQL(ctx, connID, "", "CREATE INDEX idx_products_name ON products(name);"); err != nil {
		t.Fatalf("create index failed: %v", err)
	}
	if _, err := tool.handleExecSQL(ctx, connID, "", "CREATE VIEW v_products AS SELECT id, name FROM products;"); err != nil {
		t.Fatalf("create view failed: %v", err)
	}
	for _, stmt := range []string{
		"INSERT INTO products (name, price) VALUES ('b', 20);",
		"INSERT INTO products (name, price) VALUES ('a', 10);",
		"INSERT INTO products (name, price) VALUES ('c', 30);",
	} {
		if _, err := tool.handleExecSQL(ctx, connID, "", stmt); err != nil {
			t.Fatalf("insert failed: %v", err)
		}
	}

	// 库列表
	dbRes, err := runDatabaseTool(t, tool, RequestPayload{Action: ActionListDatabases, ConnID: connID})
	if err != nil {
		t.Fatalf("list-databases failed: %v", err)
	}
	dbs := dbRes.(map[string]any)["databases"].([]string)
	if len(dbs) != 1 || dbs[0] != "main" {
		t.Fatalf("unexpected databases: %v", dbs)
	}

	// 表与视图列表
	tblRes, err := runDatabaseTool(t, tool, RequestPayload{Action: ActionListTables, ConnID: connID, Database: "main"})
	if err != nil {
		t.Fatalf("list-tables failed: %v", err)
	}
	tables := tblRes.(map[string]any)["tables"].([]TableMeta)
	names := map[string]string{}
	for _, tm := range tables {
		names[tm.Name] = tm.Type
	}
	if names["products"] != "table" || names["v_products"] != "view" {
		t.Fatalf("unexpected tables: %+v", tables)
	}

	// 表结构（列、主键、索引、DDL）
	schemaRes, err := runDatabaseTool(t, tool, RequestPayload{Action: ActionGetTableSchema, ConnID: connID, Database: "main", Table: "products"})
	if err != nil {
		t.Fatalf("get-table-schema failed: %v", err)
	}
	schema := schemaRes.(TableSchema)
	if schema.Table != "products" || len(schema.Columns) != 3 || len(schema.PrimaryKeys) != 1 || schema.PrimaryKeys[0] != "id" {
		t.Fatalf("unexpected schema: %+v", schema)
	}
	if schema.DDL == "" || !strings.Contains(schema.DDL, "CREATE TABLE") {
		t.Fatalf("expected DDL, got %q", schema.DDL)
	}
	if len(schema.Indexes) == 0 {
		t.Fatal("expected at least one index")
	}
	if schema.Columns[1].Name != "name" || schema.Columns[1].IsNullable || schema.Columns[1].DefaultVal != "'x'" {
		t.Fatalf("unexpected column meta: %+v", schema.Columns[1])
	}

	// 分页 + 排序 + 过滤（含 WHERE 前缀与普通条件）
	dataRes, err := runDatabaseTool(t, tool, RequestPayload{
		Action:   ActionGetTableData,
		ConnID:   connID,
		Database: "main",
		Table:    "products",
		Page:     1,
		PageSize: 2,
		SortCol:  "price",
		SortDir:  "desc",
	})
	if err != nil {
		t.Fatalf("get-table-data failed: %v", err)
	}
	mData := dataRes.(map[string]any)
	q := mData["result"].(*QueryResult)
	if len(q.Rows) != 2 || q.TotalRows != 3 || q.Rows[0]["name"] != "c" {
		t.Fatalf("unexpected grid result: rows=%v total=%d", q.Rows, q.TotalRows)
	}
	if pks := mData["primaryKeys"].([]string); len(pks) != 1 || pks[0] != "id" {
		t.Fatalf("unexpected primaryKeys: %v", pks)
	}

	// 过滤条件：自动补 WHERE
	filtered, err := tool.handleGetTableData(ctx, RequestPayload{
		ConnID:   connID,
		Database: "main",
		Table:    "products",
		Filter:   "price >= 20",
		PageSize: 9999,
	})
	if err != nil {
		t.Fatalf("filtered query failed: %v", err)
	}
	fm := filtered.(map[string]any)
	if fm["pageSize"].(int) != 500 {
		t.Fatalf("expected pageSize capped to 500, got %v", fm["pageSize"])
	}
	fq := fm["result"].(*QueryResult)
	if fq.TotalRows != 2 {
		t.Fatalf("expected 2 filtered rows, got %d", fq.TotalRows)
	}

	// 带 WHERE 前缀的过滤
	withWhere, err := tool.handleGetTableData(ctx, RequestPayload{
		ConnID:   connID,
		Database: "main",
		Table:    "products",
		Filter:   "WHERE name = 'a'",
	})
	if err != nil {
		t.Fatalf("WHERE-prefixed query failed: %v", err)
	}
	if q2 := withWhere.(map[string]any)["result"].(*QueryResult); len(q2.Rows) != 1 || q2.Rows[0]["name"] != "a" {
		t.Fatalf("unexpected WHERE query result: %+v", q2.Rows)
	}

	// 查询不存在表返回错误
	if _, err := tool.handleGetTableData(ctx, RequestPayload{ConnID: connID, Table: "missing"}); err == nil {
		t.Fatal("expected error for missing table query")
	}
}

func TestDatabaseClient_MetaCachePrune(t *testing.T) {
	conn := &activeConnection{}
	conn.setGridMetaCache("db", "expired", []string{"id"}, nil)
	conn.metaMu.Lock()
	conn.metaCache[makeMetaCacheKey("db", "expired")].fetchedAt = time.Now().Add(-2 * time.Minute)
	conn.metaMu.Unlock()
	conn.setGridMetaCache("db", "fresh", []string{"id"}, nil)
	if _, ok := conn.getCachedMeta("db", "expired"); ok {
		t.Fatal("expired cache entry should be pruned on write")
	}
	if _, ok := conn.getCachedMeta("db", "fresh"); !ok {
		t.Fatal("fresh cache entry should remain")
	}

	conn = &activeConnection{}
	for i := 0; i < maxTableMetaCacheEntries+10; i++ {
		conn.setColTypesCache("db", fmt.Sprintf("t%04d", i), map[string]string{"id": "int"})
	}
	conn.metaMu.RLock()
	size := len(conn.metaCache)
	conn.metaMu.RUnlock()
	if size > maxTableMetaCacheEntries {
		t.Fatalf("meta cache size = %d, want <= %d", size, maxTableMetaCacheEntries)
	}
}
