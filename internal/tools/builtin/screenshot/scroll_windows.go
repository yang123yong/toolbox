//go:build windows

package screenshot

import (
	"context"
	"fmt"
	"image"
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
