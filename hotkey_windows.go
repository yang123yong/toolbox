//go:build windows

package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var (
	hkKernel32             = syscall.NewLazyDLL("kernel32.dll")
	hkProcGetModuleHandleW = hkKernel32.NewProc("GetModuleHandleW")

	hkProcRegisterClassExW  = user32.NewProc("RegisterClassExW")
	hkProcUnregisterClassW  = user32.NewProc("UnregisterClassW")
	hkProcCreateWindowExW   = user32.NewProc("CreateWindowExW")
	hkProcDestroyWindow     = user32.NewProc("DestroyWindow")
	hkProcDefWindowProcW    = user32.NewProc("DefWindowProcW")
	hkProcGetMessageW       = user32.NewProc("GetMessageW")
	hkProcTranslateMessage  = user32.NewProc("TranslateMessage")
	hkProcDispatchMessageW  = user32.NewProc("DispatchMessageW")
	hkProcPostMessageW      = user32.NewProc("PostMessageW")
	hkProcPostQuitMessage   = user32.NewProc("PostQuitMessage")
	hkProcRegisterHotKey    = user32.NewProc("RegisterHotKey")
	hkProcUnregisterHotKey  = user32.NewProc("UnregisterHotKey")
)

const (
	hkModAlt      = 0x0001
	hkModNoRepeat = 0x4000
	hkVkQ         = 0x51
	hkHotkeyID    = 0x5442 // 'TB'

	hkWmDestroy = 0x0002
	hkWmClose   = 0x0010
	hkWmHotKey  = 0x0312
	hwndMessage = ^uintptr(2) // (HWND)-3, 消息专用隐藏窗口
)

type hkWndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type hkPoint struct {
	X, Y int32
}

type hkMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      hkPoint
}

type globalHotkeyListener struct {
	shortcut      string
	modifiers     uint32
	vk            uint32
	onTrigger     func()
	hwnd          uintptr
	registered    atomic.Bool
	regErr        string
	lastTriggerMs atomic.Int64
	done          chan struct{}
	stopOnce      sync.Once
}

var (
	hkMu      sync.RWMutex
	hkMap     = make(map[uintptr]*globalHotkeyListener)
	hkClsOnce sync.Once
	hkClsErr  error
	hkWndProc uintptr
)

func init() {
	hkWndProc = syscall.NewCallback(func(hwnd, msg, wparam, lparam uintptr) uintptr {
		hkMu.RLock()
		l := hkMap[hwnd]
		hkMu.RUnlock()
		if l == nil {
			ret, _, _ := hkProcDefWindowProcW.Call(hwnd, msg, wparam, lparam)
			return ret
		}
		switch uint32(msg) {
		case hkWmHotKey:
			if wparam == hkHotkeyID && l.onTrigger != nil {
				now := time.Now().UnixMilli()
				prev := l.lastTriggerMs.Load()
				if now-prev >= 300 && l.lastTriggerMs.CompareAndSwap(prev, now) {
					go l.onTrigger()
				}
			}
			return 0
		case hkWmClose:
			hkProcUnregisterHotKey.Call(hwnd, hkHotkeyID)
			hkProcDestroyWindow.Call(hwnd)
			return 0
		case hkWmDestroy:
			hkProcUnregisterHotKey.Call(hwnd, hkHotkeyID)
			hkProcPostQuitMessage.Call(0)
			return 0
		}
		ret, _, _ := hkProcDefWindowProcW.Call(hwnd, msg, wparam, lparam)
		return ret
	})
}

func ensureHotkeyWindowClass(hInst uintptr) error {
	hkClsOnce.Do(func() {
		clsName, _ := syscall.UTF16PtrFromString("ToolboxGlobalHotkeyMsgWnd")
		wc := hkWndClassExW{
			CbSize:        uint32(unsafe.Sizeof(hkWndClassExW{})),
			LpfnWndProc:   hkWndProc,
			HInstance:     hInst,
			LpszClassName: clsName,
		}
		atom, _, regErr := hkProcRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		if atom == 0 && regErr != syscall.Errno(1410) {
			hkClsErr = fmt.Errorf("注册热键消息窗口类失败: %w", regErr)
		}
	})
	return hkClsErr
}

func startGlobalScreenshotHotkey(onTrigger func()) *globalHotkeyListener {
	return startGlobalHotkeyWithCombo("Alt+Q", hkModAlt|hkModNoRepeat, hkVkQ, onTrigger)
}

func startGlobalHotkeyWithCombo(shortcut string, modifiers, vk uint32, onTrigger func()) *globalHotkeyListener {
	l := &globalHotkeyListener{
		shortcut:  shortcut,
		modifiers: modifiers,
		vk:        vk,
		onTrigger: onTrigger,
		done:      make(chan struct{}),
	}
	ready := make(chan struct{})
	go l.run(ready)
	<-ready
	return l
}

func (l *globalHotkeyListener) run(ready chan<- struct{}) {
	defer close(l.done)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInst, _, _ := hkProcGetModuleHandleW.Call(0)
	if err := ensureHotkeyWindowClass(hInst); err != nil {
		l.regErr = err.Error()
		close(ready)
		return
	}

	clsName, _ := syscall.UTF16PtrFromString("ToolboxGlobalHotkeyMsgWnd")
	title, _ := syscall.UTF16PtrFromString("Toolbox Hotkey Listener")
	hwnd, _, err := hkProcCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(clsName)),
		uintptr(unsafe.Pointer(title)),
		0,
		0, 0, 0, 0,
		hwndMessage, 0, hInst, 0,
	)
	if hwnd == 0 {
		l.regErr = fmt.Sprintf("创建热键消息窗口失败: %v", err)
		close(ready)
		return
	}

	hkMu.Lock()
	hkMap[hwnd] = l
	hkMu.Unlock()
	atomic.StoreUintptr(&l.hwnd, hwnd)

	defer func() {
		hkMu.Lock()
		delete(hkMap, hwnd)
		hkMu.Unlock()
		atomic.StoreUintptr(&l.hwnd, 0)
	}()

	ret, _, regErr := hkProcRegisterHotKey.Call(hwnd, hkHotkeyID, uintptr(l.modifiers), uintptr(l.vk))
	if ret == 0 {
		l.regErr = fmt.Sprintf("热键 %s 注册失败（可能已被其他软件占用）: %v", l.shortcut, regErr)
		hkProcDestroyWindow.Call(hwnd)
		close(ready)
		return
	}
	l.registered.Store(true)
	close(ready)

	var m hkMsg
	for {
		r, _, _ := hkProcGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		hkProcTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		hkProcDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	l.registered.Store(false)
}

func (l *globalHotkeyListener) Status() map[string]any {
	if l == nil {
		return map[string]any{
			"shortcut":   "Alt+Q",
			"registered": false,
			"error":      "",
		}
	}
	return map[string]any{
		"shortcut":   l.shortcut,
		"registered": l.registered.Load(),
		"error":      l.regErr,
	}
}

func (l *globalHotkeyListener) Close() {
	if l == nil {
		return
	}
	l.stopOnce.Do(func() {
		if hwnd := atomic.LoadUintptr(&l.hwnd); hwnd != 0 {
			hkProcPostMessageW.Call(hwnd, hkWmClose, 0, 0)
		}
		<-l.done
	})
}
