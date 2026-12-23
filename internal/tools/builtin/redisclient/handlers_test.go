package redisclient

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func runAction(t *testing.T, tool *Tool, payload any) (any, error) {
	t.Helper()
	var raw string
	switch v := payload.(type) {
	case string:
		raw = v
	default:
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("序列化 payload 失败: %v", err)
		}
		raw = string(b)
	}
	return tool.Run(context.Background(), raw)
}

func asMap(t *testing.T, res any) map[string]any {
	t.Helper()
	m, ok := res.(map[string]any)
	if !ok {
		t.Fatalf("期望 map[string]any，实际 %T", res)
	}
	return m
}

// hasCommandAfter 判断从 from 索引开始记录的命令中是否存在指定命令（firstArg 非空时需匹配首个参数）。
func hasCommandAfter(cmds [][]string, from int, name, firstArg string) bool {
	for _, c := range cmds[from:] {
		if len(c) == 0 || !strings.EqualFold(c[0], name) {
			continue
		}
		if firstArg == "" || (len(c) > 1 && c[1] == firstArg) {
			return true
		}
	}
	return false
}

func TestConnectStatusListDBsSelectFlushDisconnect(t *testing.T) {
	srv := startFakeRedis(t)
	tool := New()
	defer tool.Close()

	srv.ConnectTool(t, tool)

	// 重复连接覆盖旧连接关闭分支
	srv.ConnectTool(t, tool)

	statusRes, err := runAction(t, tool, map[string]any{"action": ActionStatus})
	if err != nil {
		t.Fatalf("status 失败: %v", err)
	}
	status := asMap(t, statusRes)
	if status["connected"] != true {
		t.Fatalf("status 应返回已连接: %+v", status)
	}
	info, ok := status["info"].(map[string]string)
	if !ok || info["redis_version"] != "7.2.4" {
		t.Fatalf("status info 异常: %+v", status["info"])
	}
	dbs, ok := status["dbs"].([]DBInfo)
	if !ok || len(dbs) != 16 || dbs[0].Keys != 10 {
		t.Fatalf("status dbs 异常: %+v", status["dbs"])
	}

	listRes, err := runAction(t, tool, map[string]any{"action": ActionListDBs})
	if err != nil {
		t.Fatalf("list-dbs 失败: %v", err)
	}
	listMap := asMap(t, listRes)
	if len(listMap["dbs"].([]DBInfo)) != 16 {
		t.Fatalf("list-dbs 结果异常: %+v", listMap)
	}

	selectRes, err := runAction(t, tool, map[string]any{"action": ActionSelectDB, "db": 2})
	if err != nil {
		t.Fatalf("select-db 失败: %v", err)
	}
	selectMap := asMap(t, selectRes)
	if selectMap["currentDb"] != 2 || selectMap["connected"] != true {
		t.Fatalf("select-db 结果异常: %+v", selectMap)
	}

	flushRes, err := runAction(t, tool, map[string]any{"action": ActionFlushDB})
	if err != nil {
		t.Fatalf("flush-db 失败: %v", err)
	}
	if asMap(t, flushRes)["success"] != true {
		t.Fatalf("flush-db 结果异常: %+v", flushRes)
	}

	disconnectRes, err := runAction(t, tool, map[string]any{"action": ActionDisconnect})
	if err != nil {
		t.Fatalf("disconnect 失败: %v", err)
	}
	if asMap(t, disconnectRes)["connected"] != false {
		t.Fatalf("disconnect 结果异常: %+v", disconnectRes)
	}

	testRes, err := runAction(t, tool, map[string]any{
		"action":  ActionTestConnect,
		"options": ConnectOptions{Host: hostOf(t, srv), Port: portOf(srv), Timeout: 1000},
	})
	if err != nil {
		t.Fatalf("test-connect 失败: %v", err)
	}
	if asMap(t, testRes)["success"] != true {
		t.Fatalf("test-connect 结果异常: %+v", testRes)
	}
}

func hostOf(t *testing.T, f *fakeRedis) string {
	t.Helper()
	host, _ := f.HostPort()
	return host
}

func portOf(f *fakeRedis) int {
	_, port := f.HostPort()
	return port
}

