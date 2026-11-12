package sshclient

import (
	"context"
	"testing"
)

func TestToolInfo(t *testing.T) {
	tool := New()
	info := tool.Info()

	if info.ID != ToolID {
		t.Errorf("expected ToolID %s, got %s", ToolID, info.ID)
	}
	if info.Name == "" {
		t.Error("expected non-empty Name")
	}
}

func TestToolRunInvalidPayload(t *testing.T) {
	tool := New()
	ctx := context.Background()

	_, err := tool.Run(ctx, "invalid json")
	if err == nil {
		t.Error("expected error for invalid json payload")
	}
}

func TestToolRunUnknownAction(t *testing.T) {
	tool := New()
	ctx := context.Background()

	_, err := tool.Run(ctx, `{"action": "unknown_action_xyz"}`)
	if err == nil {
		t.Error("expected error for unknown action")
	}
}

func TestToolConfirmHostKey(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 1. 无效/不存在的请求 ID
	res, err := tool.Run(ctx, `{"action": "confirm_host_key", "requestId": "invalid_id", "trust": true}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	resMap, ok := res.(map[string]any)
	if !ok || resMap["ok"] != false {
		t.Errorf("expected ok: false for nonexistent request ID, got: %v", res)
	}

	// 2. 正常响应挂起的请求
	ch := make(chan bool, 1)
	tool.pendingConfirmMu.Lock()
	tool.pendingConfirms["test_req_1"] = ch
	tool.pendingConfirmMu.Unlock()

	res, err = tool.Run(ctx, `{"action": "confirm_host_key", "requestId": "test_req_1", "trust": true}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	resMap = res.(map[string]any)
	if resMap["ok"] != true {
		t.Errorf("expected ok: true, got: %v", res)
	}
	select {
	case approved := <-ch:
		if !approved {
			t.Error("expected approved: true")
		}
	default:
		t.Error("expected value sent to channel")
	}
}
