// Package redisclient 自动化单元测试：覆盖元信息校验、非法参数拦截与命令分发安全
package redisclient

import (
	"context"
	"testing"
)

func TestToolInfo(t *testing.T) {
	tool := New()
	info := tool.Info()
	if info.ID != ToolID {
		t.Fatalf("expected ToolID %s, got %s", ToolID, info.ID)
	}
	if info.Name == "" {
		t.Fatal("expected non-empty tool name")
	}
}

func TestParseCommandLine(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{"PING", []string{"PING"}},
		{"SET user:1 \"hello world\"", []string{"SET", "user:1", "hello world"}},
		{`SET user:2 "hello \"quoted\" world"`, []string{"SET", "user:2", `hello "quoted" world`}},
		{"HSET myhash key1 'val 123' key2 val2", []string{"HSET", "myhash", "key1", "val 123", "key2", "val2"}},
		{"  INFO   MEMORY  ", []string{"INFO", "MEMORY"}},
	}

	for _, c := range cases {
		res, err := parseCommandLine(c.input)
		if err != nil {
			t.Fatalf("for %q unexpected error: %v", c.input, err)
		}
		if len(res) != len(c.expected) {
			t.Fatalf("for %q, expected len %d, got %d: %v", c.input, len(c.expected), len(res), res)
		}
		for i := range res {
			if res[i] != c.expected[i] {
				t.Fatalf("for %q at %d, expected %s, got %s", c.input, i, c.expected[i], res[i])
			}
		}
	}

	if _, err := parseCommandLine(`SET key "unclosed`); err == nil {
		t.Fatal("expected error for unclosed quote")
	}
	if _, err := parseCommandLine(`SET key trailing\`); err == nil {
		t.Fatal("expected error for trailing backslash")
	}
}

func TestBuildRedisOptions(t *testing.T) {
	norm, timeout, rOpts, err := buildRedisOptions(ConnectOptions{Host: "[::1]", Port: 6380, Timeout: 5000})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if norm.Host != "::1" || rOpts.Addr != "[::1]:6380" || timeout.Milliseconds() != 5000 {
		t.Fatalf("unexpected normalized opts: %+v / %s / %v", norm, rOpts.Addr, timeout)
	}

	if _, _, _, err := buildRedisOptions(ConnectOptions{Host: "127.0.0.1", Port: 70000}); err == nil {
		t.Fatal("expected error for out-of-range port")
	}
	if _, _, _, err := buildRedisOptions(ConnectOptions{Host: "127.0.0.1", DB: -1}); err == nil {
		t.Fatal("expected error for negative DB")
	}
}

func TestParseInfoString(t *testing.T) {
	sample := `# Server
redis_version:7.2.4
os:Linux 5.15.0

# Memory
used_memory:1048576
used_memory_human:1.00M

# Keyspace
db0:keys=10,expires=2,avg_ttl=3600
db1:keys=5,expires=0,avg_ttl=0
`
	infoMap := parseInfoString(sample)
	if infoMap["redis_version"] != "7.2.4" {
		t.Fatalf("expected 7.2.4, got %s", infoMap["redis_version"])
	}
	if infoMap["used_memory_human"] != "1.00M" {
		t.Fatalf("expected 1.00M, got %s", infoMap["used_memory_human"])
	}

	dbs := parseKeyspace(infoMap)
	if len(dbs) != 16 {
		t.Fatalf("expected 16 DBs, got %d", len(dbs))
	}
	if dbs[0].Keys != 10 || dbs[0].Expires != 2 {
		t.Fatalf("unexpected db0 stats: %+v", dbs[0])
	}
	if dbs[1].Keys != 5 {
		t.Fatalf("unexpected db1 stats: %+v", dbs[1])
	}
	if dbs[2].Keys != 0 {
		t.Fatalf("expected db2 to have 0 keys, got %d", dbs[2].Keys)
	}
}

func TestFormatRedisOutput(t *testing.T) {
	if formatRedisOutput(nil) != "(nil)" {
		t.Fatalf("expected (nil), got %s", formatRedisOutput(nil))
	}
	if formatRedisOutput(int64(42)) != "(integer) 42" {
		t.Fatalf("expected (integer) 42, got %s", formatRedisOutput(int64(42)))
	}
	if formatRedisOutput("PONG") != "PONG" {
		t.Fatalf("expected PONG, got %s", formatRedisOutput("PONG"))
	}
	nested := formatRedisOutput([]any{"a", int64(2), nil, []any{"x"}})
	want := "1) a\n2) (integer) 2\n3) (nil)\n4) 1) x"
	if nested != want {
		t.Fatalf("nested array format = %q, want %q", nested, want)
	}
	if formatRedisOutput(3.5) != "3.5" {
		t.Fatalf("default format = %q, want 3.5", formatRedisOutput(3.5))
	}
}

func TestToolStatusDisconnected(t *testing.T) {
	tool := New()
	res, err := tool.Run(context.Background(), `{"action":"status"}`)
	if err != nil {
		t.Fatalf("status failed: %v", err)
	}
	m, ok := res.(map[string]any)
	if !ok || m["connected"] != false {
		t.Fatalf("expected connected=false, got %+v", res)
	}

	// 验证未连接时执行慢日志与清空操作的报错
	if _, err := tool.Run(context.Background(), `{"action":"slowlog-get"}`); err == nil {
		t.Fatal("expected error for slowlog-get when disconnected")
	}
	if _, err := tool.Run(context.Background(), `{"action":"flush-db"}`); err == nil {
		t.Fatal("expected error for flush-db when disconnected")
	}
}

func TestIsBinaryString(t *testing.T) {
	if isBinaryString("hello world") {
		t.Fatal("normal text should not be binary")
	}
	if isBinaryString(`{"name": "alice", "age": 18}`) {
		t.Fatal("json text should not be binary")
	}
	if !isBinaryString("abc\x00def") {
		t.Fatal("string with null byte should be binary")
	}
	if !isBinaryString(string([]byte{0xff, 0xfe, 0x01})) {
		t.Fatal("invalid utf8 byte sequence should be binary")
	}
	if isBinaryString("你好 Redis 🚀") {
		t.Fatal("valid utf8 text should not be binary")
	}
}

func TestToolCloseWhenDisconnectedAndConnected(t *testing.T) {
	tool := New()
	if err := tool.Close(); err != nil {
		t.Fatalf("Close when disconnected failed: %v", err)
	}
	res, err := tool.Run(context.Background(), `{"action":"status"}`)
	if err != nil {
		t.Fatalf("status after Close failed: %v", err)
	}
	m := res.(map[string]any)
	if m["connected"] != false {
		t.Fatalf("expected connected=false after Close, got %+v", m)
	}
}
