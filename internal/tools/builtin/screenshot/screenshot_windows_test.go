//go:build windows

package screenshot

import (
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"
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
		procSetCursorPos,
		procSendInput,
		procGetAsyncKeyState,
		procSetWindowPos,
		procGetWindowRect,
		procCreateCompatibleBitmap,
		procGdiplusStartup,
		procGdiplusShutdown,
		procGdipCreateFromHDC,
		procGdipDeleteGraphics,
		procGdipSetSmoothingMode,
		procGdipSetTextRenderHint,
		procGdipSetClipRectI,
		procGdipResetClip,
		procGdipCreateSolidFill,
		procGdipDeleteBrush,
		procGdipCreateFontFromLFW,
		procGdipDeleteFont,
		procGdipCreateStringFormat,
		procGdipDeleteStringFormat,
		procGdipDrawString,
		procGdipMeasureString,
		procSetWindowLongPtrW,
		procCallWindowProcW,
		procGetKeyState,
		procSetWindowTextW,
		procGetWindowTextLengthW,
		procGetWindowTextW,
		procMoveWindow,
		procSendMessageW,
		procGetFocus,
		procSetLayeredWindowAttributes,
		procCreatePopupMenu,
		procAppendMenuW,
		procTrackPopupMenu,
		procDestroyMenu,
		procSetStretchBltMode,
		procEnumWindows,
		procGetWindowThreadProcID,
		procIsWindowVisible,
		procIsIconic,
		procGetWindow,
		procGetWindowTextLenW,
		procGetCurrentPID,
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
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		hwnd = atomic.LoadUintptr(&s.hwnd)
		if hwnd != 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if hwnd == 0 {
		t.Fatalf("overlay hwnd not initialized (runErr=%v)", runErr)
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

func TestMouseInputStructSizeWindows(t *testing.T) {
	if runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64" {
		if sz := unsafe.Sizeof(winMouseInput{}); sz != 40 {
			t.Fatalf("expected 64-bit INPUT struct size 40, got %d", sz)
		}
	}
}

func TestScrollCtrlWindowLifecycleWindows(t *testing.T) {
	st := newScrollStitcher(300, 200)
	_, _, _, _ = st.AddFrame(makeSyntheticLongPage(300, 200))

	sc := &scrollCtrlSession{
		absRect:        image.Rect(40, 40, 340, 240),
		ctrlRect:       image.Rect(40, 248, 40+scrollCtrlW, 248+scrollCtrlH),
		previewRect:    image.Rect(350, 40, 350+scrollPreviewW, 300),
		previewMaxImgH: 220,
		autoMode:       true,
		stitchedW:      300,
		stitchedH:      200,
		frameCount:     1,
		statusLabel:    "自动滚动",
		stopCh:         make(chan struct{}),
	}
	sc.updatePreviewSnapshot(st)

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()

	var uiErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		uiErr = sc.runControlLoop(ctx, func(fn func()) {})
	}()

	var hwnd, phwnd uintptr
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		hwnd = atomic.LoadUintptr(&sc.ctrlHwnd)
		phwnd = atomic.LoadUintptr(&sc.previewHwnd)
		if hwnd != 0 && phwnd != 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if hwnd == 0 || phwnd == 0 {
		t.Fatalf("scroll windows not initialized: ctrl=%v preview=%v", hwnd, phwnd)
	}

	// 触发重绘 + 预览刷新 + 切换模式 + 点击完成按钮（固定坐标 {332..400, 7..35} 中心 366,21）
	sc.updateStats(300, 520, 3, "自动滚动")
	sc.updatePreviewSnapshot(st)
	procPostMessageW.Call(phwnd, wmPaint, 0, 0)
	procPostMessageW.Call(hwnd, wmPaint, 0, 0)
	sc.toggleMode()
	procPostMessageW.Call(hwnd, wmPaint, 0, 0)
	procPostMessageW.Call(hwnd, wmLButtonUp, 0, uintptr((21<<16)|366))

	<-done
	if uiErr != nil {
		t.Fatalf("runControlLoop failed: %v", uiErr)
	}
	if sc.panicErr != nil {
		t.Fatalf("scroll ctrl panic: %v", sc.panicErr)
	}
	if !sc.finished {
		t.Fatal("expected scroll ctrl finished flag to be set on finish click")
	}
}

