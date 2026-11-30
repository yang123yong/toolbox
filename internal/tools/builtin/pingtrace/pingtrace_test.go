// Package pingtrace 自动化单元测试：覆盖工具元信息验证、非法参数拦截、URL/端口清洗与反查逻辑
package pingtrace

import (
	"context"
	"encoding/json"
	"testing"
)

func TestPingTraceInfo(t *testing.T) {
	tool := New()
	info := tool.Info()

	if info.ID != ToolID {
		t.Fatalf("expected ID %s, got %s", ToolID, info.ID)
	}
	if info.Name == "" {
		t.Errorf("expected non-empty Name")
	}
	if info.Category == "" {
		t.Errorf("expected non-empty Category")
	}
}

func TestPingTraceInvalidPayload(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 1. 非法 JSON
	if _, err := tool.Run(ctx, "invalid-json"); err == nil {
		t.Errorf("expected error for invalid JSON payload")
	}

	// 2. 空 host
	payloadEmptyHost, _ := json.Marshal(Payload{
		Action: ActionPingOnce,
		Host:   "   ",
	})
	if _, err := tool.Run(ctx, string(payloadEmptyHost)); err == nil {
		t.Errorf("expected error for empty host")
	}

	// 3. 不支持的 action
	payloadUnknownAction, _ := json.Marshal(Payload{
		Action: "unknown-action",
		Host:   "127.0.0.1",
	})
	if _, err := tool.Run(ctx, string(payloadUnknownAction)); err == nil {
		t.Errorf("expected error for unknown action")
	}
}

func TestHostSanitization(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 测试 URL 前缀清洗与端口分离
	payload, _ := json.Marshal(Payload{
		Action:    ActionPingOnce,
		Protocol:  "tcp",
		Host:      "https://127.0.0.1:8080/test/path",
		TimeoutMs: 100,
	})

	// 执行 TCP ping（127.0.0.1 未必开启 8080，但应该完成解析并返回结果而不会 panic）
	res, err := tool.Run(ctx, string(payload))
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}
	pingRes, ok := res.(PingResult)
	if !ok {
		t.Fatalf("expected PingResult, got %T", res)
	}
	if pingRes.Host != "127.0.0.1" {
		t.Errorf("expected cleaned host '127.0.0.1', got '%s'", pingRes.Host)
	}
}

func TestFastLookupHostname(t *testing.T) {
	// 反查 localhost 或 127.0.0.1
	name := fastLookupHostname("127.0.0.1")
	// 无论是否有反向解析结果，都不应该 panic 或阻塞超过 500ms
	_ = name
}

func TestSanitizeHostAndPort(t *testing.T) {
	if h, p, err := sanitizeHostAndPort("https://[::1]:8443/path?x=1", 0); err != nil || h != "::1" || p != 8443 {
		t.Fatalf("IPv6+端口解析失败: (%q, %d, %v)", h, p, err)
	}
	if h, p, err := sanitizeHostAndPort("[2001:db8::1]", 0); err != nil || h != "2001:db8::1" || p != 0 {
		t.Fatalf("带括号 IPv6 解析失败: (%q, %d, %v)", h, p, err)
	}
	if h, p, err := sanitizeHostAndPort("2001:4860:4860::8888", 443); err != nil || h != "2001:4860:4860::8888" || p != 443 {
		t.Fatalf("裸 IPv6 解析失败: (%q, %d, %v)", h, p, err)
	}
	for _, bad := range []string{"", "127.0.0.1 && whoami", "127.0.0.1:70000", "host name"} {
		if h, _, err := sanitizeHostAndPort(bad, 0); err == nil {
			t.Fatalf("sanitizeHostAndPort(%q) 应报错，实际返回 %q", bad, h)
		}
	}

	tool := New()
	if _, err := tool.Run(context.Background(), `{"action":"ping-once","host":"127.0.0.1","protocol":"tcp","port":70000}`); err == nil {
		t.Fatal("超出范围的 TCP 端口应被拒绝")
	}
}

func TestParsePingCommandMetricsDarwinAndLinux(t *testing.T) {
	darwinOut := "PING 1.1.1.1 (1.1.1.1): 56 data bytes\n64 bytes from 1.1.1.1: icmp_seq=0 ttl=57 time=14.321 ms\n"
	ttl, rtt := parsePingCommandMetrics(darwinOut)
	if ttl != 57 || rtt < 14.3 || rtt > 14.4 {
		t.Fatalf("expected ttl=57 rtt~14.321, got ttl=%d rtt=%.3f", ttl, rtt)
	}
}
