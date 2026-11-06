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
