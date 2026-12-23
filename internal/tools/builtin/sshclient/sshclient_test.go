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

func TestBuildSSHClientConfigAndRemotePath(t *testing.T) {
	tool := New()

	// 空主机必须拒绝
	if _, err := tool.buildSSHClientConfig(&RequestPayload{Host: "   ", Port: 22}); err == nil {
		t.Error("expected error for empty host")
	}

	// 非法端口必须拒绝
	for _, port := range []int{-1, 65536} {
		if _, err := tool.buildSSHClientConfig(&RequestPayload{Host: "127.0.0.1", Port: port}); err == nil {
			t.Errorf("expected error for invalid port %d", port)
		}
	}

	// 端口 0 自动回退 22，空用户名回退 root
	req := &RequestPayload{Host: " 127.0.0.1 ", Port: 0, Password: "secret"}
	cfg, err := tool.buildSSHClientConfig(req)
	if err != nil {
		t.Fatalf("buildSSHClientConfig valid failed: %v", err)
	}
	if req.Port != 22 || req.Host != "127.0.0.1" || cfg.User != "root" {
		t.Fatalf("unexpected normalized config: host=%q port=%d user=%q", req.Host, req.Port, cfg.User)
	}

	// 空私钥拒绝
	if _, err := tool.buildSSHClientConfig(&RequestPayload{Host: "127.0.0.1", Port: 22, AuthType: "key"}); err == nil {
		t.Error("expected error for empty privateKey")
	}

	// POSIX 路径规范化验证
	if got := normalizeRemotePath(` \var\log\syslog `); got != "/var/log/syslog" {
		t.Fatalf("normalizeRemotePath got %q, want /var/log/syslog", got)
	}
	if got := normalizeRemotePath("   "); got != "" {
		t.Fatalf("normalizeRemotePath blank got %q, want empty", got)
	}
}

func TestToolCloseReleasesResources(t *testing.T) {
	tool := New()

	uploadCancelled := false
	downloadCancelled := false
	confirmCh := make(chan bool, 1)
	tool.pendingConfirmMu.Lock()
	tool.pendingConfirms["req_close_1"] = confirmCh
	tool.pendingConfirmMu.Unlock()

	tool.mu.Lock()
	tool.uploadCancels["sess_1"] = func() { uploadCancelled = true }
	tool.downloadCancels["sess_1"] = func() { downloadCancelled = true }
	tool.sessions["sess_1"] = &SSHSession{ID: "sess_1"}
	tool.mu.Unlock()

	if err := tool.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
	if !uploadCancelled {
		t.Fatal("expected Close to cancel active upload")
	}
	if !downloadCancelled {
		t.Fatal("expected Close to cancel active download")
	}
	select {
	case approved := <-confirmCh:
		if approved {
			t.Fatal("expected pending host key confirm to resolve false on Close")
		}
	default:
		t.Fatal("expected pending host key confirm channel to unblock on Close")
	}
	tool.mu.RLock()
	closed := tool.closed
	sessCount := len(tool.sessions)
	uploadLeft := len(tool.uploadCancels)
	downloadLeft := len(tool.downloadCancels)
	tool.mu.RUnlock()
	if !closed || sessCount != 0 {
		t.Fatalf("expected tool closed with 0 sessions, got closed=%v sessions=%d", closed, sessCount)
	}
	if uploadLeft != 0 || downloadLeft != 0 {
		t.Fatalf("expected cancel maps cleared, got upload=%d download=%d", uploadLeft, downloadLeft)
	}
}

func TestCloseSessionCancelsActiveDownload(t *testing.T) {
	tool := New()
	downloadCancelled := false
	tool.mu.Lock()
	tool.downloadCancels["sess_dl"] = func() { downloadCancelled = true }
	tool.sessions["sess_dl"] = &SSHSession{ID: "sess_dl"}
	tool.mu.Unlock()

	if _, err := tool.closeSession("sess_dl"); err != nil {
		t.Fatalf("closeSession returned error: %v", err)
	}
	if !downloadCancelled {
		t.Fatal("expected closeSession to cancel active download")
	}
	tool.mu.RLock()
	_, stillThere := tool.downloadCancels["sess_dl"]
	tool.mu.RUnlock()
	if stillThere {
		t.Fatal("expected downloadCancels entry removed after closeSession")
	}
}
