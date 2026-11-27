//go:build windows

package screenshot

import (
	"context"
	"fmt"
	"image"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	wsExTransparent = 0x00000020
	wsExNoActivate  = 0x08000000
	swShowNoAct     = 4

	wmMouseActivate = 0x0021
	maNoActivate    = 3
	wmAppRefresh    = 0x8001

	inputMouse            = 0
	mouseEventfWheel      = 0x0800
	wdaExcludeFromCapture = 0x00000011

	scrollCtrlW = 478
	scrollCtrlH = 42

	scrollPreviewW      = 144
	scrollPreviewPad    = 6
	scrollPreviewInnerW = scrollPreviewW - scrollPreviewPad*2
	scrollPreviewHdrH   = 22
	swpNoSize           = 0x0001
	swpNoMove           = 0x0002
	swpNoZOrder         = 0x0004
	swpNoActivate       = 0x0010
)

// winMouseInput 对应 Win32 INPUT (INPUT_MOUSE) 在 64 位 Windows 上的精确 40 字节布局
type winMouseInput struct {
	Type uint32
	_    uint32
	Mi   struct {
		Dx          int32
		Dy          int32
		MouseData   uint32
		DwFlags     uint32
		Time        uint32
		_           uint32
		DwExtraInfo uintptr
	}
}

type scrollCtrlSession struct {
	absRect        image.Rectangle
	ctrlRect       image.Rectangle
	previewRect    image.Rectangle
	previewMaxImgH int
	ctrlHwnd       uintptr
	previewHwnd    uintptr
	borders        [4]uintptr
	fontUI         uintptr
	penBorder      uintptr

	mu          sync.Mutex
	autoMode    bool
	finished    bool
	cancelled   bool
	stitchedW   int
	stitchedH   int
	frameCount  int
	reachedEnd  bool
	statusLabel string

	previewMu     sync.Mutex
	previewBGRA   []byte
	previewImgW   int
	previewImgH   int
	previewFullH  int
	previewPinTop bool
	previewTotalH int

	btnModeRect   winRect
	btnFinishRect winRect
	btnCancelRect winRect

	stopCh   chan struct{}
	stopOnce sync.Once
	panicErr error
}

var (
	activeScrollMu    sync.Mutex
	activeScroll      *scrollCtrlSession
	scrollCtrlProc    uintptr
	scrollPreviewProc uintptr
)

func init() {
	scrollCtrlProc = syscall.NewCallback(func(hwnd, msg, wparam, lparam uintptr) uintptr {
		activeScrollMu.Lock()
		sc := activeScroll
		activeScrollMu.Unlock()
		if sc == nil {
			ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wparam, lparam)
			return ret
		}
		defer func() {
			if r := recover(); r != nil {
				sc.panicErr = fmt.Errorf("长截屏控制栏异常: %v", r)
				sc.signalCancel()
				procDestroyWindow.Call(hwnd)
			}
		}()
		return sc.handleMessage(hwnd, uint32(msg), wparam, lparam)
	})

	scrollPreviewProc = syscall.NewCallback(func(hwnd, msg, wparam, lparam uintptr) uintptr {
		activeScrollMu.Lock()
		sc := activeScroll
		activeScrollMu.Unlock()
		if sc == nil {
			ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wparam, lparam)
			return ret
		}
		defer func() {
			if r := recover(); r != nil {
				sc.panicErr = fmt.Errorf("长截屏预览窗异常: %v", r)
			}
		}()
		return sc.handlePreviewMessage(hwnd, uint32(msg), wparam, lparam)
	})
}

func (sc *scrollCtrlSession) signalFinish() {
	sc.mu.Lock()
	if !sc.cancelled {
		sc.finished = true
	}
	sc.mu.Unlock()
	sc.stopOnce.Do(func() { close(sc.stopCh) })
}

func (sc *scrollCtrlSession) signalCancel() {
	sc.mu.Lock()
	sc.cancelled = true
	sc.finished = false
	sc.mu.Unlock()
	sc.stopOnce.Do(func() { close(sc.stopCh) })
}

func (sc *scrollCtrlSession) toggleMode() {
	sc.mu.Lock()
	sc.autoMode = !sc.autoMode
	if sc.autoMode {
		sc.reachedEnd = false
		sc.statusLabel = "自动滚动"
	} else {
		sc.statusLabel = "手动滚轮"
	}
	sc.mu.Unlock()
	if hwnd := atomic.LoadUintptr(&sc.ctrlHwnd); hwnd != 0 {
		procPostMessageW.Call(hwnd, wmAppRefresh, 0, 0)
	}
}

func (sc *scrollCtrlSession) updateStats(w, h, frames int, label string) {
	sc.mu.Lock()
	sc.stitchedW = w
	sc.stitchedH = h
	sc.frameCount = frames
	if label != "" {
		sc.statusLabel = label
	}
	sc.mu.Unlock()
	if hwnd := atomic.LoadUintptr(&sc.ctrlHwnd); hwnd != 0 {
		procPostMessageW.Call(hwnd, wmAppRefresh, 0, 0)
	}
}

