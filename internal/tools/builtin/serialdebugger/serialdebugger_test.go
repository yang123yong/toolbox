// Package serialdebugger serialdebugger_test.go: 串口调试工具内置自动化单测。
package serialdebugger

import (
	"context"
	"encoding/json"
	"testing"
)

func TestSerialDebugger_Info(t *testing.T) {
	tool := New()
	info := tool.Info()

	if info.ID != ToolID {
		t.Errorf("expected ID %s, got %s", ToolID, info.ID)
	}
	if info.Category != "communication" {
		t.Errorf("expected Category communication, got %s", info.Category)
	}
}

func TestSerialDebugger_StatusAndGetPorts(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 测试默认 status
	res, err := tool.Run(ctx, "")
	if err != nil {
		t.Fatalf("Run(status) returned error: %v", err)
	}

	status, ok := res.(StatusResult)
	if !ok {
		t.Fatalf("expected StatusResult type, got %T", res)
	}
	if status.Connected {
		t.Errorf("expected not connected initially")
	}

	// 测试 get-ports
	payload, _ := json.Marshal(map[string]string{"action": ActionGetPorts})
	resPorts, err := tool.Run(ctx, string(payload))
	if err != nil {
		t.Fatalf("Run(get-ports) returned error: %v", err)
	}
	portsMap, ok := resPorts.(map[string]any)
	if !ok || portsMap["ports"] == nil {
		t.Fatalf("expected ports array in result, got %#v", resPorts)
	}
}

func TestSerialDebugger_ControlActions(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 测试 set-dtr
	payloadDTR, _ := json.Marshal(RequestPayload{Action: ActionSetDTR, DTR: true})
	res, err := tool.Run(ctx, string(payloadDTR))
	if err != nil {
		t.Fatalf("Run(set-dtr) failed: %v", err)
	}
	status := res.(StatusResult)
	if !status.DTR {
		t.Errorf("expected DTR to be true")
	}

	// 测试 set-rts
	payloadRTS, _ := json.Marshal(RequestPayload{Action: ActionSetRTS, RTS: true})
	res, err = tool.Run(ctx, string(payloadRTS))
	if err != nil {
		t.Fatalf("Run(set-rts) failed: %v", err)
	}
	status = res.(StatusResult)
	if !status.RTS {
		t.Errorf("expected RTS to be true")
	}

	// 测试 clear-logs
	payloadClear, _ := json.Marshal(RequestPayload{Action: ActionClearLogs})
	res, err = tool.Run(ctx, string(payloadClear))
	if err != nil {
		t.Fatalf("Run(clear-logs) failed: %v", err)
	}
	status = res.(StatusResult)
	if len(status.Logs) != 0 {
		t.Errorf("expected logs to be empty")
	}

	// 测试 reset-counts
	payloadReset, _ := json.Marshal(RequestPayload{Action: ActionResetCount})
	res, err = tool.Run(ctx, string(payloadReset))
	if err != nil {
		t.Fatalf("Run(reset-counts) failed: %v", err)
	}
	status = res.(StatusResult)
	if status.RxBytes != 0 || status.TxBytes != 0 {
		t.Errorf("expected rx/tx counts to be 0")
	}

	// 测试未连接时发送应返回明确错误
	payloadSend, _ := json.Marshal(RequestPayload{Action: ActionSend, Data: "test"})
	_, err = tool.Run(ctx, string(payloadSend))
	if err == nil {
		t.Errorf("expected error when sending without open connection")
	}
}