func TestOverlayDirectEditLifecycleWindows(t *testing.T) {
	w, h := 640, 480
	bgra := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			off := (y*w + x) * 4
			bgra[off+0] = 240
			bgra[off+1] = 240
			bgra[off+2] = 240
			bgra[off+3] = 255
		}
	}
	nrgba := bgraToNRGBA(bgra, w, h)
	s := &overlaySession{
		vx:                0,
		vy:                0,
		vw:                w,
		vh:                h,
		bgra:              bgra,
		nrgba:             nrgba,
		enableOverlayEdit: true,
		activeTool:        annoSelect,
		strokeColor:       "#ef4444",
		strokeWidth:       4,
		draggingShape:     -1,
		selectedIdx:       -1,
		hoveredIdx:        -1,
		editingTextIdx:    -1,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var rect image.Rectangle
	var confirmed bool
	var runErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		rect, confirmed, runErr = s.runLoop(ctx, func(fn func()) {})
	}()

	var hwnd uintptr
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		hwnd = atomic.LoadUintptr(&s.hwnd)
		if hwnd != 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if hwnd == 0 {
		t.Fatalf("overlay hwnd not initialized (runErr=%v)", runErr)
	}

	// 1. 拉框选区 (40,40)-(440,300)，松手应进入桌面直编模式
	procPostMessageW.Call(hwnd, wmLButtonDown, 1, uintptr((40<<16)|40))
	procPostMessageW.Call(hwnd, wmMouseMove, 1, uintptr((300<<16)|440))
	procPostMessageW.Call(hwnd, wmLButtonUp, 0, uintptr((300<<16)|440))

	// 等待 editMode 激活
	waitEdit := time.Now().Add(time.Second)
	for time.Now().Before(waitEdit) && !s.editMode {
		time.Sleep(10 * time.Millisecond)
	}
	if !s.editMode {
		t.Fatal("expected editMode to become true after drag selection release")
	}

	// 2. 构建工具栏并测试点击矩形工具 + 绘制矩形 + 放一个序号标 + 点击“✓ 复制”完成
	_, items := s.buildToolbarItems()
	var rectBtnPt, stepBtnPt, copyBtnPt image.Point
	for _, it := range items {
		cx, cy := (it.rect.Min.X+it.rect.Max.X)/2, (it.rect.Min.Y+it.rect.Max.Y)/2
		switch it.id {
		case annoRect:
			rectBtnPt = image.Pt(cx, cy)
		case annoStep:
			stepBtnPt = image.Pt(cx, cy)
		case "copy":
			copyBtnPt = image.Pt(cx, cy)
		}
	}
	// 选矩形工具并画框
	procPostMessageW.Call(hwnd, wmLButtonDown, 1, uintptr((rectBtnPt.Y<<16)|rectBtnPt.X))
	procPostMessageW.Call(hwnd, wmLButtonUp, 0, uintptr((rectBtnPt.Y<<16)|rectBtnPt.X))
	procPostMessageW.Call(hwnd, wmLButtonDown, 1, uintptr((80<<16)|80))
	procPostMessageW.Call(hwnd, wmMouseMove, 1, uintptr((180<<16)|220))
	procPostMessageW.Call(hwnd, wmLButtonUp, 0, uintptr((180<<16)|220))

	// 选序号工具并单击放置
	procPostMessageW.Call(hwnd, wmLButtonDown, 1, uintptr((stepBtnPt.Y<<16)|stepBtnPt.X))
	procPostMessageW.Call(hwnd, wmLButtonUp, 0, uintptr((stepBtnPt.Y<<16)|stepBtnPt.X))
	procPostMessageW.Call(hwnd, wmLButtonDown, 1, uintptr((120<<16)|300))
	procPostMessageW.Call(hwnd, wmLButtonUp, 0, uintptr((120<<16)|300))
	procPostMessageW.Call(hwnd, wmPaint, 0, 0)

	// 点击“✓ 复制”结束编辑
	procPostMessageW.Call(hwnd, wmLButtonDown, 1, uintptr((copyBtnPt.Y<<16)|copyBtnPt.X))
	procPostMessageW.Call(hwnd, wmLButtonUp, 0, uintptr((copyBtnPt.Y<<16)|copyBtnPt.X))

	<-done
	if runErr != nil {
		t.Fatalf("runLoop failed: %v", runErr)
	}
	if !confirmed || !s.forceCopy || !s.silentAction {
		t.Fatalf("expected confirmed=true forceCopy=true silentAction=true, got confirmed=%v forceCopy=%v silentAction=%v", confirmed, s.forceCopy, s.silentAction)
	}
	if rect != image.Rect(40, 40, 440, 300) {
		t.Fatalf("unexpected final rect: %+v", rect)
	}
	if len(s.shapes) != 2 || s.shapes[0].Type != annoRect || s.shapes[1].Type != annoStep || s.shapes[1].Number != 1 {
		t.Fatalf("unexpected shapes recorded: %+v", s.shapes)
	}

	baked := s.bakeAnnotatedSelection()
	if baked == nil || baked.Bounds().Dx() != 400 || baked.Bounds().Dy() != 260 {
		t.Fatalf("unexpected baked image bounds: %+v", baked)
	}
	// 检查框边线像素是否确实被染成红色 (#ef4444 -> R=239, G=68, B=68)
	px := baked.NRGBAAt(40, 40) // 绝对坐标 (80,80) 相对 selRect(40,40) 为 (40,40)
	if px.R < 200 || px.G > 100 || px.B > 100 {
		t.Fatalf("expected baked annotation red border pixel at (40,40), got %+v", px)
	}
}

