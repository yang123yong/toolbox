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
	"unsafe"
)

var (
	procRegisterClassExW  = modUser32.NewProc("RegisterClassExW")
	procUnregisterClassW  = modUser32.NewProc("UnregisterClassW")
	procCreateWindowExW   = modUser32.NewProc("CreateWindowExW")
	procDestroyWindow     = modUser32.NewProc("DestroyWindow")
	procDefWindowProcW    = modUser32.NewProc("DefWindowProcW")
	procGetMessageW       = modUser32.NewProc("GetMessageW")
	procTranslateMessage  = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW  = modUser32.NewProc("DispatchMessageW")
	procPostQuitMessage   = modUser32.NewProc("PostQuitMessage")
	procPostMessageW      = modUser32.NewProc("PostMessageW")
	procInvalidateRect    = modUser32.NewProc("InvalidateRect")
	procBeginPaint        = modUser32.NewProc("BeginPaint")
	procEndPaint          = modUser32.NewProc("EndPaint")
	procLoadCursorW       = modUser32.NewProc("LoadCursorW")
	procSetCursor         = modUser32.NewProc("SetCursor")
	procSetCapture        = modUser32.NewProc("SetCapture")
	procReleaseCapture    = modUser32.NewProc("ReleaseCapture")
	procGetCursorPos      = modUser32.NewProc("GetCursorPos")
	procSetForegroundWin  = modUser32.NewProc("SetForegroundWindow")
	procSetFocus          = modUser32.NewProc("SetFocus")
	procShowWindow        = modUser32.NewProc("ShowWindow")
	procUpdateWindow      = modUser32.NewProc("UpdateWindow")
	procGetModuleHandleW  = modKernel32.NewProc("GetModuleHandleW")
)

const (
	wsPopup         = 0x80000000
	wsVisible       = 0x10000000
	wsExTopmost     = 0x00000008
	wsExToolWindow  = 0x00000080
	swShow          = 5
	csDblClks       = 0x0008
	csOwnDC         = 0x0020
	idcCross        = 32515
	idcSizeAll      = 32646
	wmDestroy       = 0x0002
	wmPaint         = 0x000F
	wmClose         = 0x0010
	wmEraseBkgnd    = 0x0014
	wmSetCursor     = 0x0020
	wmKeyDown       = 0x0100
	wmMouseMove     = 0x0200
	wmLButtonDown   = 0x0201
	wmLButtonUp     = 0x0202
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205
	vkEscape        = 0x1B
	vkReturn        = 0x0D
	vkSpace         = 0x20
	psSolid         = 0
	nullBrush       = 5
	transparentBk   = 1
	opaqueBk        = 2
	dtLeft          = 0x00000000
	dtCenter        = 0x00000001
	dtVCenter       = 0x00000004
	dtSingleLine    = 0x00000020
)

type wndClassExW struct {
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

type winPoint struct {
	X, Y int32
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      winPoint
}

type paintStruct struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     winRect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type overlaySession struct {
	vx, vy, vw, vh int
	bgra           []byte
	nrgba          *image.NRGBA
	autoConfirm    bool
	badgeSuffix    string

	screenDC  uintptr
	brightDC  uintptr
	brightBmp uintptr
	dimDC     uintptr
	dimBmp    uintptr
	backDC    uintptr
	backBmp   uintptr
	penBorder uintptr
	penAccent uintptr
	fontUI    uintptr
	hCursor   uintptr

	hwnd      uintptr
	dragging  bool
	moving    bool
	startPt   winPoint
	curPt     winPoint
	moveOffX  int32
	moveOffY  int32
	hasSel    bool
	selRect   image.Rectangle
	confirmed bool
	cancelled bool
	panicErr  error
}

var (
	overlayRunMu    sync.Mutex
	activeOverlayMu sync.Mutex
	activeOverlay   *overlaySession
	overlayWndProc  uintptr
)

func init() {
	overlayWndProc = syscall.NewCallback(func(hwnd, msg, wparam, lparam uintptr) uintptr {
		activeOverlayMu.Lock()
		s := activeOverlay
		activeOverlayMu.Unlock()
		if s == nil {
			ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wparam, lparam)
			return ret
		}
		defer func() {
			if r := recover(); r != nil {
				s.panicErr = fmt.Errorf("截屏窗口回调异常: %v", r)
				s.cancelled = true
				procDestroyWindow.Call(hwnd)
			}
		}()
		return s.handleMessage(hwnd, uint32(msg), wparam, lparam)
	})
}

