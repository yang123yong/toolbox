//go:build windows

package main

import (
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func TestHotkeyProcsFindWindows(t *testing.T) {
	procs := []*syscall.LazyProc{
		hkProcGetModuleHandleW,
		hkProcRegisterClassExW,
		hkProcUnregisterClassW,
		hkProcCreateWindowExW,
		hkProcDestroyWindow,
		hkProcDefWindowProcW,
		hkProcGetMessageW,
		hkProcTranslateMessage,
		hkProcDispatchMessageW,
		hkProcPostMessageW,
		hkProcPostQuitMessage,
		hkProcRegisterHotKey,
		hkProcUnregisterHotKey,
	}
	for _, p := range procs {
		if err := p.Find(); err != nil {
			t.Fatalf("LazyProc %s failed to resolve: %v", p.Name, err)
		}
	}
}

func TestGlobalHotkeyListenerLifecycleWindows(t *testing.T) {
	var triggered atomic.Int32
	// 使用 Ctrl+Shift+Alt+F12 等生僻组合测试生命周期，避免与本机已打开的旧客户端 Alt+Q 冲突
	const (
		modControl = 0x0002
		modShift   = 0x0004
		vkF12      = 0x7B
	)
	l := startGlobalHotkeyWithCombo("Ctrl+Shift+Alt+F12", hkModAlt|modControl|modShift|hkModNoRepeat, vkF12, func() {
		triggered.Add(1)
	})
	defer l.Close()

	st := l.Status()
	if reg, _ := st["registered"].(bool); !reg {
		t.Fatalf("expected hotkey registered cleanly, status=%+v", st)
	}

	hwnd := atomic.LoadUintptr(&l.hwnd)
	if hwnd == 0 {
		t.Fatal("expected valid hotkey message-only hwnd")
	}

	// 投递两次紧邻的 WM_HOTKEY 应被 300ms 防抖合为 1 次
	hkProcPostMessageW.Call(hwnd, hkWmHotKey, hkHotkeyID, 0)
	hkProcPostMessageW.Call(hwnd, hkWmHotKey, hkHotkeyID, 0)

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && triggered.Load() < 1 {
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(60 * time.Millisecond)
	if got := triggered.Load(); got != 1 {
		t.Fatalf("expected debounced hotkey trigger count 1, got %d", got)
	}

	l.Close()
	if reg, _ := l.Status()["registered"].(bool); reg {
		t.Fatal("expected registered=false after Close()")
	}
}