func TestConnectFailureAndInvalidOptions(t *testing.T) {
	srv := startFakeRedis(t)
	host, port := srv.HostPort()
	srv.Close()

	tool := New()
	if _, err := runAction(t, tool, map[string]any{
		"action":  ActionConnect,
		"options": ConnectOptions{Host: host, Port: port, Timeout: 300},
	}); err == nil {
		t.Fatal("连接已关闭端口应报错")
	}
	if _, err := runAction(t, tool, map[string]any{
		"action":  ActionTestConnect,
		"options": ConnectOptions{Host: host, Port: port, Timeout: 300},
	}); err == nil {
		t.Fatal("test-connect 连接已关闭端口应报错")
	}
	if _, err := runAction(t, tool, map[string]any{
		"action":  ActionConnect,
		"options": ConnectOptions{Host: "127.0.0.1", Port: 70000},
	}); err == nil {
		t.Fatal("非法端口应报错")
	}
}

func TestExecCmd(t *testing.T) {
	srv := startFakeRedis(t)
	tool := New()
	defer tool.Close()
	srv.ConnectTool(t, tool)

	res, err := runAction(t, tool, map[string]any{"action": ActionExecCmd, "command": "PING"})
	if err != nil {
		t.Fatalf("exec-cmd PING 失败: %v", err)
	}
	m := asMap(t, res)
	if m["success"] != true || m["result"] != "PONG" {
		t.Fatalf("exec-cmd 结果异常: %+v", m)
	}

	res, err = runAction(t, tool, map[string]any{"action": ActionExecCmd, "command": `SET key "hello world"`})
	if err != nil {
		t.Fatalf("exec-cmd SET 失败: %v", err)
	}
	if asMap(t, res)["result"] != "OK" {
		t.Fatalf("exec-cmd SET 结果异常: %+v", res)
	}

	// 空命令与解析失败
	if _, err := runAction(t, tool, map[string]any{"action": ActionExecCmd, "command": "   "}); err == nil {
		t.Fatal("空命令应报错")
	}
	if _, err := runAction(t, tool, map[string]any{"action": ActionExecCmd, "command": `GET "unclosed`}); err == nil {
		t.Fatal("未闭合引号应报错")
	}

	// 服务端返回错误时 success=false 且不返回顶层 error
	offline := New()
	offline.client = offlineRedisClient()
	res, err = runAction(t, offline, map[string]any{"action": ActionExecCmd, "command": "PING"})
	if err != nil {
		t.Fatalf("服务端错误不应返回顶层 error: %v", err)
	}
	failMap := asMap(t, res)
	if failMap["success"] != false || failMap["error"] == "" {
		t.Fatalf("服务端错误结果异常: %+v", failMap)
	}
}