func (sc *scrollCtrlSession) updatePreviewSnapshot(stitcher *scrollStitcher) {
	if stitcher == nil || sc.previewMaxImgH <= 0 {
		return
	}
	bgra, pw, ph, fullScaledH, pinTop := stitcher.RenderPreviewBGRA(scrollPreviewInnerW, sc.previewMaxImgH)
	if len(bgra) == 0 || pw <= 0 || ph <= 0 {
		return
	}
	sc.previewMu.Lock()
	sc.previewBGRA = bgra
	sc.previewImgW = pw
	sc.previewImgH = ph
	sc.previewFullH = fullScaledH
	sc.previewPinTop = pinTop
	sc.previewTotalH = stitcher.totalHeight
	sc.previewMu.Unlock()

	if hwnd := atomic.LoadUintptr(&sc.previewHwnd); hwnd != 0 {
		procPostMessageW.Call(hwnd, wmAppRefresh, 0, 0)
	}
}

func computePreviewBounds(absRect image.Rectangle, vx, vy, vw, vh int) (rect image.Rectangle, maxImgH int) {
	maxImgH = clampInt(maxInt(absRect.Dy(), 260), 200, minInt(480, maxInt(220, vh-90)))
	maxCardH := scrollPreviewHdrH + maxImgH + scrollPreviewPad

	px := absRect.Max.X + 10
	if px+scrollPreviewW > vx+vw-6 {
		leftX := absRect.Min.X - scrollPreviewW - 10
		if leftX >= vx+6 {
			px = leftX
		} else {
			px = vx + vw - scrollPreviewW - 10
		}
	}
	py := clampInt(absRect.Min.Y, vy+8, maxInt(vy+8, vy+vh-maxCardH-8))
	return image.Rect(px, py, px+scrollPreviewW, py+maxCardH), maxImgH
}

func computeCtrlBarBounds(absRect image.Rectangle, vx, vy, vw, vh int) image.Rectangle {
	cx := absRect.Min.X + (absRect.Dx()-scrollCtrlW)/2
	cx = clampInt(cx, vx+8, vx+vw-scrollCtrlW-8)

	// 优先放在选区正下方（不遮挡捕获区）
	cy := absRect.Max.Y + 8
	if cy+scrollCtrlH > vy+vh-8 {
		// 下方空间不足则放在选区正上方
		aboveY := absRect.Min.Y - scrollCtrlH - 8
		if aboveY >= vy+8 {
			cy = aboveY
		} else {
			// 全屏或贴边选区放在视口底部偏中（同时配合 WDA_EXCLUDEFROMCAPTURE 避免入镜）
			cy = vy + vh - scrollCtrlH - 16
		}
	}
	return image.Rect(cx, cy, cx+scrollCtrlW, cy+scrollCtrlH)
}

func captureScrollWithOverlay(ctx context.Context, setCancel func(func()), scrollMode string) (*CaptureResult, error) {
	// 1. 先让用户使用冻结选区框选滚动目标区域（松手即确定选区）
	absRect, firstCrop, cancelled, err := selectRegionWithOverlay(ctx, setCancel, true, "· 松手开始长截屏 ")
	if err != nil {
		return nil, err
	}
	if cancelled || firstCrop == nil {
		return &CaptureResult{Cancelled: true}, nil
	}
	return captureScrollForRegion(ctx, setCancel, absRect, firstCrop, scrollMode)
}

