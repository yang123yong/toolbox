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