func TestKeyOperations(t *testing.T) {
	srv := startFakeRedis(t)
	tool := New()
	defer tool.Close()
	srv.ConnectTool(t, tool)

	// get-key：String
	res, err := runAction(t, tool, map[string]any{"action": ActionGetKey, "key": "str1"})
	if err != nil {
		t.Fatalf("get-key str1 失败: %v", err)
	}
	strMap := asMap(t, res)
	if strMap["exists"] != true || strMap["type"] != "string" || strMap["value"] != "hello" || strMap["size"] != 5 {
		t.Fatalf("get-key String 结果异常: %+v", strMap)
	}
	if strMap["ttl"] != int64(3600) {
		t.Fatalf("get-key TTL 异常: %+v", strMap["ttl"])
	}

	// get-key：二进制与持久化 TTL
	res, _ = runAction(t, tool, map[string]any{"action": ActionGetKey, "key": "bin1"})
	binMap := asMap(t, res)
	if binMap["isBinary"] != true {
		t.Fatalf("二进制探测异常: %+v", binMap)
	}
	res, _ = runAction(t, tool, map[string]any{"action": ActionGetKey, "key": "persist1"})
	if asMap(t, res)["ttl"] != int64(-1) {
		t.Fatalf("持久化 Key TTL 应为 -1: %+v", res)
	}

	// get-key：不存在
	res, _ = runAction(t, tool, map[string]any{"action": ActionGetKey, "key": "missing"})
	if asMap(t, res)["exists"] != false {
		t.Fatalf("不存在 Key 结果异常: %+v", res)
	}
	// get-key：空 key
	if _, err := runAction(t, tool, map[string]any{"action": ActionGetKey, "key": ""}); err == nil {
		t.Fatal("空 key 应报错")
	}

	// get-key：Hash / List / Set / ZSet / Stream 及截断标志
	for _, tc := range []struct {
		key       string
		wantType  string
		truncated bool
	}{
		{"hash1", "hash", false},
		{"hashbig", "hash", true},
		{"list1", "list", false},
		{"listbig", "list", true},
		{"set1", "set", false},
		{"setbig", "set", true},
		{"zset1", "zset", false},
		{"zsetbig", "zset", true},
		{"stream1", "stream", false},
		{"streambig", "stream", true},
		{"weird1", "bitmap", false},
	} {
		res, err := runAction(t, tool, map[string]any{"action": ActionGetKey, "key": tc.key})
		if err != nil {
			t.Fatalf("get-key %s 失败: %v", tc.key, err)
		}
		m := asMap(t, res)
		if m["type"] != tc.wantType || m["truncated"] != tc.truncated {
			t.Fatalf("get-key %s 结果异常: %+v", tc.key, m)
		}
		if m["value"] == nil {
			t.Fatalf("get-key %s 缺少 value: %+v", tc.key, m)
		}
	}

	// set-key：五种类型
	for _, payload := range []map[string]any{
		{"action": ActionSetKey, "key": "str1", "type": "string", "value": "hello", "ttl": 60},
		{"action": ActionSetKey, "key": "hash1", "type": "hash", "value": map[string]any{"f1": "v1", "f2": "v2"}},
		{"action": ActionSetKey, "key": "list1", "type": "list", "value": []string{"a", "b"}, "ttl": 10},
		{"action": ActionSetKey, "key": "set1", "type": "set", "value": []string{"m1", "m2"}},
		{"action": ActionSetKey, "key": "zset1", "type": "zset", "value": []ZSetMember{{Member: "m1", Score: 1}, {Member: "m2", Score: 2.5}}},
		{"action": ActionSetKey, "key": "listbig", "type": "list", "value": []string{"only-one"}, "force": true},
		{"action": ActionSetKey, "key": "setbig", "type": "set", "value": []string{"only-one"}, "force": true},
		{"action": ActionSetKey, "key": "zsetbig", "type": "zset", "value": []ZSetMember{{Member: "m1", Score: 1}}, "force": true},
	} {
		res, err := runAction(t, tool, payload)
		if err != nil {
			t.Fatalf("set-key %v 失败: %v", payload["key"], err)
		}
		if asMap(t, res)["success"] != true {
			t.Fatalf("set-key 结果异常: %+v", res)
		}
	}

	// set-key：截断保护、非法数据与空 key
	for _, payload := range []map[string]any{
		{"action": ActionSetKey, "key": "", "type": "string", "value": "x"},
		{"action": ActionSetKey, "key": "listbig", "type": "list", "value": []string{"only-one"}},
		{"action": ActionSetKey, "key": "setbig", "type": "set", "value": []string{"only-one"}},
		{"action": ActionSetKey, "key": "zsetbig", "type": "zset", "value": []ZSetMember{{Member: "m1", Score: 1}}},
		{"action": ActionSetKey, "key": "hash1", "type": "hash", "value": map[string]any{}},
		{"action": ActionSetKey, "key": "hash1", "type": "hash", "value": "not-a-map"},
		{"action": ActionSetKey, "key": "list1", "type": "list", "value": "not-a-list"},
		{"action": ActionSetKey, "key": "set1", "type": "set", "value": 123},
		{"action": ActionSetKey, "key": "zset1", "type": "zset", "value": "not-a-zset"},
		{"action": ActionSetKey, "key": "x1", "type": "stream", "value": "x"},
	} {
		if _, err := runAction(t, tool, payload); err == nil {
			t.Fatalf("set-key 应报错: %+v", payload)
		}
	}

	// set-key TTL 语义：0 继承原 TTL，负数显式设为永久（Hash 需 PERSIST，重建类型不再补 EXPIRE）
	mark := len(srv.Commands())
	if _, err := runAction(t, tool, map[string]any{"action": ActionSetKey, "key": "hash1", "type": "hash", "value": map[string]any{"f1": "v1"}, "ttl": -1}); err != nil {
		t.Fatalf("set-key hash 永久保存失败: %v", err)
	}
	if cmds := srv.Commands(); !hasCommandAfter(cmds, mark, "PERSIST", "hash1") || hasCommandAfter(cmds, mark, "EXPIRE", "hash1") {
		t.Fatalf("hash 显式 TTL=-1 应 PERSIST 且不 EXPIRE: %v", cmds[mark:])
	}
	mark = len(srv.Commands())
	if _, err := runAction(t, tool, map[string]any{"action": ActionSetKey, "key": "list1", "type": "list", "value": []string{"a", "b"}, "ttl": -1}); err != nil {
		t.Fatalf("set-key list 永久保存失败: %v", err)
	}
	if cmds := srv.Commands(); hasCommandAfter(cmds, mark, "EXPIRE", "list1") {
		t.Fatalf("list 显式 TTL=-1 不应继承旧 TTL: %v", cmds[mark:])
	}
	mark = len(srv.Commands())
	if _, err := runAction(t, tool, map[string]any{"action": ActionSetKey, "key": "list1", "type": "list", "value": []string{"a", "b"}, "ttl": 0}); err != nil {
		t.Fatalf("set-key list TTL=0 失败: %v", err)
	}
	if cmds := srv.Commands(); !hasCommandAfter(cmds, mark, "EXPIRE", "list1") {
		t.Fatalf("list TTL=0 应继承原 TTL: %v", cmds[mark:])
	}

	// del-keys
	res, err = runAction(t, tool, map[string]any{"action": ActionDelKeys, "keys": []string{"a", "b"}})
	if err != nil || asMap(t, res)["deleted"] != int64(2) {
		t.Fatalf("del-keys 结果异常: %+v / %v", res, err)
	}
	res, err = runAction(t, tool, map[string]any{"action": ActionDelKeys, "keys": []string{}})
	if err != nil || asMap(t, res)["deleted"] != 0 {
		t.Fatalf("del-keys 空列表结果异常: %+v / %v", res, err)
	}

	// set-ttl
	res, err = runAction(t, tool, map[string]any{"action": ActionSetTTL, "key": "str1", "ttl": 60})
	if err != nil || asMap(t, res)["ttl"] != int64(60) || asMap(t, res)["success"] != true {
		t.Fatalf("set-ttl 结果异常: %+v / %v", res, err)
	}
	res, err = runAction(t, tool, map[string]any{"action": ActionSetTTL, "key": "str1", "ttl": -1})
	if err != nil || asMap(t, res)["ttl"] != -1 || asMap(t, res)["success"] != true {
		t.Fatalf("set-ttl 持久化结果异常: %+v / %v", res, err)
	}
	if _, err := runAction(t, tool, map[string]any{"action": ActionSetTTL, "key": "", "ttl": 10}); err == nil {
		t.Fatal("set-ttl 空 key 应报错")
	}
	if _, err := runAction(t, tool, map[string]any{"action": ActionSetTTL, "key": "str1", "ttl": 0}); err == nil {
		t.Fatal("set-ttl ttl=0 应报错（EXPIRE 0 会立即删除 Key）")
	}
	// 已永久 Key 再设永久应视为成功（PERSIST 返回 0 但 EXISTS 为 1）
	res, err = runAction(t, tool, map[string]any{"action": ActionSetTTL, "key": "persist1", "ttl": -1})
	if err != nil || asMap(t, res)["success"] != true || asMap(t, res)["ttl"] != -1 {
		t.Fatalf("已永久 Key 再设永久应成功: %+v / %v", res, err)
	}
	// 不存在的 Key 设置 TTL 应返回 success=false
	res, err = runAction(t, tool, map[string]any{"action": ActionSetTTL, "key": "missing", "ttl": 60})
	if err != nil || asMap(t, res)["success"] != false {
		t.Fatalf("不存在的 Key 设置 TTL 应返回 success=false: %+v / %v", res, err)
	}

	// rename-key
	res, err = runAction(t, tool, map[string]any{"action": ActionRenameKey, "key": "old", "newKey": "new"})
	if err != nil || asMap(t, res)["key"] != "new" {
		t.Fatalf("rename-key 结果异常: %+v / %v", res, err)
	}
	if _, err := runAction(t, tool, map[string]any{"action": ActionRenameKey, "key": "", "newKey": "new"}); err == nil {
		t.Fatal("rename-key 空 key 应报错")
	}
	if _, err := runAction(t, tool, map[string]any{"action": ActionRenameKey, "key": "old", "newKey": ""}); err == nil {
		t.Fatal("rename-key 空 newKey 应报错")
	}
}