func captureScrollForRegion(ctx context.Context, setCancel func(func()), absRect image.Rectangle, firstCrop *image.NRGBA, scrollMode string) (*CaptureResult, error) {
	if absRect.Dx() < 24 || absRect.Dy() < 24 {
		return &CaptureResult{Cancelled: true}, nil
	}

	// 等冻结遮罩完全退出、底层窗口重绘
	time.Sleep(200 * time.Millisecond)

	overlayRunMu.Lock()
	defer overlayRunMu.Unlock()

	vx, vy, vw, vh := getVirtualScreenBounds()
	ctrlBounds := computeCtrlBarBounds(absRect, vx, vy, vw, vh)
	previewBounds, previewMaxImgH := computePreviewBounds(absRect, vx, vy, vw, vh)
	startAuto := scrollMode == "auto"

	sc := &scrollCtrlSession{
		absRect:        absRect,
		ctrlRect:       ctrlBounds,
		previewRect:    previewBounds,
		previewMaxImgH: previewMaxImgH,
		autoMode:       startAuto,
		stitchedW:      absRect.Dx(),
		stitchedH:      absRect.Dy(),
		frameCount:     1,
		statusLabel:    map[bool]string{true: "自动滚动", false: "手动滚轮"}[startAuto],
		stopCh:         make(chan struct{}),
	}

	stitcher := newScrollStitcher(absRect.Dx(), absRect.Dy())
	// 重新抓一帧活桌面作为基准首帧（保证与后续滚轮采集的渲染状态完全一致）
	if _, live0, capErr := captureRectBGRA(absRect.Min.X, absRect.Min.Y, absRect.Dx(), absRect.Dy()); capErr == nil {
		_, _, _, _ = stitcher.AddFrame(live0)
	} else {
		_, _, _, _ = stitcher.AddFrame(firstCrop)
	}
	sc.updatePreviewSnapshot(stitcher)

	var uiErr error
	uiDone := make(chan struct{})
	go func() {
		defer close(uiDone)
		defer func() {
			if r := recover(); r != nil {
				uiErr = fmt.Errorf("长截屏控制栏渲染异常: %v", r)
				sc.signalCancel()
			}
		}()
		uiErr = sc.runControlLoop(ctx, setCancel)
	}()

	// 启动采集与滚轮协程
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		defer func() {
			if r := recover(); r != nil {
				sc.panicErr = fmt.Errorf("长截屏拼接异常: %v", r)
				sc.signalCancel()
			}
		}()
		sc.runScrollCaptureWorker(ctx, stitcher)
		if hwnd := atomic.LoadUintptr(&sc.ctrlHwnd); hwnd != 0 {
			procPostMessageW.Call(hwnd, wmClose, 0, 0)
		}
	}()

	<-workerDone
	<-uiDone

	if uiErr != nil {
		return nil, uiErr
	}
	if sc.panicErr != nil {
		return nil, sc.panicErr
	}

	sc.mu.Lock()
	isCancelled := sc.cancelled
	sc.mu.Unlock()
	if isCancelled {
		return &CaptureResult{Cancelled: true}, nil
	}

	finalImg := stitcher.Result()
	if finalImg == nil {
		return &CaptureResult{Cancelled: true}, nil
	}
	dataURL, err := encodeNRGBAToDataURL(finalImg)
	if err != nil {
		return nil, err
	}
	return &CaptureResult{
		Cancelled:  false,
		DataURL:    dataURL,
		Width:      finalImg.Bounds().Dx(),
		Height:     finalImg.Bounds().Dy(),
		X:          absRect.Min.X,
		Y:          absRect.Min.Y,
		FrameCount: stitcher.frameCount,
	}, nil
}

