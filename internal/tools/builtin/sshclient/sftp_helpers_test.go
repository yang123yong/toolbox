package sshclient

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestSFTPHelpers(t *testing.T) {
	if isBinaryData([]byte("hello world")) {
		t.Fatal("纯文本不应判定为二进制")
	}
	if !isBinaryData([]byte{'a', 0, 'b'}) {
		t.Fatal("包含 NUL 字节应判定为二进制")
	}
	// 仅检查前 512 字节，尾部 NUL 不参与判定
	lateNul := append(bytes.Repeat([]byte("a"), 600), 0)
	if isBinaryData(lateNul) {
		t.Fatal("512 字节之后的 NUL 不应影响判定")
	}
	if got := stringsToLower("AbC.Go"); got != "abc.go" {
		t.Fatalf("stringsToLower 异常：%q", got)
	}
	if got := normalizeRemotePath(" /tmp//a/../b "); got != "/tmp/b" {
		t.Fatalf("normalizeRemotePath 异常：%q", got)
	}
}

func TestSFTPOperationsWithoutSession(t *testing.T) {
	tool := New()
	ctx := context.Background()

	checks := []struct {
		name string
		fn   func() error
	}{
		{"sftpList", func() error { _, err := tool.sftpList("missing", "/"); return err }},
		{"sftpRead", func() error { _, err := tool.sftpRead("missing", "/a.txt", 0); return err }},
		{"sftpWrite", func() error { _, err := tool.sftpWrite("missing", "/a.txt", "x", false); return err }},
		{"sftpMkdir", func() error { _, err := tool.sftpMkdir("missing", "/a"); return err }},
		{"sftpRemove", func() error { _, err := tool.sftpRemove("missing", "/a", false); return err }},
		{"sftpRename", func() error { _, err := tool.sftpRename("missing", "/a", "/b"); return err }},
		{"sftpDownload", func() error { _, err := tool.sftpDownload("missing", "/a"); return err }},
		{"sftpUpload", func() error { _, err := tool.sftpUpload("missing", "/a", "x", false); return err }},
		{"sftpUploadDir", func() error { _, err := tool.sftpUploadDir(ctx, "missing", "/tmp"); return err }},
		{"sftpUploadFiles", func() error { _, err := tool.sftpUploadFiles(ctx, "missing", "/tmp"); return err }},
		{"writeInput", func() error { _, err := tool.writeInput("missing", "ls\n"); return err }},
		{"resizePTY", func() error { _, err := tool.resizePTY("missing", 100, 30); return err }},
		{"getSysMonitor", func() error { _, err := tool.getSysMonitor("missing"); return err }},
	}
	for _, c := range checks {
		if err := c.fn(); err == nil {
			t.Fatalf("%s 在会话不存在时应报错", c.name)
		}
	}

	if _, err := tool.sftpUploadDir(nil, "missing", "/tmp"); err == nil {
		t.Fatal("sftpUploadDir 空上下文应报错")
	}
	if _, err := tool.sftpUploadFiles(nil, "missing", "/tmp"); err == nil {
		t.Fatal("sftpUploadFiles 空上下文应报错")
	}

	res, err := tool.resizePTY("missing", 10, 2)
	if err != nil {
		t.Fatalf("过小尺寸应被忽略而非报错: %v", err)
	}
	if res["ignored"] != true {
		t.Fatalf("过小尺寸返回值异常: %#v", res)
	}

	res, err = tool.closeSession("missing")
	if err != nil {
		t.Fatalf("关闭不存在会话不应报错: %v", err)
	}
	if res["success"] != true {
		t.Fatalf("关闭不存在会话返回值异常: %#v", res)
	}

	if _, err := tool.sftpCancelUpload("missing"); err != nil {
		t.Fatalf("取消不存在上传不应报错: %v", err)
	}

	// 已关闭会话与客户端为空会话的监控错误路径
	tool.mu.Lock()
	tool.sessions["closed"] = &SSHSession{ID: "closed", isClosed: true}
	tool.sessions["nil-client"] = &SSHSession{ID: "nil-client"}
	tool.mu.Unlock()
	if _, err := tool.sftpList("closed", "/"); err == nil {
		t.Fatal("已关闭会话 SFTP 应报错")
	}
	if _, err := tool.getSysMonitor("closed"); err == nil {
		t.Fatal("已关闭会话监控应报错")
	}
	if _, err := tool.getSysMonitor("nil-client"); err == nil {
		t.Fatal("无客户端会话监控应报错")
	}

	busy := &SSHSession{ID: "busy"}
	busy.monitorMu.Lock()
	tool.mu.Lock()
	tool.sessions["busy"] = busy
	tool.mu.Unlock()
	if _, err := tool.getSysMonitor("busy"); err == nil {
		t.Fatal("监控采集进行中时应跳过并报错")
	}
	busy.monitorMu.Unlock()
}