func TestScanKeysAndDiagnostics(t *testing.T) {
	srv := startFakeRedis(t)
	tool := New()
	defer tool.Close()
	srv.ConnectTool(t, tool)

	res, err := runAction(t, tool, map[string]any{"action": ActionScanKeys, "pattern": "user:*", "count": 1})
	if err != nil {
		t.Fatalf("scan-keys 失败: %v", err)
	}
	scanMap := asMap(t, res)
	keys, ok := scanMap["keys"].([]KeyItem)
	if !ok || len(keys) != 2 || scanMap["total"] != 2 {
		t.Fatalf("scan-keys 结果异常: %+v", scanMap)
	}
	if keys[0].Key != "k1" || keys[0].Type != "string" || keys[0].TTL != 3600 {
		t.Fatalf("scan-keys 单项异常: %+v", keys[0])
	}

	// 默认参数分支
	if _, err := runAction(t, tool, map[string]any{"action": ActionScanKeys}); err != nil {
		t.Fatalf("scan-keys 默认参数失败: %v", err)
	}

	slowRes, err := runAction(t, tool, map[string]any{"action": ActionSlowlogGet, "count": 0})
	if err != nil {
		t.Fatalf("slowlog-get 失败: %v", err)
	}
	slowMap := asMap(t, slowRes)
	logs := slowMap["logs"].([]map[string]any)
	if len(logs) != 1 || logs[0]["cmd"] != "GET foo" || logs[0]["durationMs"] != 1.5 {
		t.Fatalf("slowlog-get 结果异常: %+v", logs)
	}
	if slowMap["total"] != 1 {
		t.Fatalf("slowlog-get total 异常: %+v", slowMap)
	}

	resetRes, err := runAction(t, tool, map[string]any{"action": ActionSlowlogReset})
	if err != nil || asMap(t, resetRes)["success"] != true {
		t.Fatalf("slowlog-reset 结果异常: %+v / %v", resetRes, err)
	}

	clientRes, err := runAction(t, tool, map[string]any{"action": ActionClientList})
	if err != nil {
		t.Fatalf("client-list 失败: %v", err)
	}
	clientMap := asMap(t, clientRes)
	clients := clientMap["clients"].([]map[string]string)
	if len(clients) != 2 || clients[0]["id"] != "1" || clientMap["total"] != 2 {
		t.Fatalf("client-list 结果异常: %+v", clientMap)
	}
}