func (sc *scrollCtrlSession) runScrollCaptureWorker(ctx context.Context, stitcher *scrollStitcher) {
	// 等待控制浮窗创建完毕
	for i := 0; i < 30; i++ {
		if atomic.LoadUintptr(&sc.ctrlHwnd) != 0 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}

	r := sc.absRect
	cx := r.Min.X + r.Dx()/2
	cy := r.Min.Y + r.Dy()/2

	// 自动模式先将光标置于选区中心
	sc.mu.Lock()
	initAuto := sc.autoMode
	sc.mu.Unlock()
	if initAuto {
		procSetCursorPos.Call(uintptr(cx), uintptr(cy))
	}

	wheelNotches := 3
	if r.Dy() < 340 {
		wheelNotches = 2
	} else if r.Dy() > 860 {
		wheelNotches = 4
	}

	staleAutoCount := 0
	var prevAutoTick time.Time
	ticker := time.NewTicker(80 * time.Millisecond)
	defer ticker.Stop()

	// 手动模式独立高频采集生产者（~55 FPS 复用单块 DIBSection）+ 即时唤醒通道，零阻塞抓帧
	manualFrameCh := make(chan []byte, 64)
	manualNotifyCh := make(chan struct{}, 1)
	manualStop := make(chan struct{})
	defer close(manualStop)

	go func() {
		capturer, capErr := newPersistentScreenCapturer(r.Min.X, r.Min.Y, r.Dx(), r.Dy())
		if capErr != nil || capturer == nil {
			return
		}
		defer capturer.Close()

		var lastRaw []byte
		capTicker := time.NewTicker(18 * time.Millisecond)
		defer capTicker.Stop()

		for {
			select {
			case <-sc.stopCh:
				return
			case <-manualStop:
				return
			case <-ctx.Done():
				return
			case <-capTicker.C:
			}

			sc.mu.Lock()
			isAuto := sc.autoMode
			isDone := sc.finished || sc.cancelled
			sc.mu.Unlock()
			if isDone {
				return
			}
			if isAuto {
				lastRaw = nil
				continue
			}

			bitsView, err := capturer.CaptureBitsView()
			if err != nil || len(bitsView) == 0 {
				continue
			}
			if len(lastRaw) == len(bitsView) && bgrasNearlyEqual(lastRaw, bitsView, r.Dx(), r.Dy()) {
				continue
			}
			snap := make([]byte, len(bitsView))
			copy(snap, bitsView)
			lastRaw = snap

			select {
			case manualFrameCh <- snap:
			default:
				select {
				case <-manualFrameCh:
				default:
				}
				select {
				case manualFrameCh <- snap:
				default:
				}
			}
			select {
			case manualNotifyCh <- struct{}{}:
			default:
			}
		}
	}()

	var lastPreviewAt time.Time
	drainManualFrames := func() (hitLimit bool) {
		anyAdded := false
		for {
			select {
			case snap := <-manualFrameCh:
				frame := bgraToNRGBA(snap, r.Dx(), r.Dy())
				added, unchanged, limit, err := stitcher.AddFrame(frame)
				if err == nil && !unchanged {
					if added > 0 {
						anyAdded = true
					} else {
						sc.updateStats(stitcher.width, stitcher.totalHeight, stitcher.frameCount, "区域已覆盖")
					}
				}
				if limit {
					sc.updateStats(stitcher.width, stitcher.totalHeight, stitcher.frameCount, "达高度上限")
					sc.updatePreviewSnapshot(stitcher)
					return true
				}
			default:
				if anyAdded {
					sc.updateStats(stitcher.width, stitcher.totalHeight, stitcher.frameCount, "手动滚轮")
					if time.Since(lastPreviewAt) >= 45*time.Millisecond {
						sc.updatePreviewSnapshot(stitcher)
						lastPreviewAt = time.Now()
					}
				}
				return false
			}
		}
	}

	for {
		select {
		case <-sc.stopCh:
			return
		case <-ctx.Done():
			sc.signalCancel()
			return
		case <-manualNotifyCh:
		case <-ticker.C:
		}

		// 检查全局 Esc 键（不抢焦点也能随时中止）
		escState, _, _ := procGetAsyncKeyState.Call(vkEscape)
		if (uint16(escState) & 0x8000) != 0 {
			sc.signalCancel()
			return
		}

		sc.mu.Lock()
		isAuto := sc.autoMode
		isDone := sc.finished || sc.cancelled
		sc.mu.Unlock()
		if isDone {
			return
		}

		if isAuto {
			if !prevAutoTick.IsZero() && time.Since(prevAutoTick) < 220*time.Millisecond {
				continue
			}

			// 若光标此刻停留在控制浮窗上，暂停注入滚轮，避免影响用户点击 [完成]/[暂停]/[取消]
			var gp winPoint
			procGetCursorPos.Call(uintptr(unsafe.Pointer(&gp)))
			if gp.X >= int32(sc.ctrlRect.Min.X-6) && gp.X <= int32(sc.ctrlRect.Max.X+6) &&
				gp.Y >= int32(sc.ctrlRect.Min.Y-6) && gp.Y <= int32(sc.ctrlRect.Max.Y+6) {
				continue
			}

			// 若光标偏离选区，温柔归位一次；若仍在选区内则尊重当前指向的可滚动子区域
			if gp.X < int32(r.Min.X) || gp.X > int32(r.Max.X) || gp.Y < int32(r.Min.Y) || gp.Y > int32(r.Max.Y) {
				procSetCursorPos.Call(uintptr(cx), uintptr(cy))
				time.Sleep(25 * time.Millisecond)
			}

			sendMouseWheel(wheelNotches, stitcher.lastDirection)
			prevAutoTick = time.Now()

			// 等待滚动动画及窗口重绘稳定
			frame := captureSettledFrame(r, sc.stopCh)
			if frame == nil {
				return
			}

			added, unchanged, limit, err := stitcher.AddFrame(frame)
			if err != nil {
				continue
			}
			if unchanged || added == 0 {
				staleAutoCount++
				if staleAutoCount >= 3 {
					// 连续 3 次滚轮无变化，判定已滚至底部自动完成
					sc.updateStats(stitcher.width, stitcher.totalHeight, stitcher.frameCount, "已触底完成")
					time.Sleep(180 * time.Millisecond)
					sc.signalFinish()
					return
				}
			} else {
				staleAutoCount = 0
				sc.updateStats(stitcher.width, stitcher.totalHeight, stitcher.frameCount, "自动滚动")
				sc.updatePreviewSnapshot(stitcher)
			}

			if limit {
				sc.updateStats(stitcher.width, stitcher.totalHeight, stitcher.frameCount, "达高度上限")
				time.Sleep(150 * time.Millisecond)
				sc.signalFinish()
				return
			}
		} else {
			if drainManualFrames() {
				sc.updateStats(stitcher.width, stitcher.totalHeight, stitcher.frameCount, "达高度上限")
				time.Sleep(150 * time.Millisecond)
				sc.signalFinish()
				return
			}
		}
	}
}

func captureSettledFrame(r image.Rectangle, stopCh <-chan struct{}) *image.NRGBA {
	select {
	case <-stopCh:
		return nil
	case <-time.After(165 * time.Millisecond):
	}

	_, prev, err := captureRectBGRA(r.Min.X, r.Min.Y, r.Dx(), r.Dy())
	if err != nil {
		return nil
	}

	// 最多再等待 3 轮（~200ms），若连续两帧几乎静止即说明平滑滚动已停稳
	for i := 0; i < 3; i++ {
		select {
		case <-stopCh:
			return prev
		case <-time.After(65 * time.Millisecond):
		}
		_, cur, err := captureRectBGRA(r.Min.X, r.Min.Y, r.Dx(), r.Dy())
		if err != nil {
			return prev
		}
		if framesNearlyEqual(prev, cur) {
			return cur
		}
		prev = cur
	}
	return prev
}