func TestBuildSSHClientConfigKeyAuth(t *testing.T) {
	tool := New()

	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("生成测试密钥失败: %v", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatalf("序列化私钥失败: %v", err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	if pemBytes == nil {
		t.Fatal("私钥 PEM 编码失败")
	}

	cfg, err := tool.buildSSHClientConfig(&RequestPayload{
		Host:       "127.0.0.1",
		Port:       2222,
		Username:   "deploy",
		AuthType:   "key",
		PrivateKey: string(pemBytes),
	})
	if err != nil {
		t.Fatalf("内联私钥配置构建失败: %v", err)
	}
	if cfg.User != "deploy" || len(cfg.Auth) != 1 || cfg.HostKeyCallback == nil {
		t.Fatalf("配置内容异常: %+v", cfg)
	}

	keyPath := filepath.Join(t.TempDir(), "id_ed25519")
	if err := os.WriteFile(keyPath, pemBytes, 0600); err != nil {
		t.Fatalf("写入临时私钥失败: %v", err)
	}
	if _, err := tool.buildSSHClientConfig(&RequestPayload{
		Host:       "127.0.0.1",
		Port:       22,
		AuthType:   "key",
		PrivateKey: keyPath,
	}); err != nil {
		t.Fatalf("从文件读取私钥失败: %v", err)
	}

	if _, err := tool.buildSSHClientConfig(&RequestPayload{
		Host:       "127.0.0.1",
		Port:       22,
		AuthType:   "key",
		PrivateKey: "not-a-key",
	}); err == nil {
		t.Fatal("非法私钥应报错")
	}
}

func TestTestConnectionAndConnectSessionErrors(t *testing.T) {
	tool := New()

	if _, err := tool.testConnection(&RequestPayload{Host: " ", Port: 22}); err == nil {
		t.Fatal("testConnection 空主机应报错")
	}
	if _, err := tool.connectSession(context.Background(), &RequestPayload{Host: " ", Port: 22}); err == nil {
		t.Fatal("connectSession 空主机应报错")
	}

	// 取一个刚释放的本地端口，确保 TCP 连接快速失败
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("获取空闲端口失败: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	if _, err := tool.testConnection(&RequestPayload{Host: "127.0.0.1", Port: port}); err == nil {
		t.Fatal("连接关闭端口应返回 TCP 错误")
	}
	if _, err := tool.connectSession(context.Background(), &RequestPayload{Host: "127.0.0.1", Port: port}); err == nil {
		t.Fatal("connectSession 连接关闭端口应报错")
	}
}

func TestRunDispatchErrors(t *testing.T) {
	tool := New()
	ctx := context.Background()

	if _, err := tool.Run(ctx, "{bad"); err == nil {
		t.Fatal("非法 JSON 应报错")
	}
	if _, err := tool.Run(ctx, `{"action":"unknown"}`); err == nil {
		t.Fatal("未知 action 应报错")
	}
	if _, err := tool.Run(ctx, `{"action":"close_session","sessionId":"missing"}`); err != nil {
		t.Fatalf("关闭不存在会话不应报错: %v", err)
	}
}