func selectRegionWithOverlay(ctx context.Context, setCancel func(func()), autoConfirm bool, badgeSuffix string) (image.Rectangle, *image.NRGBA, bool, error) {
	overlayRunMu.Lock()
	defer overlayRunMu.Unlock()

	vx, vy, vw, vh := getVirtualScreenBounds()
	bgra, nrgba, err := captureRectBGRA(vx, vy, vw, vh)
	if err != nil {
		return image.Rectangle{}, nil, false, err
	}

	s := &overlaySession{
		vx:          vx,
		vy:          vy,
		vw:          vw,
		vh:          vh,
		bgra:        bgra,
		nrgba:       nrgba,
		autoConfirm: autoConfirm,
		badgeSuffix: badgeSuffix,
	}

	var rect image.Rectangle
	var confirmed bool
	var runErr error

	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() {
			if r := recover(); r != nil {
				runErr = fmt.Errorf("截屏渲染异常: %v", r)
			}
		}()
		rect, confirmed, runErr = s.runLoop(ctx, setCancel)
	}()
	<-done

	if runErr != nil {
		return image.Rectangle{}, nil, false, runErr
	}
	if !confirmed || rect.Empty() {
		return image.Rectangle{}, nil, true, nil
	}

	absRect := image.Rect(vx+rect.Min.X, vy+rect.Min.Y, vx+rect.Max.X, vy+rect.Max.Y)
	cropped := cropNRGBA(nrgba, rect)
	return absRect, cropped, false, nil
}

func captureRegionWithOverlay(ctx context.Context, setCancel func(func()), autoConfirm bool) (*CaptureResult, error) {
	absRect, cropped, cancelled, err := selectRegionWithOverlay(ctx, setCancel, autoConfirm, "")
	if err != nil {
		return nil, err
	}
	if cancelled || cropped == nil {
		return &CaptureResult{Cancelled: true}, nil
	}
	dataURL, err := encodeNRGBAToDataURL(cropped)
	if err != nil {
		return nil, err
	}
	return &CaptureResult{
		Cancelled: false,
		DataURL:   dataURL,
		Width:     absRect.Dx(),
		Height:    absRect.Dy(),
		X:         absRect.Min.X,
		Y:         absRect.Min.Y,
	}, nil
}

func (s *overlaySession) initGDI() error {
	s.screenDC, _, _ = procGetDC.Call(0)
	if s.screenDC == 0 {
		return fmt.Errorf("无法获取屏幕 DC")
	}

	// 1. 原始亮度 DIB
	var err error
	s.brightDC, s.brightBmp, err = createDIBWithPixels(s.screenDC, s.vw, s.vh, s.bgra)
	if err != nil {
		return err
	}

	// 2. 暗化遮罩 DIB (~48% 亮度)
	dimmed := make([]byte, len(s.bgra))
	for i := 0; i < len(s.bgra); i += 4 {
		dimmed[i+0] = uint8(int(s.bgra[i+0]) * 48 / 100)
		dimmed[i+1] = uint8(int(s.bgra[i+1]) * 48 / 100)
		dimmed[i+2] = uint8(int(s.bgra[i+2]) * 48 / 100)
		dimmed[i+3] = 255
	}
	s.dimDC, s.dimBmp, err = createDIBWithPixels(s.screenDC, s.vw, s.vh, dimmed)
	if err != nil {
		return err
	}

	// 3. 双缓冲合成 DC
	s.backDC, s.backBmp, err = createDIBWithPixels(s.screenDC, s.vw, s.vh, nil)
	if err != nil {
		return err
	}

	// BGR 颜色：蓝色边框 #38BDF8 -> 0x00F8BD38
	s.penBorder, _, _ = procCreatePen.Call(psSolid, 2, 0x00F8BD38)
	s.penAccent, _, _ = procCreatePen.Call(psSolid, 1, 0x00FFFFFF)
	fontName, _ := syscall.UTF16PtrFromString("Segoe UI")
	s.fontUI, _, _ = procCreateFontW.Call(
		uintptr(^uint32(15)), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(fontName)),
	)
	s.hCursor, _, _ = procLoadCursorW.Call(0, idcCross)
	return nil
}