func sendMouseWheel(notches int, direction int) {
	if notches <= 0 {
		notches = 3
	}
	// direction == -1 表示用户此前在向上逆向滚，自动模式顺着向上滚(+120)；否则向下滚(-120)
	sign := int32(-1)
	if direction < 0 {
		sign = 1
	}
	delta := sign * int32(120*notches)
	var inp winMouseInput
	inp.Type = inputMouse
	inp.Mi.MouseData = uint32(delta)
	inp.Mi.DwFlags = mouseEventfWheel
	procSendInput.Call(1, uintptr(unsafe.Pointer(&inp)), unsafe.Sizeof(inp))
}

func (sc *scrollCtrlSession) runControlLoop(ctx context.Context, setCancel func(func())) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	borderBrush, _, _ := procCreateSolidBrush.Call(0x00F8BD38) // #38BDF8 天蓝高亮边框
	if borderBrush != 0 {
		defer procDeleteObject.Call(borderBrush)
	}

	borderCls, _ := syscall.UTF16PtrFromString("ToolboxScrollBorderWnd")
	bwc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   procDefWindowProcW.Addr(),
		HInstance:     hInst,
		HbrBackground: borderBrush,
		LpszClassName: borderCls,
	}
	bAtom, _, bRegErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&bwc)))
	if bAtom == 0 && bRegErr != syscall.Errno(1410) {
		return fmt.Errorf("注册长截屏边框窗口类失败: %w", bRegErr)
	}
	defer procUnregisterClassW.Call(uintptr(unsafe.Pointer(borderCls)), hInst)

	ctrlCls, _ := syscall.UTF16PtrFromString("ToolboxScrollCtrlWnd")
	cwc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		Style:         csOwnDC,
		LpfnWndProc:   scrollCtrlProc,
		HInstance:     hInst,
		LpszClassName: ctrlCls,
	}
	cAtom, _, cRegErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&cwc)))
	if cAtom == 0 && cRegErr != syscall.Errno(1410) {
		return fmt.Errorf("注册长截屏控制栏窗口类失败: %w", cRegErr)
	}
	defer procUnregisterClassW.Call(uintptr(unsafe.Pointer(ctrlCls)), hInst)

	previewCls, _ := syscall.UTF16PtrFromString("ToolboxScrollPreviewWnd")
	pwc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		Style:         csOwnDC,
		LpfnWndProc:   scrollPreviewProc,
		HInstance:     hInst,
		LpszClassName: previewCls,
	}
	pAtom, _, pRegErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&pwc)))
	if pAtom == 0 && pRegErr != syscall.Errno(1410) {
		return fmt.Errorf("注册长截屏预览窗口类失败: %w", pRegErr)
	}
	defer procUnregisterClassW.Call(uintptr(unsafe.Pointer(previewCls)), hInst)

	fontName, _ := syscall.UTF16PtrFromString("Segoe UI")
	sc.fontUI, _, _ = procCreateFontW.Call(
		uintptr(^uint32(13)), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(fontName)),
	)
	if sc.fontUI != 0 {
		defer procDeleteObject.Call(sc.fontUI)
	}
	sc.penBorder, _, _ = procCreatePen.Call(psSolid, 1, 0x00F8BD38)
	if sc.penBorder != 0 {
		defer procDeleteObject.Call(sc.penBorder)
	}

	activeScrollMu.Lock()
	activeScroll = sc
	activeScrollMu.Unlock()
	defer func() {
		activeScrollMu.Lock()
		if activeScroll == sc {
			activeScroll = nil
		}
		activeScrollMu.Unlock()
	}()

	// 创建 4 条紧贴选区外侧的 2px 高亮边框（绝不遮挡截图内容也不拦截鼠标滚轮）
	const bw = 2
	r := sc.absRect
	borderSpecs := [4][4]int{
		{r.Min.X - bw, r.Min.Y - bw, r.Dx() + bw*2, bw}, // Top
		{r.Min.X - bw, r.Max.Y, r.Dx() + bw*2, bw},      // Bottom
		{r.Min.X - bw, r.Min.Y, bw, r.Dy()},             // Left
		{r.Max.X, r.Min.Y, bw, r.Dy()},                  // Right
	}
	emptyTitle, _ := syscall.UTF16PtrFromString("")
	for i, sp := range borderSpecs {
		bh, _, _ := procCreateWindowExW.Call(
			wsExTopmost|wsExToolWindow|wsExNoActivate|wsExTransparent,
			uintptr(unsafe.Pointer(borderCls)),
			uintptr(unsafe.Pointer(emptyTitle)),
			wsPopup|wsVisible,
			uintptr(int32(sp[0])), uintptr(int32(sp[1])),
			uintptr(int32(sp[2])), uintptr(int32(sp[3])),
			0, 0, hInst, 0,
		)
		sc.borders[i] = bh
		if bh != 0 {
			procShowWindow.Call(bh, swShowNoAct)
		}
	}
	defer func() {
		for _, bh := range sc.borders {
			if bh != 0 {
				procDestroyWindow.Call(bh)
			}
		}
	}()

	ctrlTitle, _ := syscall.UTF16PtrFromString("Toolbox Scroll Control")
	hwnd, _, err := procCreateWindowExW.Call(
		wsExTopmost|wsExToolWindow|wsExNoActivate,
		uintptr(unsafe.Pointer(ctrlCls)),
		uintptr(unsafe.Pointer(ctrlTitle)),
		wsPopup|wsVisible,
		uintptr(int32(sc.ctrlRect.Min.X)),
		uintptr(int32(sc.ctrlRect.Min.Y)),
		uintptr(int32(scrollCtrlW)),
		uintptr(int32(scrollCtrlH)),
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		sc.signalCancel()
		return fmt.Errorf("创建长截屏控制栏失败: %w", err)
	}
	atomic.StoreUintptr(&sc.ctrlHwnd, hwnd)

	if procSetWindowDisplayAffinity.Find() == nil {
		procSetWindowDisplayAffinity.Call(hwnd, wdaExcludeFromCapture)
	}

	procShowWindow.Call(hwnd, swShowNoAct)
	procUpdateWindow.Call(hwnd)

	// 创建实时预览缩略条窗口（WS_EX_TRANSPARENT|WS_EX_NOACTIVATE 且 WDA_EXCLUDEFROMCAPTURE 防入镜）
	sc.previewMu.Lock()
	initPreviewImgH := sc.previewImgH
	sc.previewMu.Unlock()
	if initPreviewImgH <= 0 {
		initPreviewImgH = 120
	}
	initCardH := scrollPreviewHdrH + initPreviewImgH + scrollPreviewPad
	if !sc.previewRect.Empty() {
		previewTitle, _ := syscall.UTF16PtrFromString("Toolbox Scroll Preview")
		phwnd, _, _ := procCreateWindowExW.Call(
			wsExTopmost|wsExToolWindow|wsExNoActivate|wsExTransparent,
			uintptr(unsafe.Pointer(previewCls)),
			uintptr(unsafe.Pointer(previewTitle)),
			wsPopup|wsVisible,
			uintptr(int32(sc.previewRect.Min.X)),
			uintptr(int32(sc.previewRect.Min.Y)),
			uintptr(int32(scrollPreviewW)),
			uintptr(int32(initCardH)),
			0, 0, hInst, 0,
		)
		if phwnd != 0 {
			atomic.StoreUintptr(&sc.previewHwnd, phwnd)
			if procSetWindowDisplayAffinity.Find() == nil {
				procSetWindowDisplayAffinity.Call(phwnd, wdaExcludeFromCapture)
			}
			procShowWindow.Call(phwnd, swShowNoAct)
			procUpdateWindow.Call(phwnd)
			defer func() {
				if p := atomic.SwapUintptr(&sc.previewHwnd, 0); p != 0 {
					procDestroyWindow.Call(p)
				}
			}()
		}
	}

	if setCancel != nil {
		setCancel(func() {
			sc.signalCancel()
			procPostMessageW.Call(hwnd, wmClose, 0, 0)
		})
	}
	stopWatch := make(chan struct{})
	defer close(stopWatch)
	if ctx != nil {
		go func() {
			select {
			case <-ctx.Done():
				sc.signalCancel()
				procPostMessageW.Call(hwnd, wmClose, 0, 0)
			case <-stopWatch:
			}
		}()
	}

	var msg winMsg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}

	return nil
}

