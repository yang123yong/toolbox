//go:build windows

package screenshot

import (
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func TestWin32ProcsFindWindows(t *testing.T) {
	procs := []*syscall.LazyProc{
		procGetSystemMetrics,
		procGetDC,
		procReleaseDC,
		procEnumDisplayMonitors,
		procGetMonitorInfoW,
		procOpenClipboard,
		procCloseClipboard,
		procEmptyClipboard,
		procSetClipboardData,
		procSetProcessDpiAwareContext,
		procCreateCompatibleDC,
		procDeleteDC,
		procSelectObject,
		procDeleteObject,
		procBitBlt,
		procCreateDIBSection,
		procCreatePen,
		procGetStockObject,
		procRectangle,
		procCreateFontW,
		procSetBkMode,
		procSetBkColor,
		procSetTextColor,
		procCreateSolidBrush,
		procFillRect,
		procStretchBlt,
		procMoveToEx,
		procLineTo,
		procDrawTextW,
		procGlobalAlloc,
		procGlobalLock,
		procGlobalUnlock,
		procRegisterClassExW,
		procUnregisterClassW,
		procCreateWindowExW,
		procDestroyWindow,
		procDefWindowProcW,
		procGetMessageW,
		procTranslateMessage,
		procDispatchMessageW,
		procPostQuitMessage,
		procPostMessageW,
		procInvalidateRect,
		procBeginPaint,
		procEndPaint,
		procLoadCursorW,
		procSetCursor,
		procSetCapture,
		procReleaseCapture,
		procGetCursorPos,
		procSetForegroundWin,
		procSetFocus,
		procShowWindow,
		procUpdateWindow,
		procGetModuleHandleW,
	}
	for _, p := range procs {
		if err := p.Find(); err != nil {
			t.Fatalf("LazyProc %s failed to resolve: %v", p.Name, err)
		}
	}
}

func TestBuildClipboardDIB(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	// top-left pixel (0,0) = Red, bottom-left pixel (0,1) = Blue
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
	img.SetNRGBA(0, 1, color.NRGBA{R: 0, G: 0, B: 255, A: 255})

	dib, err := buildClipboardDIB(img)
	if err != nil {
		t.Fatalf("buildClipboardDIB failed: %v", err)
	}
	if len(dib) != 40+2*2*4 {
		t.Fatalf("unexpected DIB size: %d", len(dib))
	}
	if binary.LittleEndian.Uint32(dib[0:4]) != 40 {
		t.Fatal("invalid BITMAPINFOHEADER size")
	}
	if int32(binary.LittleEndian.Uint32(dib[8:12])) != 2 {
		t.Fatal("expected bottom-up height 2")
	}
	// bottom-up row 0 corresponds to y=1 (Blue in BGRA: B=255, G=0, R=0)
	if dib[40] != 255 || dib[42] != 0 {
		t.Fatalf("unexpected bottom row pixel BGRA: %v", dib[40:44])
	}
}

func TestOverlayLifecycleWindows(t *testing.T) {
	// 用合成像素测 runLoop（窗口注册、Show/UpdateWindow 首帧 WM_PAINT、拖拽选区与确认退出）
	w, h := 320, 200
	bgra := make([]byte, w*h*4)
	nrgba := image.NewNRGBA(image.Rect(0, 0, w, h))
	s := &overlaySession{
		vx: 0, vy: 0, vw: w, vh: h,
		bgra:        bgra,
		nrgba:       nrgba,
		autoConfirm: true,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var rect image.Rectangle
	var confirmed bool
	var runErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		rect, confirmed, runErr = s.runLoop(ctx, func(fn func()) {})
	}()

	// 等待窗口创建完毕后投递拖拽与释放事件，完整覆盖 WM_LBUTTONDOWN / WM_MOUSEMOVE / WM_LBUTTONUP / WM_PAINT / drawBadge / drawLoupe
	var hwnd uintptr
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		hwnd = atomic.LoadUintptr(&s.hwnd)
		if hwnd != 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if hwnd == 0 {
		t.Fatalf("overlay hwnd not initialized")
	}
	lpStart := uintptr((20 << 16) | 20)
	lpMid := uintptr((120 << 16) | 150)
	procPostMessageW.Call(hwnd, wmLButtonDown, 1, lpStart)
	procPostMessageW.Call(hwnd, wmMouseMove, 1, lpMid)
	procPostMessageW.Call(hwnd, wmPaint, 0, 0)
	procPostMessageW.Call(hwnd, wmLButtonUp, 0, lpMid)

	<-done
	t.Logf("runLoop -> rect=%+v confirmed=%v err=%v", rect, confirmed, runErr)
	if runErr != nil {
		t.Fatalf("runLoop failed: %v", runErr)
	}
	if !confirmed || rect != image.Rect(20, 20, 150, 120) {
		t.Fatalf("expected confirmed rect (20,20)-(150,120), got confirmed=%v rect=%+v", confirmed, rect)
	}
}