func TestOverlayAnnotationsHistoryAndResize(t *testing.T) {
	s := &overlaySession{
		vw: 500, vh: 400,
		hasSel:      true,
		selRect:     image.Rect(50, 50, 300, 250),
		editMode:    true,
		selectedIdx: -1,
		hoveredIdx:  -1,
	}
	// 增量步骤与撤销/重做/单删/实时改色
	s.pushUndoSnapshot()
	s.shapes = append(s.shapes, overlayShape{Type: annoStep, X1: 100, Y1: 100, Color: "#ef4444", Width: 4, Number: s.nextStepNumber()})
	s.pushUndoSnapshot()
	s.shapes = append(s.shapes, overlayShape{Type: annoStep, X1: 140, Y1: 140, Color: "#ef4444", Width: 4, Number: s.nextStepNumber()})
	s.selectedIdx = 0

	if s.shapes[1].Number != 2 {
		t.Fatalf("expected second step number 2, got %d", s.shapes[1].Number)
	}
	if !s.applyStyleToSelected("#3b82f6", 6) || s.shapes[0].Color != "#3b82f6" || s.shapes[0].Width != 6 {
		t.Fatalf("expected live recolor/resize, got %+v", s.shapes[0])
	}
	if !s.deleteShapeAt(0) || len(s.shapes) != 1 || s.shapes[0].Number != 2 {
		t.Fatalf("expected delete index 0 leaving step #2, got %+v", s.shapes)
	}
	if !s.undoAnnotation() || len(s.shapes) != 2 {
		t.Fatalf("expected undo restoring 2 shapes, got %+v", s.shapes)
	}
	if !s.redoAnnotation() || len(s.shapes) != 1 {
		t.Fatalf("expected redo deleting back to 1 shape, got %+v", s.shapes)
	}

	// 8 向手柄调整选区尺寸
	s.resizeOrigRect = s.selRect
	s.applyResizeHandle(handleSE, winPoint{X: 350, Y: 290})
	if s.selRect != image.Rect(50, 50, 350, 290) {
		t.Fatalf("unexpected SE resized rect: %+v", s.selRect)
	}
}