func (sc *scrollCtrlSession) handleMessage(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmEraseBkgnd:
		return 1

	case wmMouseActivate:
		return maNoActivate

	case wmAppRefresh:
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case wmLButtonUp:
		pt := pointFromLParam(lparam)
		if pointInWinRect(pt, sc.btnModeRect) {
			sc.toggleMode()
			return 0
		}
		if pointInWinRect(pt, sc.btnFinishRect) {
			sc.signalFinish()
			procDestroyWindow.Call(hwnd)
			return 0
		}
		if pointInWinRect(pt, sc.btnCancelRect) {
			sc.signalCancel()
			procDestroyWindow.Call(hwnd)
			return 0
		}
		return 0

	case wmPaint:
		sc.paint(hwnd)
		return 0

	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0

	case wmDestroy:
		atomic.StoreUintptr(&sc.ctrlHwnd, 0)
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wparam, lparam)
	return ret
}

func (sc *scrollCtrlSession) paint(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	memDC, _, _ := procCreateCompatibleDC.Call(hdc)
	if memDC == 0 {
		return
	}
	defer procDeleteDC.Call(memDC)

	memBmp, _, _ := procCreateCompatibleBitmap.Call(hdc, scrollCtrlW, scrollCtrlH)
	if memBmp == 0 {
		return
	}
	defer procDeleteObject.Call(memBmp)
	oldBmp, _, _ := procSelectObject.Call(memDC, memBmp)
	defer procSelectObject.Call(memDC, oldBmp)

	// 背景与边框
	bgBrush, _, _ := procCreateSolidBrush.Call(0x00221B16) // #161B22
	rcFull := winRect{Left: 0, Top: 0, Right: scrollCtrlW, Bottom: scrollCtrlH}
	procFillRect.Call(memDC, uintptr(unsafe.Pointer(&rcFull)), bgBrush)
	procDeleteObject.Call(bgBrush)

	hollowBrush, _, _ := procGetStockObject.Call(nullBrush)
	oldBrush, _, _ := procSelectObject.Call(memDC, hollowBrush)
	oldPen, _, _ := procSelectObject.Call(memDC, sc.penBorder)
	procRectangle.Call(memDC, 0, 0, scrollCtrlW, scrollCtrlH)
	procSelectObject.Call(memDC, oldPen)
	procSelectObject.Call(memDC, oldBrush)

	sc.mu.Lock()
	isAuto := sc.autoMode
	w, h, frames := sc.stitchedW, sc.stitchedH, sc.frameCount
	label := sc.statusLabel
	sc.mu.Unlock()

	oldFont, _, _ := procSelectObject.Call(memDC, sc.fontUI)
	procSetBkMode.Call(memDC, transparentBk)

	// 左侧状态点 + 尺寸信息
	dotColor := uintptr(0x00F8BD38) // #38BDF8
	if !isAuto {
		dotColor = 0x000B9EF5 // #F59E0B
	}
	dotBrush, _, _ := procCreateSolidBrush.Call(dotColor)
	rcDot := winRect{Left: 12, Top: 17, Right: 20, Bottom: 25}
	procFillRect.Call(memDC, uintptr(unsafe.Pointer(&rcDot)), dotBrush)
	procDeleteObject.Call(dotBrush)

	statusStr := fmt.Sprintf("%s · %d×%d (%d帧)", label, w, h, frames)
	rcStatus := winRect{Left: 26, Top: 6, Right: 238, Bottom: scrollCtrlH - 6}
	procSetTextColor.Call(memDC, 0x00F3EDE6)
	drawWinText(memDC, statusStr, &rcStatus, dtLeft|dtVCenter|dtSingleLine)

	// 右侧三按钮布局
	sc.btnModeRect = winRect{Left: 244, Top: 7, Right: 326, Bottom: scrollCtrlH - 7}
	sc.btnFinishRect = winRect{Left: 332, Top: 7, Right: 400, Bottom: scrollCtrlH - 7}
	sc.btnCancelRect = winRect{Left: 406, Top: 7, Right: scrollCtrlW - 10, Bottom: scrollCtrlH - 7}

	modeText := "切换手动"
	modeFill := uintptr(0x003D3228)
	if !isAuto {
		modeText = "自动滚动"
		modeFill = 0x007C531D
	}
	drawCtrlButton(memDC, sc.btnModeRect, modeText, modeFill, 0x00FFFFFF)
	drawCtrlButton(memDC, sc.btnFinishRect, "✓ 完成", 0x00EB6325, 0x00FFFFFF)
	drawCtrlButton(memDC, sc.btnCancelRect, "取消", 0x00332C26, 0x00D8DEE4)

	procSelectObject.Call(memDC, oldFont)
	procBitBlt.Call(hdc, 0, 0, scrollCtrlW, scrollCtrlH, memDC, 0, 0, srccopy)
}

