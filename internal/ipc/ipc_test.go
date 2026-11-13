package ipc

import (
	"sync"
	"testing"
	"time"
)

func TestTryForwardOrListen(t *testing.T) {
	tool := "test-tool"
	var received []ForwardPayload
	var mu sync.Mutex

	onReceive := func(p ForwardPayload) {
		mu.Lock()
		defer mu.Unlock()
		received = append(received, p)
	}

	// 1. 第一个实例成为主实例
	inst1, forwarded1, err := TryForwardOrListen(tool, "compress", "file1.txt", onReceive)
	if err != nil {
		t.Fatalf("inst1 failed: %v", err)
	}
	if forwarded1 {
		t.Fatal("inst1 should not be forwarded, should become primary")
	}
	if inst1 == nil {
		t.Fatal("inst1 should not be nil")
	}
	defer inst1.Close()

	// 2. 第二个实例尝试启动，应该成功转发并返回 forwarded = true
	inst2, forwarded2, err := TryForwardOrListen(tool, "compress", "file2.txt", nil)
	if err != nil {
		t.Fatalf("inst2 failed: %v", err)
	}
	if !forwarded2 {
		t.Fatal("inst2 should be forwarded to primary")
	}
	if inst2 != nil {
		t.Fatal("inst2 should be nil")
	}

	// 3. 第三个实例尝试启动
	_, forwarded3, err := TryForwardOrListen(tool, "compress", "file3.txt", nil)
	if err != nil {
		t.Fatalf("inst3 failed: %v", err)
	}
	if !forwarded3 {
		t.Fatal("inst3 should be forwarded to primary")
	}

	// 等待接收协程完成
	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if len(received) != 2 {
		t.Fatalf("expected 2 received payloads, got %d", len(received))
	}
	if received[0].File != "file2.txt" || received[1].File != "file3.txt" {
		t.Fatalf("unexpected received payloads: %+v", received)
	}
}
