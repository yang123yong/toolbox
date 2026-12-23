package pingtrace

import (
	"context"
	"encoding/json"
	"net"
	"runtime"
	"testing"
)

func TestSanitizeHostAndPortMore(t *testing.T) {
	cases := []struct {
		name     string
		rawHost  string
		port     int
		wantHost string
		wantPort int
		wantErr  bool
	}{
		{"scheme only trimmed", "tcp://example.com", 0, "example.com", 0, false},
		{"query trimmed", "example.com?x=1", 443, "example.com", 443, false},
		{"existing port preserved", "example.com:8080", 443, "example.com", 443, false},
		{"host port parsed", "example.com:8080", 0, "example.com", 8080, false},
		{"ipv6 bracket host port", "[::1]:6379", 0, "::1", 6379, false},
		{"whitespace trimmed", "  example.com  ", 0, "example.com", 0, false},
		{"empty scheme", "https://", 0, "", 0, true},
		{"empty path host", "https:///path", 0, "", 0, true},
		{"invalid non numeric port", "example.com:abc", 0, "", 0, true},
		{"port zero", "example.com:0", 0, "", 0, true},
		{"negative existing port", "example.com", -1, "", 0, true},
		{"too large existing port", "example.com", 65536, "", 0, true},
		{"illegal semicolon", "example.com;whoami", 0, "", 0, true},
		{"illegal backslash", "example.com\\x", 0, "", 0, true},
		{"illegal quote", "example.com'", 0, "", 0, true},
		{"leading dash option", "-t", 0, "", 0, true},
		{"leading dash option with port", "-t:80", 0, "", 0, true},
		{"leading dash after scheme", "https://-t", 0, "", 0, true},
		{"empty brackets", "[]", 0, "", 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			host, port, err := sanitizeHostAndPort(c.rawHost, c.port)
			if c.wantErr {
				if err == nil {
					t.Fatalf("sanitizeHostAndPort(%q, %d) 应报错，实际返回 (%q, %d)", c.rawHost, c.port, host, port)
				}
				return
			}
			if err != nil {
				t.Fatalf("sanitizeHostAndPort(%q, %d) 意外报错: %v", c.rawHost, c.port, err)
			}
			if host != c.wantHost || port != c.wantPort {
				t.Fatalf("sanitizeHostAndPort(%q, %d) = (%q, %d)，期望 (%q, %d)", c.rawHost, c.port, host, port, c.wantHost, c.wantPort)
			}
		})
	}
}