func drawCtrlButton(dc uintptr, rc winRect, text string, bgColor, fgColor uintptr) {
	brush, _, _ := procCreateSolidBrush.Call(bgColor)
	procFillRect.Call(dc, uintptr(unsafe.Pointer(&rc)), brush)
	procDeleteObject.Call(brush)
	procSetTextColor.Call(dc, fgColor)
	drawWinText(dc, text, &rc, dtCenter|dtVCenter|dtSingleLine)
}

func drawWinText(dc uintptr, text string, rc *winRect, flags uintptr) {
	u16, _ := syscall.UTF16FromString(text)
	if len(u16) <= 1 {
		return
	}
	procDrawTextW.Call(dc, uintptr(unsafe.Pointer(&u16[0])), uintptr(len(u16)-1), uintptr(unsafe.Pointer(rc)), flags)
}

func (sc *scrollCtrlSession) handlePreviewMessage(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmEraseBkgnd:
		return 1

	case wmMouseActivate:
		return maNoActivate

	case wmAppRefresh:
		sc.previewMu.Lock()
		imgH := sc.previewImgH
		sc.previewMu.Unlock()
		if imgH > 0 {
			cardH := scrollPreviewHdrH + imgH + scrollPreviewPad
			procSetWindowPos.Call(hwnd, 0, 0, 0, scrollPreviewW, uintptr(cardH), swpNoMove|swpNoZOrder|swpNoActivate)
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case wmPaint:
		sc.paintPreview(hwnd)
		return 0

	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0

	case wmDestroy:
		atomic.StoreUintptr(&sc.previewHwnd, 0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wparam, lparam)
	return ret
}

func (sc *scrollCtrlSession) paintPreview(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	sc.previewMu.Lock()
	bgra := sc.previewBGRA
	pw := sc.previewImgW
	ph := sc.previewImgH
	fullH := sc.previewFullH
	pinTop := sc.previewPinTop
	totalH := sc.previewTotalH
	sc.previewMu.Unlock()

	if ph <= 0 {
		ph = 120
	}
	cardH := scrollPreviewHdrH + ph + scrollPreviewPad

	memDC, _, _ := procCreateCompatibleDC.Call(hdc)
	if memDC == 0 {
		return
	}
	defer procDeleteDC.Call(memDC)

	memBmp, _, _ := procCreateCompatibleBitmap.Call(hdc, scrollPreviewW, uintptr(cardH))
	if memBmp == 0 {
		return
	}
	defer procDeleteObject.Call(memBmp)
	oldBmp, _, _ := procSelectObject.Call(memDC, memBmp)
	defer procSelectObject.Call(memDC, oldBmp)

	// 深色底板 + 天蓝细框
	bgBrush, _, _ := procCreateSolidBrush.Call(0x00221B16)
	rcFull := winRect{Left: 0, Top: 0, Right: scrollPreviewW, Bottom: int32(cardH)}
	procFillRect.Call(memDC, uintptr(unsafe.Pointer(&rcFull)), bgBrush)
	procDeleteObject.Call(bgBrush)

	hollowBrush, _, _ := procGetStockObject.Call(nullBrush)
	oldBrush, _, _ := procSelectObject.Call(memDC, hollowBrush)
	oldPen, _, _ := procSelectObject.Call(memDC, sc.penBorder)
	procRectangle.Call(memDC, 0, 0, scrollPreviewW, uintptr(cardH))
	procSelectObject.Call(memDC, oldPen)
	procSelectObject.Call(memDC, oldBrush)

	// 顶部标题行：实时高度与方向指示
	oldFont, _, _ := procSelectObject.Call(memDC, sc.fontUI)
	procSetBkMode.Call(memDC, transparentBk)
	procSetTextColor.Call(memDC, 0x00F8BD38)
	dirHint := "↓"
	if pinTop {
		dirHint = "↑"
	}
	hdrText := fmt.Sprintf("预览 %dpx %s", totalH, dirHint)
	rcHdr := winRect{Left: 7, Top: 2, Right: scrollPreviewW - 7, Bottom: scrollPreviewHdrH}
	drawWinText(memDC, hdrText, &rcHdr, dtLeft|dtVCenter|dtSingleLine)
	procSelectObject.Call(memDC, oldFont)

	// 绘制采样后的 Top-Down BGRA 预览缩略图
	if len(bgra) >= pw*ph*4 && pw > 0 && ph > 0 {
		thumbDC, thumbBmp, err := createDIBWithPixels(memDC, pw, ph, bgra)
		if err == nil {
			procBitBlt.Call(
				memDC,
				scrollPreviewPad, scrollPreviewHdrH, uintptr(pw), uintptr(ph),
				thumbDC,
				0, 0,
				srccopy,
			)
			procDeleteObject.Call(thumbBmp)
			procDeleteDC.Call(thumbDC)
		}
	}

	// 长图超出预览窗口高度时，右侧显示比例指示滑块（反映当前处于长图顶部还是底部）
	if fullH > ph && ph > 24 {
		thumbH := clampInt((ph*ph)/fullH, 14, ph)
		thumbY := scrollPreviewHdrH
		if !pinTop {
			thumbY = scrollPreviewHdrH + (ph - thumbH)
		}
		barBrush, _, _ := procCreateSolidBrush.Call(0x00F8BD38)
		rcBar := winRect{
			Left:   scrollPreviewW - 4,
			Top:    int32(thumbY),
			Right:  scrollPreviewW - 2,
			Bottom: int32(thumbY + thumbH),
		}
		procFillRect.Call(memDC, uintptr(unsafe.Pointer(&rcBar)), barBrush)
		procDeleteObject.Call(barBrush)
	}

	procBitBlt.Call(hdc, 0, 0, scrollPreviewW, uintptr(cardH), memDC, 0, 0, srccopy)
}

func pointInWinRect(pt winPoint, rc winRect) bool {
	return pt.X >= rc.Left && pt.X <= rc.Right && pt.Y >= rc.Top && pt.Y <= rc.Bottom
}
