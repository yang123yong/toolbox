// Package serialdebugger serialdebugger_test.go: 串口调试工具内置自动化单测。
package serialdebugger

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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
	if info.Order != 10 {
		t.Errorf("expected Order 10, got %d", info.Order)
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

func TestSerialDebugger_ParseHexFrameAndModeValidation(t *testing.T) {
	// 合法 HEX 格式：支持空格、换行、制表符、逗号、分号和 0x 前缀
	got, err := parseHexFrame("0x01, 0x03\t00;0A\r\nFF")
	if err != nil {
		t.Fatalf("parseHexFrame valid failed: %v", err)
	}
	want := []byte{0x01, 0x03, 0x00, 0x0A, 0xFF}
	if !bytes.Equal(got, want) {
		t.Fatalf("parseHexFrame = %X, want %X", got, want)
	}

	// 空内容、奇数长度、非法字符应返回明确错误，不能静默补 0
	for _, invalid := range []string{"   ", "A", "01 3", "01 ZZ"} {
		if _, err := parseHexFrame(invalid); err == nil {
			t.Errorf("expected parseHexFrame(%q) to fail", invalid)
		}
	}

	// 串口参数边界校验
	invalidReqs := []RequestPayload{
		{Action: ActionOpen, Port: ""},
		{Action: ActionOpen, Port: "COM1", BaudRate: -9600},
		{Action: ActionOpen, Port: "COM1", DataBits: 9},
		{Action: ActionOpen, Port: "COM1", StopBits: 3},
		{Action: ActionOpen, Port: "COM1", Parity: "invalid"},
	}
	for _, req := range invalidReqs {
		if _, _, _, err := parsePortMode(req); err == nil {
			t.Errorf("expected parsePortMode(%+v) to fail", req)
		}
	}
}

func TestSerialDebugger_AppendLogRingBuffer(t *testing.T) {
	tool := New()
	tool.mu.Lock()
	for i := 1; i <= maxSerialLogs+5; i++ {
		tool.appendLogLocked("rx", "COM3", "text", fmt.Sprintf("msg-%d", i), []byte{byte(i)})
	}
	count := len(tool.logs)
	firstText := tool.logs[0].Text
	lastText := tool.logs[count-1].Text
	lastFmt := tool.logs[count-1].Format
	tool.mu.Unlock()

	if count != maxSerialLogs {
		t.Fatalf("expected logs len %d, got %d", maxSerialLogs, count)
	}
	if firstText != "msg-6" || lastText != fmt.Sprintf("msg-%d", maxSerialLogs+5) {
		t.Fatalf("unexpected ring buffer range: first=%q last=%q", firstText, lastText)
	}
	if lastFmt != "text" {
		t.Fatalf("expected Format 'text', got %q", lastFmt)
	}
}

func TestSerialDebugger_CloseIdempotent(t *testing.T) {
	tool := New()
	if err := tool.Close(); err != nil {
		t.Fatalf("Close() when disconnected should succeed, got %v", err)
	}
	res, err := tool.Run(context.Background(), `{"action":"close"}`)
	if err != nil {
		t.Fatalf("ActionClose when disconnected failed: %v", err)
	}
	if res.(StatusResult).Connected {
		t.Fatal("expected connected=false after close")
	}
}