func TestTCPPingSuccessAndFailure(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("启动本地监听失败: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	done := make(chan struct{})
	go func() {
		for {
			conn, acceptErr := ln.Accept()
			if acceptErr != nil {
				close(done)
				return
			}
			_ = conn.Close()
		}
	}()

	tool := New()
	payload, _ := json.Marshal(Payload{
		Action:    ActionPingOnce,
		Protocol:  "tcp",
		Host:      "127.0.0.1",
		Port:      port,
		TimeoutMs: 1000,
	})
	res, err := tool.Run(context.Background(), string(payload))
	if err != nil {
		t.Fatalf("TCP ping 失败: %v", err)
	}
	pingRes, ok := res.(PingResult)
	if !ok {
		t.Fatalf("期望 PingResult，实际 %T", res)
	}
	if !pingRes.Success || pingRes.IP != "127.0.0.1" || pingRes.TTL != 64 {
		t.Fatalf("TCP ping 成功结果异常: %+v", pingRes)
	}
	if pingRes.RTTMs < 0 {
		t.Fatalf("RTT 不应为负: %+v", pingRes)
	}

	_ = ln.Close()
	<-done

	closedPayload, _ := json.Marshal(Payload{
		Action:    ActionPingOnce,
		Protocol:  "tcp",
		Host:      "127.0.0.1",
		Port:      port,
		TimeoutMs: 200,
	})
	res, err = tool.Run(context.Background(), string(closedPayload))
	if err != nil {
		t.Fatalf("关闭端口后的 TCP ping 不应返回顶层错误: %v", err)
	}
	failed := res.(PingResult)
	if failed.Success || failed.Error == "" {
		t.Fatalf("连接已关闭端口应失败并带错误信息: %+v", failed)
	}
}

func TestParsePingCommandMetricsWindowsAndInvalid(t *testing.T) {
	winOut := "Reply from 8.8.8.8: bytes=32 time=12ms TTL=118"
	ttl, rtt := parsePingCommandMetrics(winOut)
	if ttl != 118 || rtt != 12 {
		t.Fatalf("Windows ping 解析异常: ttl=%d rtt=%v", ttl, rtt)
	}

	lowerOut := "64 bytes from 1.1.1.1: icmp_seq=1 ttl=64 time=0.512 ms"
	ttl, rtt = parsePingCommandMetrics(lowerOut)
	if ttl != 64 || rtt != 0.512 {
		t.Fatalf("小写 ping 解析异常: ttl=%d rtt=%v", ttl, rtt)
	}

	ttl, rtt = parsePingCommandMetrics("TTL=abc TIME=badms")
	if ttl != 64 || rtt != 0 {
		t.Fatalf("非法字段应回退默认值: ttl=%d rtt=%v", ttl, rtt)
	}

	ttl, rtt = parsePingCommandMetrics("TTL=50 TIME=0ms")
	if ttl != 50 || rtt != 0 {
		t.Fatalf("TIME=0ms 不应覆盖 RTT: ttl=%d rtt=%v", ttl, rtt)
	}
}

func TestParseTracerouteOutput(t *testing.T) {
	out := `traceroute to 8.8.8.8 (8.8.8.8), 30 hops max, 60 byte packets
 1  192.168.1.1  1.234 ms
 2  10.0.0.1  5.6 ms
 3  *
 4  8.8.8.8  20.5 ms
`
	res := parseTracerouteOutput("8.8.8.8", out)
	if res.Host != "8.8.8.8" {
		t.Fatalf("Host 异常: %q", res.Host)
	}
	if len(res.Hops) != 3 {
		t.Fatalf("期望解析 3 跳（跳过 * 行），实际 %d: %+v", len(res.Hops), res.Hops)
	}
	if res.Hops[0].Hop != 1 || res.Hops[0].IP != "192.168.1.1" || res.Hops[0].RTTMs != 1.234 || res.Hops[0].Status != "SUCCESS" {
		t.Fatalf("第 1 跳解析异常: %+v", res.Hops[0])
	}
	if res.Hops[1].Hop != 2 || res.Hops[1].RTTMs != 5.6 {
		t.Fatalf("第 2 跳解析异常: %+v", res.Hops[1])
	}
	if res.Hops[2].IP != "8.8.8.8" || res.Hops[2].RTTMs != 20.5 {
		t.Fatalf("第 4 行解析异常: %+v", res.Hops[2])
	}

	empty := parseTracerouteOutput("example.com", "traceroute to example.com\n")
	if len(empty.Hops) != 0 {
		t.Fatalf("仅标题行不应产生跳点: %+v", empty.Hops)
	}

	noRTT := parseTracerouteOutput("example.com", " 1  192.168.1.1\n")
	if len(noRTT.Hops) != 1 || noRTT.Hops[0].RTTMs != 0 {
		t.Fatalf("缺少 RTT 字段时应为 0: %+v", noRTT.Hops)
	}
}

func TestTraceHopNonWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("仅验证非 Windows 兜底分支")
	}
	tool := New()
	res, err := tool.Run(context.Background(), `{"action":"trace-hop","host":"127.0.0.1","hop":0,"timeoutMs":100}`)
	if err != nil {
		t.Fatalf("trace-hop 非 Windows 兜底不应报错: %v", err)
	}
	hop, ok := res.(HopResult)
	if !ok {
		t.Fatalf("期望 HopResult，实际 %T", res)
	}
	if hop.Hop != 1 || hop.Status != "ERROR" || hop.Error == "" {
		t.Fatalf("非 Windows trace-hop 结果异常: %+v", hop)
	}
}