func (s *overlaySession) cleanupGDI() {
	for _, obj := range []uintptr{s.penBorder, s.penAccent, s.fontUI, s.brightBmp, s.dimBmp, s.backBmp} {
		if obj != 0 {
			procDeleteObject.Call(obj)
		}
	}
	for _, dc := range []uintptr{s.brightDC, s.dimDC, s.backDC} {
		if dc != 0 {
			procDeleteDC.Call(dc)
		}
	}
	if s.screenDC != 0 {
		procReleaseDC.Call(0, s.screenDC)
	}
}

func createDIBWithPixels(refDC uintptr, w, h int, pixels []byte) (uintptr, uintptr, error) {
	dc, _, _ := procCreateCompatibleDC.Call(refDC)
	if dc == 0 {
		return 0, 0, fmt.Errorf("CreateCompatibleDC 失败")
	}
	bi := bitmapInfo{
		BmiHeader: bitmapInfoHeader{
			BiSize:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
			BiWidth:       int32(w),
			BiHeight:      -int32(h),
			BiPlanes:      1,
			BiBitCount:    32,
			BiCompression: biRGB,
		},
	}
	var bits unsafe.Pointer
	bmp, _, err := procCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&bi)), dibRGB, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		procDeleteDC.Call(dc)
		return 0, 0, fmt.Errorf("CreateDIBSection 失败: %w", err)
	}
	procSelectObject.Call(dc, bmp)
	if len(pixels) > 0 {
		dst := unsafe.Slice((*byte)(bits), len(pixels))
		copy(dst, pixels)
	}
	return dc, bmp, nil
}