func TestPinWindowLifecycleWindows(t *testing.T) {
	img := makeSyntheticLongPage(160, 100)
	ps1, err := spawnPinWindow(img, 80, 80)
	if err != nil {
		t.Fatalf("spawnPinWindow #1 failed: %v", err)
	}
	ps2, err := spawnPinWindow(img, 260, 80)
	if err != nil {
		closeAllPinWindows()
		t.Fatalf("spawnPinWindow #2 failed: %v", err)
	}

	if activePinWindowCount() < 2 {
		closeAllPinWindows()
		t.Fatalf("expected >= 2 active pin windows, got %d", activePinWindowCount())
	}

	// 滚轮向上放大 + 重绘
	hwnd1 := atomic.LoadUintptr(&ps1.hwnd)
	procPostMessageW.Call(hwnd1, wmMouseWheel, uintptr(uint32(120)<<16), 0)
	procPostMessageW.Call(hwnd1, wmPaint, 0, 0)

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && ps1.scale <= 1.0 {
		time.Sleep(10 * time.Millisecond)
	}
	if ps1.scale <= 1.0 {
		closeAllPinWindows()
		t.Fatalf("expected wheel zoom scale > 1.0, got %.2f", ps1.scale)
	}

	// 双击关闭第一个，closeAllPinWindows 关闭其余
	procPostMessageW.Call(hwnd1, wmLButtonDblClk, 0, 0)
	waitOne := time.Now().Add(time.Second)
	for time.Now().Before(waitOne) && atomic.LoadUintptr(&ps1.hwnd) != 0 {
		time.Sleep(10 * time.Millisecond)
	}
	if atomic.LoadUintptr(&ps1.hwnd) != 0 {
		closeAllPinWindows()
		t.Fatal("expected pin window #1 to close on double click")
	}

	_ = ps2
	closeAllPinWindows()
	waitAll := time.Now().Add(time.Second)
	for time.Now().Before(waitAll) && activePinWindowCount() > 0 {
		time.Sleep(10 * time.Millisecond)
	}
	if activePinWindowCount() != 0 {
		t.Fatalf("expected 0 active pin windows after closeAllPinWindows, got %d", activePinWindowCount())
	}
}

func TestOverlayScrollButtonActionWindows(t *testing.T) {
	w, h := 620, 440
	bgra := make([]byte, w*h*4)
	s := &overlaySession{
		vx:                0,
		vy:                0,
		vw:                w,
		vh:                h,
		bgra:              bgra,
		nrgba:             bgraToNRGBA(bgra, w, h),
		enableOverlayEdit: true,
		activeTool:        annoSelect,
		strokeColor:       "#ef4444",
		strokeWidth:       4,
		draggingShape:     -1,
		selectedIdx:       -1,
		hoveredIdx:        -1,
		editingTextIdx:    -1,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var rect image.Rectangle
	var confirmed bool
	var runErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		rect, confirmed, runErr = s.runLoop(ctx, func(fn func()) {})
	}()

	var hwnd uintptr
	deadline := time.Now().Add(3 * time.Second)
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

	// 框选 300x200 区域进入直编状态
	procPostMessageW.Call(hwnd, wmLButtonDown, 1, uintptr((30<<16)|30))
	procPostMessageW.Call(hwnd, wmMouseMove, 1, uintptr((230<<16)|330))
	procPostMessageW.Call(hwnd, wmLButtonUp, 0, uintptr((230<<16)|330))

	waitEdit := time.Now().Add(time.Second)
	for time.Now().Before(waitEdit) && !s.editMode {
		time.Sleep(10 * time.Millisecond)
	}
	if !s.editMode {
		t.Fatal("expected editMode after selection")
	}

	_, items := s.buildToolbarItems()
	var scrollPt image.Point
	foundScroll := false
	for _, it := range items {
		if it.id == "scroll" {
			foundScroll = it.enabled
			scrollPt = image.Pt((it.rect.Min.X+it.rect.Max.X)/2, (it.rect.Min.Y+it.rect.Max.Y)/2)
			break
		}
	}
	if !foundScroll {
		t.Fatal("expected enabled scroll action button in floating toolbar")
	}

	// 点击“长截屏”按钮应置位 scrollAfter 并结束选区遮罩
	procPostMessageW.Call(hwnd, wmLButtonDown, 1, uintptr((scrollPt.Y<<16)|scrollPt.X))
	procPostMessageW.Call(hwnd, wmLButtonUp, 0, uintptr((scrollPt.Y<<16)|scrollPt.X))

	<-done
	if runErr != nil {
		t.Fatalf("runLoop failed: %v", runErr)
	}
	if !confirmed || !s.scrollAfter {
		t.Fatalf("expected confirmed=true scrollAfter=true, got confirmed=%v scrollAfter=%v", confirmed, s.scrollAfter)
	}
	if rect != image.Rect(30, 30, 330, 230) {
		t.Fatalf("unexpected rect: %+v", rect)
	}
}
