package pingtrace

import (
	"context"
	"encoding/json"
	"runtime"
	"testing"
)

func TestPingLoopbackICMP(t *testing.T) {
	tool := New()
	payload, _ := json.Marshal(Payload{
		Action:     ActionPingOnce,
		Host:       "127.0.0.1",
		TimeoutMs:  1000,
		PacketSize: 32,
	})
	res, err := tool.Run(context.Background(), string(payload))
	if err != nil {
		t.Fatalf("loopback ICMP ping 失败: %v", err)
	}
	pingRes, ok := res.(PingResult)
	if !ok {
		t.Fatalf("期望 PingResult，实际 %T", res)
	}
	if pingRes.Host != "127.0.0.1" {
		t.Fatalf("Host 异常: %+v", pingRes)
	}
	if !pingRes.Success {
		t.Fatalf("loopback ping 应成功: %+v", pingRes)
	}
}

func TestTraceHopAndFullLoopback(t *testing.T) {
	tool := New()

	hopPayload, _ := json.Marshal(Payload{
		Action:     ActionTraceHop,
		Host:       "127.0.0.1",
		Hop:        1,
		TimeoutMs:  800,
		PacketSize: 32,
	})
	res, err := tool.Run(context.Background(), string(hopPayload))
	if err != nil {
		t.Fatalf("trace-hop 失败: %v", err)
	}
	hop, ok := res.(HopResult)
	if !ok {
		t.Fatalf("期望 HopResult，实际 %T", res)
	}
	if hop.Hop != 1 {
		t.Fatalf("hop 序号异常: %+v", hop)
	}
	if runtime.GOOS == "windows" {
		if hop.Status != "SUCCESS" || !hop.IsFinal {
			t.Fatalf("Windows loopback trace-hop 应直达成功: %+v", hop)
		}
	} else if hop.Status != "ERROR" {
		t.Fatalf("非 Windows trace-hop 应返回 ERROR 提示: %+v", hop)
	}

	fullPayload, _ := json.Marshal(Payload{
		Action:    ActionTraceFull,
		Host:      "127.0.0.1",
		MaxHops:   1,
		TimeoutMs: 800,
	})
	res, err = tool.Run(context.Background(), string(fullPayload))
	if runtime.GOOS == "windows" {
		if err != nil {
			t.Fatalf("trace-full 失败: %v", err)
		}
		full, ok := res.(TraceFullResult)
		if !ok {
			t.Fatalf("期望 TraceFullResult，实际 %T", res)
		}
		if full.Host != "127.0.0.1" || len(full.Hops) != 1 || !full.Reached {
			t.Fatalf("Windows loopback trace-full 结果异常: %+v", full)
		}
	} else if err == nil {
		if _, ok := res.(TraceFullResult); !ok {
			t.Fatalf("期望 TraceFullResult，实际 %T", res)
		}
	}
}

func TestExecPingFallbackLoopback(t *testing.T) {
	res, err := execPingFallback("127.0.0.1", 1000, "00:00:00.000")
	if err != nil {
		t.Fatalf("execPingFallback 不应返回顶层错误: %v", err)
	}
	if res.Host != "127.0.0.1" {
		t.Fatalf("Host 异常: %+v", res)
	}
	if runtime.GOOS == "windows" && !res.Success {
		t.Fatalf("Windows 下 ping 兜底应成功: %+v", res)
	}
}