func (s *overlaySession) runLoop(ctx context.Context, setCancel func(func())) (image.Rectangle, bool, error) {
	// Win32 窗口消息队列绑定到创建它的 OS 线程，必须在整个消息循环期间锁定 OS 线程
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := s.initGDI(); err != nil {
		s.cleanupGDI()
		return image.Rectangle{}, false, err
	}
	defer s.cleanupGDI()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	clsName, _ := syscall.UTF16PtrFromString("ToolboxScreenshotOverlayWnd")
	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		Style:         csDblClks | csOwnDC,
		LpfnWndProc:   overlayWndProc,
		HInstance:     hInst,
		HCursor:       s.hCursor,
		LpszClassName: clsName,
	}
	atom, _, regErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 && regErr != syscall.Errno(1410) {
		return image.Rectangle{}, false, fmt.Errorf("注册截屏遮罩窗口类失败: %w", regErr)
	}
	defer procUnregisterClassW.Call(uintptr(unsafe.Pointer(clsName)), hInst)

	activeOverlayMu.Lock()
	activeOverlay = s
	activeOverlayMu.Unlock()
	defer func() {
		activeOverlayMu.Lock()
		if activeOverlay == s {
			activeOverlay = nil
		}
		activeOverlayMu.Unlock()
	}()

	titlePtr, _ := syscall.UTF16PtrFromString("Toolbox Screenshot Overlay")
	hwnd, _, err := procCreateWindowExW.Call(
		wsExTopmost|wsExToolWindow,
		uintptr(unsafe.Pointer(clsName)),
		uintptr(unsafe.Pointer(titlePtr)),
		wsPopup|wsVisible,
		uintptr(int32(s.vx)),
		uintptr(int32(s.vy)),
		uintptr(int32(s.vw)),
		uintptr(int32(s.vh)),
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return image.Rectangle{}, false, fmt.Errorf("创建截屏选区窗口失败: %w", err)
	}
	atomic.StoreUintptr(&s.hwnd, hwnd)

	var gp winPoint
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&gp)))
	s.curPt = winPoint{X: gp.X - int32(s.vx), Y: gp.Y - int32(s.vy)}

	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)
	procSetForegroundWin.Call(hwnd)
	procSetFocus.Call(hwnd)

	if setCancel != nil {
		setCancel(func() {
			procPostMessageW.Call(hwnd, wmClose, 0, 0)
		})
	}
	stopCtxWatch := make(chan struct{})
	defer close(stopCtxWatch)
	if ctx != nil {
		go func() {
			select {
			case <-ctx.Done():
				procPostMessageW.Call(hwnd, wmClose, 0, 0)
			case <-stopCtxWatch:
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

	if s.panicErr != nil {
		return image.Rectangle{}, false, s.panicErr
	}
	return s.selRect, s.confirmed && !s.cancelled, nil
}

func (s *overlaySession) handleMessage(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmEraseBkgnd:
		return 1

	case wmSetCursor:
		if s.hasSel && !s.dragging && s.pointInSel(s.curPt) {
			curMove, _, _ := procLoadCursorW.Call(0, idcSizeAll)
			procSetCursor.Call(curMove)
		} else {
			procSetCursor.Call(s.hCursor)
		}
		return 1

	case wmKeyDown:
		switch wparam {
		case vkEscape:
			s.cancelled = true
			procDestroyWindow.Call(hwnd)
			return 0
		case vkReturn, vkSpace:
			if s.hasSel && !s.selRect.Empty() {
				s.confirmed = true
				procDestroyWindow.Call(hwnd)
			}
			return 0
		}

	case wmRButtonUp:
		s.cancelled = true
		procDestroyWindow.Call(hwnd)
		return 0

	case wmLButtonDown:
		pt := pointFromLParam(lparam)
		s.curPt = pt
		if s.hasSel && s.pointInSel(pt) {
			s.moving = true
			s.moveOffX = pt.X - int32(s.selRect.Min.X)
			s.moveOffY = pt.Y - int32(s.selRect.Min.Y)
		} else {
			s.dragging = true
			s.hasSel = true
			s.startPt = pt
			s.selRect = image.Rect(int(pt.X), int(pt.Y), int(pt.X), int(pt.Y))
		}
		procSetCapture.Call(hwnd)
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case wmMouseMove:
		pt := pointFromLParam(lparam)
		s.curPt = pt
		if s.dragging {
			s.selRect = normalizeRect(s.startPt, pt, s.vw, s.vh)
		} else if s.moving {
			w, h := s.selRect.Dx(), s.selRect.Dy()
			nx := clampInt(int(pt.X-s.moveOffX), 0, s.vw-w)
			ny := clampInt(int(pt.Y-s.moveOffY), 0, s.vh-h)
			s.selRect = image.Rect(nx, ny, nx+w, ny+h)
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case wmLButtonUp:
		pt := pointFromLParam(lparam)
		s.curPt = pt
		if s.dragging {
			s.dragging = false
			procReleaseCapture.Call()
			s.selRect = normalizeRect(s.startPt, pt, s.vw, s.vh)
			if s.selRect.Dx() < 4 || s.selRect.Dy() < 4 {
				s.hasSel = false
				s.selRect = image.Rectangle{}
			} else if s.autoConfirm {
				s.confirmed = true
				procDestroyWindow.Call(hwnd)
				return 0
			}
		} else if s.moving {
			s.moving = false
			procReleaseCapture.Call()
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case wmLButtonDblClk:
		if s.hasSel && !s.selRect.Empty() {
			s.confirmed = true
			procDestroyWindow.Call(hwnd)
		}
		return 0

	case wmPaint:
		s.paint(hwnd)
		return 0

	case wmClose:
		s.cancelled = true
		procDestroyWindow.Call(hwnd)
		return 0

	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wparam, lparam)
	return ret
}

func (s *overlaySession) paint(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	// 1. 先拷贝整屏暗化背景到 backDC
	procBitBlt.Call(s.backDC, 0, 0, uintptr(s.vw), uintptr(s.vh), s.dimDC, 0, 0, srccopy)

	// 2. 若有选区，贴回原亮度区域并描边
	if s.hasSel && !s.selRect.Empty() {
		r := s.selRect
		procBitBlt.Call(
			s.backDC,
			uintptr(r.Min.X), uintptr(r.Min.Y), uintptr(r.Dx()), uintptr(r.Dy()),
			s.brightDC,
			uintptr(r.Min.X), uintptr(r.Min.Y),
			srccopy,
		)

		hollowBrush, _, _ := procGetStockObject.Call(nullBrush)
		oldBrush, _, _ := procSelectObject.Call(s.backDC, hollowBrush)
		oldPen, _, _ := procSelectObject.Call(s.backDC, s.penBorder)
		procRectangle.Call(s.backDC, uintptr(r.Min.X), uintptr(r.Min.Y), uintptr(r.Max.X), uintptr(r.Max.Y))
		procSelectObject.Call(s.backDC, oldPen)
		procSelectObject.Call(s.backDC, oldBrush)

		// 绘制尺寸标签
		infoText := fmt.Sprintf(" %d × %d px ", r.Dx(), r.Dy())
		if s.badgeSuffix != "" {
			infoText += s.badgeSuffix
		} else if !s.autoConfirm && !s.dragging {
			infoText += "· 双击/Enter确认 · 右键/Esc取消 "
		}
		s.drawBadge(s.backDC, r.Min.X, r.Min.Y-26, infoText)
	}

	// 3. 在光标旁绘制放大镜与当前像素颜色
	s.drawLoupe(s.backDC, int(s.curPt.X), int(s.curPt.Y))

	// 4. 一次性翻转至屏幕
	procBitBlt.Call(hdc, 0, 0, uintptr(s.vw), uintptr(s.vh), s.backDC, 0, 0, srccopy)
}

func (s *overlaySession) drawBadge(dc uintptr, x, y int, text string) {
	if y < 6 {
		y = 6
	}
	if x < 6 {
		x = 6
	}
	w := len([]rune(text))*8 + 20
	if x+w > s.vw-6 {
		x = s.vw - w - 6
	}
	bgBrush, _, _ := procCreateSolidBrush.Call(0x001E1711) // 深色半透明视觉底色
	rc := winRect{Left: int32(x), Top: int32(y), Right: int32(x + w), Bottom: int32(y + 22)}
	procFillRect.Call(dc, uintptr(unsafe.Pointer(&rc)), bgBrush)
	procDeleteObject.Call(bgBrush)

	oldFont, _, _ := procSelectObject.Call(dc, s.fontUI)
	procSetBkMode.Call(dc, transparentBk)
	procSetTextColor.Call(dc, 0x00FFFFFF)
	u16, _ := syscall.UTF16FromString(text)
	procDrawTextW.Call(dc, uintptr(unsafe.Pointer(&u16[0])), uintptr(len(u16)-1), uintptr(unsafe.Pointer(&rc)), dtCenter|dtVCenter|dtSingleLine)
	procSelectObject.Call(dc, oldFont)
}

func (s *overlaySession) drawLoupe(dc uintptr, cx, cy int) {
	const srcHalf = 7
	const srcSize = srcHalf*2 + 1 // 15x15
	const loupeSize = 120
	const infoH = 38

	lx := cx + 22
	ly := cy + 22
	if lx+loupeSize > s.vw-8 {
		lx = cx - loupeSize - 18
	}
	if ly+loupeSize+infoH > s.vh-8 {
		ly = cy - loupeSize - infoH - 18
	}

	// 外框背景
	bgBrush, _, _ := procCreateSolidBrush.Call(0x0018120E)
	outer := winRect{Left: int32(lx - 1), Top: int32(ly - 1), Right: int32(lx + loupeSize + 1), Bottom: int32(ly + loupeSize + infoH + 1)}
	procFillRect.Call(dc, uintptr(unsafe.Pointer(&outer)), bgBrush)
	procDeleteObject.Call(bgBrush)

	// 放大绘制光标周边 15x15 像素（直接从 brightDC StretchBlt，避免 Top-Down DIB 坐标系偏差）
	if s.vw >= srcSize && s.vh >= srcSize {
		srcX := clampInt(cx-srcHalf, 0, s.vw-srcSize)
		srcY := clampInt(cy-srcHalf, 0, s.vh-srcSize)
		procStretchBlt.Call(
			dc,
			uintptr(lx), uintptr(ly), uintptr(loupeSize), uintptr(loupeSize),
			s.brightDC,
			uintptr(srcX), uintptr(srcY), uintptr(srcSize), uintptr(srcSize),
			srccopy,
		)
	}

	// 中心十字准星
	midX := lx + loupeSize/2
	midY := ly + loupeSize/2
	oldPen, _, _ := procSelectObject.Call(dc, s.penBorder)
	procMoveToEx.Call(dc, uintptr(lx), uintptr(midY), 0)
	procLineTo.Call(dc, uintptr(lx+loupeSize), uintptr(midY))
	procMoveToEx.Call(dc, uintptr(midX), uintptr(ly), 0)
	procLineTo.Call(dc, uintptr(midX), uintptr(ly+loupeSize))
	procSelectObject.Call(dc, oldPen)

	// 坐标与像素十六进制颜色
	px := clampInt(cx, 0, s.vw-1)
	py := clampInt(cy, 0, s.vh-1)
	off := (py*s.vw + px) * 4
	b, g, r := s.bgra[off], s.bgra[off+1], s.bgra[off+2]
	label := fmt.Sprintf("(%d,%d) #%02X%02X%02X", s.vx+px, s.vy+py, r, g, b)

	rcInfo := winRect{Left: int32(lx + 4), Top: int32(ly + loupeSize + 2), Right: int32(lx + loupeSize - 4), Bottom: int32(ly + loupeSize + infoH)}
	oldFont, _, _ := procSelectObject.Call(dc, s.fontUI)
	procSetBkMode.Call(dc, transparentBk)
	procSetTextColor.Call(dc, 0x00E6EDF3)
	u16, _ := syscall.UTF16FromString(label)
	procDrawTextW.Call(dc, uintptr(unsafe.Pointer(&u16[0])), uintptr(len(u16)-1), uintptr(unsafe.Pointer(&rcInfo)), dtCenter|dtVCenter|dtSingleLine)
	procSelectObject.Call(dc, oldFont)
}

func (s *overlaySession) pointInSel(pt winPoint) bool {
	return pt.X >= int32(s.selRect.Min.X) && pt.X <= int32(s.selRect.Max.X) &&
		pt.Y >= int32(s.selRect.Min.Y) && pt.Y <= int32(s.selRect.Max.Y)
}

func pointFromLParam(lp uintptr) winPoint {
	x := int32(int16(lp & 0xFFFF))
	y := int32(int16((lp >> 16) & 0xFFFF))
	return winPoint{X: x, Y: y}
}

func normalizeRect(a, b winPoint, maxW, maxH int) image.Rectangle {
	minX := clampInt(int(min(a.X, b.X)), 0, maxW)
	minY := clampInt(int(min(a.Y, b.Y)), 0, maxH)
	maxX := clampInt(int(max(a.X, b.X)), 0, maxW)
	maxY := clampInt(int(max(a.Y, b.Y)), 0, maxH)
	return image.Rect(minX, minY, maxX, maxY)
}