func TestDisconnectedActionsAndInvalidPayload(t *testing.T) {
	tool := New()

	actions := []string{
		ActionListDBs, ActionSelectDB, ActionScanKeys, ActionGetKey, ActionSetKey,
		ActionDelKeys, ActionSetTTL, ActionRenameKey, ActionExecCmd,
		ActionSlowlogGet, ActionSlowlogReset, ActionFlushDB, ActionClientList,
	}
	for _, action := range actions {
		payload := map[string]any{"action": action, "key": "k", "type": "string", "value": "v"}
		if _, err := runAction(t, tool, payload); err == nil {
			t.Fatalf("未连接时 action=%s 应报错", action)
		}
	}

	if _, err := runAction(t, tool, `invalid-json`); err == nil {
		t.Fatal("非法 JSON 应报错")
	}
	if _, err := runAction(t, tool, map[string]any{"action": "not-exist"}); err == nil {
		t.Fatal("未知 action 应报错")
	}
	if _, err := runAction(t, tool, ``); err != nil {
		t.Fatalf("空 payload 应按默认 status 处理: %v", err)
	}
}

func TestOfflineClientErrorBranches(t *testing.T) {
	tool := New()
	tool.client = offlineRedisClient()
	defer tool.Close()

	// status 在 Ping 失败时返回错误
	if _, err := runAction(t, tool, map[string]any{"action": ActionStatus}); err == nil {
		t.Fatal("status 在离线客户端下应报错")
	}

	// 所有依赖服务端响应的 action 均应返回错误（而非 panic）
	for _, payload := range []map[string]any{
		{"action": ActionListDBs},
		{"action": ActionSelectDB, "db": 1},
		{"action": ActionScanKeys},
		{"action": ActionGetKey, "key": "k"},
		{"action": ActionSetKey, "key": "k", "type": "string", "value": "v"},
		{"action": ActionDelKeys, "keys": []string{"k"}},
		{"action": ActionSetTTL, "key": "k", "ttl": 10},
		{"action": ActionRenameKey, "key": "a", "newKey": "b"},
		{"action": ActionSlowlogGet},
		{"action": ActionSlowlogReset},
		{"action": ActionFlushDB},
		{"action": ActionClientList},
	} {
		if _, err := runAction(t, tool, payload); err == nil {
			t.Fatalf("离线客户端下 action=%v 应报错", payload["action"])
		}
	}

	// handleSetKey 的 TTL 读取失败被忽略，但后续写入失败应返回错误
	if _, err := runAction(t, tool, map[string]any{
		"action": ActionSetKey, "key": "k", "type": "string", "value": "v",
	}); err == nil || !strings.Contains(err.Error(), "写入 String 失败") {
		t.Fatalf("期望写入 String 失败错误，实际: %v", err)
	}
}
