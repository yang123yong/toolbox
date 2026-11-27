//go:build windows

package screenshot

import (
	"context"
	"fmt"
	"image"
	"math"
	"runtime"
	"strings"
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
	wsChild         = 0x40000000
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
	wmChar          = 0x0102
	wmCommand       = 0x0111
	wmCtlColorEdit  = 0x0133
	wmMouseMove     = 0x0200
	wmLButtonDown   = 0x0201
	wmLButtonUp     = 0x0202
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205
	vkBack          = 0x08
	vkReturn        = 0x0D
	vkShift         = 0x10
	vkControl       = 0x11
	vkEscape        = 0x1B
	vkDelete        = 0x2E
	vkSpace         = 0x20
	psSolid         = 0
	nullBrush       = 5
	transparentBk   = 1
	opaqueBk        = 2
	dtLeft          = 0x00000000
	dtCenter        = 0x00000001
	dtVCenter       = 0x00000004
	dtSingleLine    = 0x00000020

	esMultiline   = 0x0004
	esAutoVScroll = 0x0040
	esAutoHScroll = 0x0080
	esWantReturn  = 0x1000
	enChange      = 0x0300
	gwlWndProc    = ^uintptr(3) // GWLP_WNDPROC = -4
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
	vx, vy, vw, vh    int
	bgra              []byte
	nrgba             *image.NRGBA
	autoConfirm       bool
	enableOverlayEdit bool
	badgeSuffix       string

	screenDC  uintptr
	brightDC  uintptr
	brightBmp uintptr
	dimDC     uintptr
	dimBmp    uintptr
	backDC    uintptr
	backBmp   uintptr
	backBits  unsafe.Pointer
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
	forceCopy   bool
	saveAfter   bool
	pinAfter    bool
	scrollAfter bool
	skipHistory bool
	panicErr    error

	// 桌面直编标注与工具条状态
	editMode       bool
	activeTool     string
	strokeColor    string
	strokeWidth    int
	shapes          []overlayShape
	undoStack       [][]overlayShape
	redoStack       [][]overlayShape
	dragBeforeSnap  []overlayShape
	hasDragSnap     bool
	draftShape      *overlayShape
	drawingShape    bool
	isDraggingShape bool
	draggingShape   int
	dragShapeLast   winPoint
	dragShapeMoved  bool
	selectedIdx     int
	hoveredIdx      int

	resizingHandle int
	resizeOrigRect image.Rectangle
	hoveredTbID    string
	hoveredTbWidth int

	// 浮动原生 EDIT 文字框状态（支持中文 IME）
	editHwnd       uintptr
	editOrigProc   uintptr
	editFont       uintptr
	editBrush      uintptr
	editRect       image.Rectangle
	isEditingText  bool
	editingTextIdx int
}

var (
	overlayRunMu    sync.Mutex
	activeOverlayMu sync.Mutex
	activeOverlay   *overlaySession
	overlayWndProc  uintptr
	overlayEditProc uintptr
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

	overlayEditProc = syscall.NewCallback(func(hwnd, msg, wparam, lparam uintptr) uintptr {
		activeOverlayMu.Lock()
		s := activeOverlay
		activeOverlayMu.Unlock()
		if s == nil || s.editOrigProc == 0 {
			ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wparam, lparam)
			return ret
		}
		switch uint32(msg) {
		case wmKeyDown:
			switch wparam {
			case vkReturn:
				shiftDown, _, _ := procGetKeyState.Call(vkShift)
				if (uint16(shiftDown) & 0x8000) == 0 {
					s.commitTextEditor(true)
					return 0
				}
			case vkEscape:
				s.cancelTextEditor()
				return 0
			}
		}
		ret, _, _ := procCallWindowProcW.Call(s.editOrigProc, hwnd, msg, wparam, lparam)
		return ret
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
		vx:             vx,
		vy:             vy,
		vw:             vw,
		vh:             vh,
		bgra:           bgra,
		nrgba:          nrgba,
		autoConfirm:    autoConfirm,
		badgeSuffix:    badgeSuffix,
		activeTool:     annoSelect,
		strokeColor:    overlayPalette[0],
		strokeWidth:    4,
		draggingShape:  -1,
		selectedIdx:    -1,
		hoveredIdx:     -1,
		editingTextIdx: -1,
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

type overlayCaptureOutcome struct {
	absRect     image.Rectangle
	cropped     *image.NRGBA
	cancelled   bool
	forceCopy   bool
	saveAfter   bool
	pinAfter    bool
	scrollAfter bool
	skipHistory bool
}

func captureRegionWithOverlayOutcome(ctx context.Context, setCancel func(func()), p *Payload) (*overlayCaptureOutcome, error) {
	overlayRunMu.Lock()
	defer overlayRunMu.Unlock()

	vx, vy, vw, vh := getVirtualScreenBounds()
	bgra, nrgba, err := captureRectBGRA(vx, vy, vw, vh)
	if err != nil {
		return nil, err
	}

	initColor := overlayPalette[0]
	if len(p.Color) == 7 && p.Color[0] == '#' {
		initColor = p.Color
	}
	initWidth := p.StrokeWidth
	if initWidth != 2 && initWidth != 4 && initWidth != 6 {
		initWidth = 4
	}

	s := &overlaySession{
		vx:                vx,
		vy:                vy,
		vw:                vw,
		vh:                vh,
		bgra:              bgra,
		nrgba:             nrgba,
		autoConfirm:       p.AutoConfirm,
		enableOverlayEdit: p.OverlayEdit,
		activeTool:        annoSelect,
		strokeColor:       initColor,
		strokeWidth:       initWidth,
		draggingShape:     -1,
		selectedIdx:       -1,
		hoveredIdx:        -1,
		editingTextIdx:    -1,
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
		return nil, runErr
	}
	if !confirmed || rect.Empty() {
		return &overlayCaptureOutcome{cancelled: true}, nil
	}

	cropped := s.bakeAnnotatedSelection()
	if cropped == nil {
		cropped = cropNRGBA(nrgba, rect)
	}
	absRect := image.Rect(vx+rect.Min.X, vy+rect.Min.Y, vx+rect.Max.X, vy+rect.Max.Y)
	return &overlayCaptureOutcome{
		absRect:     absRect,
		cropped:     cropped,
		forceCopy:   s.forceCopy,
		saveAfter:   s.saveAfter,
		pinAfter:    s.pinAfter,
		scrollAfter: s.scrollAfter,
		skipHistory: s.skipHistory,
	}, nil
}

func captureRegionWithPayload(ctx context.Context, setCancel func(func()), p *Payload) (*CaptureResult, bool, bool, error) {
	out, err := captureRegionWithOverlayOutcome(ctx, setCancel, p)
	if err != nil {
		return nil, false, false, err
	}
	if out.cancelled || out.cropped == nil {
		return &CaptureResult{Cancelled: true}, false, false, nil
	}
	if out.scrollAfter {
		res, scrollErr := captureScrollForRegion(ctx, setCancel, out.absRect, out.cropped, p.ScrollMode)
		return res, false, false, scrollErr
	}
	pinned := false
	if out.pinAfter {
		if pinErr := pinImageNative(out.cropped, out.absRect.Min.X-1, out.absRect.Min.Y-1); pinErr == nil {
			pinned = true
		}
	}

	// 直接复制/贴图等静默动作：直接写入剪贴板且不回传工具箱（省去 PNG Base64 编码，且不弹出/写入工具箱）
	if out.skipHistory {
		copied := false
		if out.forceCopy {
			if copyErr := writeImageToClipboardNative(out.cropped); copyErr == nil {
				copied = true
			}
		}
		return &CaptureResult{
			Cancelled:       false,
			Width:           out.absRect.Dx(),
			Height:          out.absRect.Dy(),
			X:               out.absRect.Min.X,
			Y:               out.absRect.Min.Y,
			ClipboardCopied: copied,
			Pinned:          pinned,
			SkipHistory:     true,
		}, false, false, nil
	}

	dataURL, err := encodeNRGBAToDataURL(out.cropped)
	if err != nil {
		return nil, false, false, err
	}
	return &CaptureResult{
		Cancelled: false,
		DataURL:   dataURL,
		Width:     out.absRect.Dx(),
		Height:    out.absRect.Dy(),
		X:         out.absRect.Min.X,
		Y:         out.absRect.Min.Y,
		Pinned:    pinned,
	}, out.forceCopy, out.saveAfter, nil
}

func captureRegionWithOverlay(ctx context.Context, setCancel func(func()), autoConfirm bool) (*CaptureResult, error) {
	res, _, _, err := captureRegionWithPayload(ctx, setCancel, &Payload{AutoConfirm: autoConfirm})
	return res, err
}

func (s *overlaySession) initGDI() error {
	s.screenDC, _, _ = procGetDC.Call(0)
	if s.screenDC == 0 {
		return fmt.Errorf("无法获取屏幕 DC")
	}

	var err error
	s.brightDC, s.brightBmp, _, err = createDIBWithBits(s.screenDC, s.vw, s.vh, s.bgra)
	if err != nil {
		return err
	}

	dimmed := make([]byte, len(s.bgra))
	for i := 0; i < len(s.bgra); i += 4 {
		dimmed[i+0] = uint8(int(s.bgra[i+0]) * 48 / 100)
		dimmed[i+1] = uint8(int(s.bgra[i+1]) * 48 / 100)
		dimmed[i+2] = uint8(int(s.bgra[i+2]) * 48 / 100)
		dimmed[i+3] = 255
	}
	s.dimDC, s.dimBmp, _, err = createDIBWithBits(s.screenDC, s.vw, s.vh, dimmed)
	if err != nil {
		return err
	}

	s.backDC, s.backBmp, s.backBits, err = createDIBWithBits(s.screenDC, s.vw, s.vh, nil)
	if err != nil {
		return err
	}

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
	s.destroyTextEditorWnd()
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
		s.screenDC = 0
	}
	s.backBits = nil
}

func createDIBWithPixels(refDC uintptr, w, h int, pixels []byte) (uintptr, uintptr, error) {
	dc, bmp, _, err := createDIBWithBits(refDC, w, h, pixels)
	return dc, bmp, err
}

func createDIBWithBits(refDC uintptr, w, h int, pixels []byte) (uintptr, uintptr, unsafe.Pointer, error) {
	dc, _, _ := procCreateCompatibleDC.Call(refDC)
	if dc == 0 {
		return 0, 0, nil, fmt.Errorf("CreateCompatibleDC 失败")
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
		return 0, 0, nil, fmt.Errorf("CreateDIBSection 失败: %w", err)
	}
	procSelectObject.Call(dc, bmp)
	if len(pixels) > 0 {
		dst := unsafe.Slice((*byte)(bits), len(pixels))
		copy(dst, pixels)
	}
	return dc, bmp, bits, nil
}

func (s *overlaySession) runLoop(ctx context.Context, setCancel func(func())) (image.Rectangle, bool, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// 保证零值构造的 overlaySession 也有安全的未选中哨兵值
	if !s.editMode {
		s.selectedIdx = -1
		s.hoveredIdx = -1
		s.draggingShape = -1
		s.editingTextIdx = -1
		s.isDraggingShape = false
		s.isEditingText = false
		if s.activeTool == "" {
			s.activeTool = annoSelect
		}
		if s.strokeColor == "" {
			s.strokeColor = overlayPalette[0]
		}
		if s.strokeWidth == 0 {
			s.strokeWidth = 4
		}
	}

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
		s.updateCursor(s.curPt)
		return 1

	case wmCtlColorEdit:
		if lparam == s.editHwnd && s.editHwnd != 0 {
			c := parseHexColor(s.strokeColor)
			colorRef := uintptr(uint32(c.B)<<16 | uint32(c.G)<<8 | uint32(c.R))
			procSetTextColor.Call(wparam, colorRef)
			bgColorRef := uintptr(0x002A170F) // #0F172A 深色衬底
			if strings.EqualFold(s.strokeColor, "#0f172a") {
				bgColorRef = uintptr(0x00FFFFFF)
			}
			procSetBkColor.Call(wparam, bgColorRef)
			return s.editBrush
		}

	case wmCommand:
		notifyCode := uint16((wparam >> 16) & 0xFFFF)
		if lparam == s.editHwnd && s.editHwnd != 0 && notifyCode == enChange {
			s.resizeTextEditor()
			procInvalidateRect.Call(hwnd, 0, 0)
		}

	case wmKeyDown:
		return s.handleKeyDown(hwnd, wparam)

	case wmRButtonUp:
		if s.editHwnd != 0 {
			s.cancelTextEditor()
			return 0
		}
		if s.editMode && s.selectedIdx >= 0 {
			s.selectedIdx = -1
			procInvalidateRect.Call(hwnd, 0, 0)
			return 0
		}
		s.cancelled = true
		procDestroyWindow.Call(hwnd)
		return 0

	case wmLButtonDown:
		return s.handleLButtonDown(hwnd, pointFromLParam(lparam))

	case wmMouseMove:
		return s.handleMouseMove(hwnd, pointFromLParam(lparam))

	case wmLButtonUp:
		return s.handleLButtonUp(hwnd, pointFromLParam(lparam))

	case wmLButtonDblClk:
		return s.handleLButtonDblClk(hwnd, pointFromLParam(lparam))

	case wmPaint:
		s.paint(hwnd)
		return 0

	case wmClose:
		s.destroyTextEditorWnd()
		s.cancelled = true
		procDestroyWindow.Call(hwnd)
		return 0

	case wmDestroy:
		s.destroyTextEditorWnd()
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wparam, lparam)
	return ret
}

func (s *overlaySession) handleKeyDown(hwnd uintptr, vk uintptr) uintptr {
	ctrlState, _, _ := procGetKeyState.Call(vkControl)
	shiftState, _, _ := procGetKeyState.Call(vkShift)
	ctrlDown := (uint16(ctrlState) & 0x8000) != 0
	shiftDown := (uint16(shiftState) & 0x8000) != 0

	if ctrlDown && s.editMode {
		switch vk {
		case 'Z':
			if shiftDown {
				s.redoAnnotation()
			} else {
				s.undoAnnotation()
			}
			procInvalidateRect.Call(hwnd, 0, 0)
			return 0
		case 'Y':
			s.redoAnnotation()
			procInvalidateRect.Call(hwnd, 0, 0)
			return 0
		case 'C':
			s.commitTextEditor(true)
			s.forceCopy = true
			s.skipHistory = true
			s.confirmed = true
			procDestroyWindow.Call(hwnd)
			return 0
		case 'S':
			s.commitTextEditor(true)
			s.saveAfter = true
			s.confirmed = true
			procDestroyWindow.Call(hwnd)
			return 0
		case 'P':
			s.commitTextEditor(true)
			s.pinAfter = true
			s.skipHistory = true
			s.confirmed = true
			procDestroyWindow.Call(hwnd)
			return 0
		case 'L':
			if s.selRect.Dx() >= 24 && s.selRect.Dy() >= 24 {
				s.commitTextEditor(true)
				s.scrollAfter = true
				s.confirmed = true
				procDestroyWindow.Call(hwnd)
			}
			return 0
		}
	}

	switch vk {
	case vkEscape:
		if s.editHwnd != 0 {
			s.cancelTextEditor()
			return 0
		}
		if s.editMode && s.selectedIdx >= 0 {
			s.selectedIdx = -1
			procInvalidateRect.Call(hwnd, 0, 0)
			return 0
		}
		s.cancelled = true
		procDestroyWindow.Call(hwnd)
		return 0

	case vkReturn, vkSpace:
		if vk == vkReturn && s.hasSel && !s.selRect.Empty() {
			s.commitTextEditor(true)
			if s.editMode {
				s.forceCopy = true
				s.skipHistory = true
			}
			s.confirmed = true
			procDestroyWindow.Call(hwnd)
			return 0
		}
		if vk == vkSpace && !s.editMode && s.hasSel && !s.selRect.Empty() {
			s.confirmed = true
			procDestroyWindow.Call(hwnd)
			return 0
		}

	case vkDelete, vkBack:
		if s.editMode {
			target := s.selectedIdx
			if target < 0 {
				target = s.hoveredIdx
			}
			if target >= 0 && s.deleteShapeAt(target) {
				procInvalidateRect.Call(hwnd, 0, 0)
			}
			return 0
		}
	}

	if dx, dy, ok := isArrowKey(vk); ok && s.hasSel && !s.selRect.Empty() {
		step := 1
		if shiftDown {
			step = 10
		}
		if s.editMode && s.selectedIdx >= 0 && s.selectedIdx < len(s.shapes) {
			s.pushUndoSnapshot()
			moveShapeBy(&s.shapes[s.selectedIdx], float64(dx*step), float64(dy*step))
			procInvalidateRect.Call(hwnd, 0, 0)
			return 0
		}
		w, h := s.selRect.Dx(), s.selRect.Dy()
		nx := clampInt(s.selRect.Min.X+dx*step, 0, s.vw-w)
		ny := clampInt(s.selRect.Min.Y+dy*step, 0, s.vh-h)
		s.selRect = image.Rect(nx, ny, nx+w, ny+h)
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}
	return 0
}

func (s *overlaySession) handleLButtonDown(hwnd uintptr, pt winPoint) uintptr {
	s.curPt = pt

	if s.editHwnd != 0 {
		if !image.Pt(int(pt.X), int(pt.Y)).In(s.editRect) {
			s.commitTextEditor(true)
			if it, inTb := s.hitTestToolbar(pt); inTb {
				if it != nil {
					s.handleToolbarAction(it, hwnd)
				}
				return 0
			}
			// 刚点击空白提交文字框后先落笔呈现文字，不立即弹出新空框
			return 0
		}
	}

	if s.editMode {
		if it, inTb := s.hitTestToolbar(pt); inTb {
			if it != nil {
				s.handleToolbarAction(it, hwnd)
			}
			return 0
		}
		if h := s.hitTestResizeHandle(pt); h != handleNone {
			s.resizingHandle = h
			s.resizeOrigRect = s.selRect
			procSetCapture.Call(hwnd)
			procInvalidateRect.Call(hwnd, 0, 0)
			return 0
		}
		if s.hasSel && s.pointInSel(pt) {
			hit := hitTestOverlayShape(s.shapes, s.backDC, float64(pt.X), float64(pt.Y))
			if hit >= 0 && s.activeTool != annoMosaic {
				s.selectedIdx = hit
				s.draggingShape = hit
				s.isDraggingShape = true
				s.dragShapeLast = pt
				s.dragShapeMoved = false
				s.beginDragSnap()
				procSetCapture.Call(hwnd)
				procInvalidateRect.Call(hwnd, 0, 0)
				return 0
			}
			s.selectedIdx = -1
			switch s.activeTool {
			case annoSelect:
				s.moving = true
				s.moveOffX = pt.X - int32(s.selRect.Min.X)
				s.moveOffY = pt.Y - int32(s.selRect.Min.Y)
				procSetCapture.Call(hwnd)
			case annoText:
				s.openTextEditor(int(pt.X), int(pt.Y), -1)
				return 0
			case annoStep:
				s.pushUndoSnapshot()
				s.shapes = append(s.shapes, overlayShape{
					Type:   annoStep,
					X1:     float64(pt.X),
					Y1:     float64(pt.Y),
					Color:  s.strokeColor,
					Width:  s.strokeWidth,
					Number: s.nextStepNumber(),
				})
				s.selectedIdx = len(s.shapes) - 1
			case annoPen:
				s.drawingShape = true
				s.draftShape = &overlayShape{
					Type:   annoPen,
					Color:  s.strokeColor,
					Width:  s.strokeWidth,
					Points: []winPointF{{X: float64(pt.X), Y: float64(pt.Y)}},
				}
				procSetCapture.Call(hwnd)
			default:
				s.drawingShape = true
				s.draftShape = &overlayShape{
					Type:  s.activeTool,
					Color: s.strokeColor,
					Width: s.strokeWidth,
					X1:    float64(pt.X),
					Y1:    float64(pt.Y),
					X2:    float64(pt.X),
					Y2:    float64(pt.Y),
				}
				procSetCapture.Call(hwnd)
			}
			procInvalidateRect.Call(hwnd, 0, 0)
			return 0
		}
		if s.selectedIdx >= 0 {
			s.selectedIdx = -1
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	}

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
}

func (s *overlaySession) handleMouseMove(hwnd uintptr, pt winPoint) uintptr {
	s.curPt = pt

	if s.resizingHandle != handleNone {
		s.applyResizeHandle(s.resizingHandle, pt)
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	if s.isDraggingShape && s.draggingShape >= 0 && s.draggingShape < len(s.shapes) {
		dx := float64(pt.X - s.dragShapeLast.X)
		dy := float64(pt.Y - s.dragShapeLast.Y)
		if dx != 0 || dy != 0 {
			moveShapeBy(&s.shapes[s.draggingShape], dx, dy)
			s.dragShapeLast = pt
			s.dragShapeMoved = true
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	}

	if s.drawingShape && s.draftShape != nil {
		if s.draftShape.Type == annoPen {
			n := len(s.draftShape.Points)
			if n == 0 || math.Hypot(float64(pt.X)-s.draftShape.Points[n-1].X, float64(pt.Y)-s.draftShape.Points[n-1].Y) >= 1.5 {
				s.draftShape.Points = append(s.draftShape.Points, winPointF{X: float64(pt.X), Y: float64(pt.Y)})
			}
		} else {
			s.draftShape.X2 = float64(pt.X)
			s.draftShape.Y2 = float64(pt.Y)
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	if s.dragging {
		s.selRect = normalizeRect(s.startPt, pt, s.vw, s.vh)
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	if s.moving {
		w, h := s.selRect.Dx(), s.selRect.Dy()
		nx := clampInt(int(pt.X-s.moveOffX), 0, s.vw-w)
		ny := clampInt(int(pt.Y-s.moveOffY), 0, s.vh-h)
		s.selRect = image.Rect(nx, ny, nx+w, ny+h)
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	if s.editMode {
		needPaint := false
		it, inTb := s.hitTestToolbar(pt)
		newTbID, newTbW := "", 0
		if inTb && it != nil && it.enabled {
			newTbID = it.id
			if it.kind == "width" {
				newTbW = it.valInt
			}
		}
		if newTbID != s.hoveredTbID || newTbW != s.hoveredTbWidth {
			s.hoveredTbID = newTbID
			s.hoveredTbWidth = newTbW
			needPaint = true
		}

		newHover := -1
		if !inTb && s.hasSel && s.pointInSel(pt) && s.hitTestResizeHandle(pt) == handleNone {
			newHover = hitTestOverlayShape(s.shapes, s.backDC, float64(pt.X), float64(pt.Y))
		}
		if newHover != s.hoveredIdx {
			s.hoveredIdx = newHover
			needPaint = true
		}
		s.updateCursor(pt)
		if needPaint {
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	}

	procInvalidateRect.Call(hwnd, 0, 0)
	return 0
}

func (s *overlaySession) handleLButtonUp(hwnd uintptr, pt winPoint) uintptr {
	s.curPt = pt

	if s.resizingHandle != handleNone {
		s.resizingHandle = handleNone
		procReleaseCapture.Call()
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	if s.isDraggingShape {
		s.isDraggingShape = false
		s.draggingShape = -1
		s.commitDragSnap(s.dragShapeMoved)
		s.dragShapeMoved = false
		procReleaseCapture.Call()
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	if s.drawingShape {
		s.drawingShape = false
		procReleaseCapture.Call()
		draft := s.draftShape
		s.draftShape = nil
		if draft != nil {
			valid := false
			if draft.Type == annoPen {
				valid = len(draft.Points) >= 2
			} else {
				valid = math.Hypot(draft.X2-draft.X1, draft.Y2-draft.Y1) >= 4
			}
			if valid {
				s.pushUndoSnapshot()
				s.shapes = append(s.shapes, *draft)
				s.selectedIdx = len(s.shapes) - 1
			}
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	if s.dragging {
		s.dragging = false
		procReleaseCapture.Call()
		s.selRect = normalizeRect(s.startPt, pt, s.vw, s.vh)
		if s.selRect.Dx() < 4 || s.selRect.Dy() < 4 {
			s.hasSel = false
			s.selRect = image.Rectangle{}
		} else if s.enableOverlayEdit {
			s.editMode = true
			s.updateCursor(pt)
		} else if s.autoConfirm {
			s.confirmed = true
			procDestroyWindow.Call(hwnd)
			return 0
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	if s.moving {
		s.moving = false
		procReleaseCapture.Call()
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	return 0
}

func (s *overlaySession) handleLButtonDblClk(hwnd uintptr, pt winPoint) uintptr {
	if s.editMode {
		if _, inTb := s.hitTestToolbar(pt); inTb {
			return 0
		}
		if s.hasSel && s.pointInSel(pt) {
			if txtIdx := s.findTextShapeAt(float64(pt.X), float64(pt.Y)); txtIdx >= 0 {
				s.activeTool = annoText
				s.openTextEditor(0, 0, txtIdx)
				return 0
			}
			if s.activeTool == annoSelect {
				s.confirmed = true
				procDestroyWindow.Call(hwnd)
				return 0
			}
		}
		return 0
	}
	if s.hasSel && !s.selRect.Empty() {
		s.confirmed = true
		procDestroyWindow.Call(hwnd)
	}
	return 0
}

func (s *overlaySession) openTextEditor(x, y, existingIdx int) {
	s.destroyTextEditorWnd()
	initVal := ""
	if existingIdx >= 0 && existingIdx < len(s.shapes) && s.shapes[existingIdx].Type == annoText {
		sh := s.shapes[existingIdx]
		s.editingTextIdx = existingIdx
		s.selectedIdx = existingIdx
		x = int(math.Round(sh.X1))
		y = int(math.Round(sh.Y1))
		initVal = strings.ReplaceAll(sh.Text, "\n", "\r\n")
		if sh.Color != "" {
			s.strokeColor = sh.Color
		}
		if sh.Width > 0 {
			s.strokeWidth = sh.Width
		}
	} else {
		s.editingTextIdx = -1
	}

	fontPx := textFontSizeForWidth(s.strokeWidth)
	w, h := 160, fontPx+12
	if initVal != "" && s.backDC != 0 {
		mw, mh := measureTextGdip(s.backDC, strings.ReplaceAll(initVal, "\r\n", "\n"), "Microsoft YaHei UI", fontPx, true)
		if mw+20 > w {
			w = mw + 20
		}
		if mh+10 > h {
			h = mh + 10
		}
	}
	maxX := max(s.selRect.Min.X, s.selRect.Max.X-w)
	maxY := max(s.selRect.Min.Y, s.selRect.Max.Y-h)
	x = clampInt(x, s.selRect.Min.X, maxX)
	y = clampInt(y, s.selRect.Min.Y, maxY)
	s.editRect = image.Rect(x, y, x+w, y+h)

	hInst, _, _ := procGetModuleHandleW.Call(0)
	cls, _ := syscall.UTF16PtrFromString("EDIT")
	empty, _ := syscall.UTF16PtrFromString(initVal)
	eh, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(empty)),
		wsChild|wsVisible|esMultiline|esAutoHScroll|esAutoVScroll|esWantReturn,
		uintptr(int32(x)), uintptr(int32(y)), uintptr(int32(w)), uintptr(int32(h)),
		s.hwnd, 0, hInst, 0,
	)
	if eh == 0 {
		s.editingTextIdx = -1
		return
	}
	s.editHwnd = eh

	fontName, _ := syscall.UTF16PtrFromString("Microsoft YaHei UI")
	s.editFont, _, _ = procCreateFontW.Call(
		uintptr(^uint32(fontPx-1)), 0, 0, 0, 700, 0, 0, 0, 1, 0, 0, 4, 0,
		uintptr(unsafe.Pointer(fontName)),
	)
	if s.editFont != 0 {
		procSendMessageW.Call(eh, 0x0030, s.editFont, 1) // WM_SETFONT
	}
	bgColorRef := uintptr(0x002A170F)
	if strings.EqualFold(s.strokeColor, "#0f172a") {
		bgColorRef = uintptr(0x00FFFFFF)
	}
	s.editBrush, _, _ = procCreateSolidBrush.Call(bgColorRef)

	orig, _, _ := procSetWindowLongPtrW.Call(eh, gwlWndProc, overlayEditProc)
	s.editOrigProc = orig

	procShowWindow.Call(eh, swShow)
	procSetFocus.Call(eh)
	if initVal != "" {
		procSendMessageW.Call(eh, 0x00B1, uintptr(len(initVal)), uintptr(len(initVal))) // EM_SETSEL 末尾
	}
	procInvalidateRect.Call(s.hwnd, 0, 0)
}

func (s *overlaySession) resizeTextEditor() {
	if s.editHwnd == 0 || s.backDC == 0 {
		return
	}
	txt := s.readEditControlText()
	norm := strings.ReplaceAll(txt, "\r\n", "\n")
	fontPx := textFontSizeForWidth(s.strokeWidth)
	mw, mh := measureTextGdip(s.backDC, norm, "Microsoft YaHei UI", fontPx, true)
	w := max(140, mw+26)
	h := max(fontPx+12, mh+10)
	maxW := max(80, s.selRect.Max.X-s.editRect.Min.X-4)
	maxH := max(fontPx+12, s.selRect.Max.Y-s.editRect.Min.Y-4)
	if w > maxW {
		w = maxW
	}
	if h > maxH {
		h = maxH
	}
	s.editRect = image.Rect(s.editRect.Min.X, s.editRect.Min.Y, s.editRect.Min.X+w, s.editRect.Min.Y+h)
	procMoveWindow.Call(s.editHwnd, uintptr(int32(s.editRect.Min.X)), uintptr(int32(s.editRect.Min.Y)), uintptr(int32(w)), uintptr(int32(h)), 1)
}

func (s *overlaySession) readEditControlText() string {
	if s.editHwnd == 0 {
		return ""
	}
	n, _, _ := procGetWindowTextLengthW.Call(s.editHwnd)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+2)
	got, _, _ := procGetWindowTextW.Call(s.editHwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if got == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:got])
}

func (s *overlaySession) commitTextEditor(apply bool) {
	if s.editHwnd == 0 {
		return
	}
	raw := s.readEditControlText()
	editIdx := s.editingTextIdx
	posX := float64(s.editRect.Min.X)
	posY := float64(s.editRect.Min.Y)
	s.destroyTextEditorWnd()

	norm := strings.ReplaceAll(raw, "\r\n", "\n")
	trimmed := strings.TrimSpace(norm)
	if apply && trimmed != "" {
		fontPx := textFontSizeForWidth(s.strokeWidth)
		tw, th := measureTextGdip(s.backDC, norm, "Microsoft YaHei UI", fontPx, true)
		if editIdx >= 0 && editIdx < len(s.shapes) && s.shapes[editIdx].Type == annoText {
			s.pushUndoSnapshot()
			s.shapes[editIdx].Text = norm
			s.shapes[editIdx].Color = s.strokeColor
			s.shapes[editIdx].Width = s.strokeWidth
			s.shapes[editIdx].TextW = tw
			s.shapes[editIdx].TextH = th
			s.selectedIdx = editIdx
		} else {
			s.pushUndoSnapshot()
			s.shapes = append(s.shapes, overlayShape{
				Type:   annoText,
				X1:     posX,
				Y1:     posY,
				Text:   norm,
				Color:  s.strokeColor,
				Width:  s.strokeWidth,
				TextW:  tw,
				TextH:  th,
			})
			s.selectedIdx = len(s.shapes) - 1
		}
	}
	if s.hwnd != 0 {
		procSetFocus.Call(s.hwnd)
		procInvalidateRect.Call(s.hwnd, 0, 0)
	}
}

func (s *overlaySession) cancelTextEditor() {
	if s.editHwnd == 0 {
		return
	}
	s.destroyTextEditorWnd()
	if s.hwnd != 0 {
		procSetFocus.Call(s.hwnd)
		procInvalidateRect.Call(s.hwnd, 0, 0)
	}
}

func (s *overlaySession) destroyTextEditorWnd() {
	if s.editHwnd != 0 {
		if s.editOrigProc != 0 {
			procSetWindowLongPtrW.Call(s.editHwnd, gwlWndProc, s.editOrigProc)
			s.editOrigProc = 0
		}
		procDestroyWindow.Call(s.editHwnd)
		s.editHwnd = 0
	}
	if s.editFont != 0 {
		procDeleteObject.Call(s.editFont)
		s.editFont = 0
	}
	if s.editBrush != 0 {
		procDeleteObject.Call(s.editBrush)
		s.editBrush = 0
	}
	s.editingTextIdx = -1
	s.editRect = image.Rectangle{}
}

func (s *overlaySession) paint(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	// 1. 拷贝整屏暗化背景到 backDC
	procBitBlt.Call(s.backDC, 0, 0, uintptr(s.vw), uintptr(s.vh), s.dimDC, 0, 0, srccopy)

	buf := unsafe.Slice((*byte)(s.backBits), s.vw*s.vh*4)

	// 2. 若有选区，贴回原亮度区域 + 渲染标注 + 描边与缩放句柄
	if s.hasSel && !s.selRect.Empty() {
		r := s.selRect
		procBitBlt.Call(
			s.backDC,
			uintptr(r.Min.X), uintptr(r.Min.Y), uintptr(r.Dx()), uintptr(r.Dy()),
			s.brightDC,
			uintptr(r.Min.X), uintptr(r.Min.Y),
			srccopy,
		)

		// 在选区内绘制实时标注图层（严格裁剪到 selRect）
		if len(s.shapes) > 0 || s.draftShape != nil {
			s.renderAnnotations(s.backDC, buf, s.vw, s.vh, r, r, 0, 0, false)
		}

		// 若有打开中的浮动 EDIT 输入框，在周围画天蓝色虚线框提示边界
		if s.editHwnd != 0 && !s.editRect.Empty() {
			strokeDashedRectAA(buf, s.vw, s.vh, image.Rect(0, 0, s.vw, s.vh), image.Rect(s.editRect.Min.X-1, s.editRect.Min.Y-1, s.editRect.Max.X+1, s.editRect.Max.Y+1), overlayColor{R: 56, G: 189, B: 248, A: 240})
		}

		hollowBrush, _, _ := procGetStockObject.Call(nullBrush)
		oldBrush, _, _ := procSelectObject.Call(s.backDC, hollowBrush)
		oldPen, _, _ := procSelectObject.Call(s.backDC, s.penBorder)
		procRectangle.Call(s.backDC, uintptr(r.Min.X), uintptr(r.Min.Y), uintptr(r.Max.X), uintptr(r.Max.Y))
		procSelectObject.Call(s.backDC, oldPen)
		procSelectObject.Call(s.backDC, oldBrush)

		// 8 方向缩放控制点
		if !s.dragging && (s.editMode || !s.autoConfirm) {
			fullClip := image.Rect(0, 0, s.vw, s.vh)
			handles := s.getResizeHandleRects()
			for i := handleNW; i <= handleW; i++ {
				hr := handles[i]
				fillRectBGRA(buf, s.vw, s.vh, fullClip, hr, overlayColor{R: 255, G: 255, B: 255, A: 255})
				strokeRectAA(buf, s.vw, s.vh, fullClip, float64(hr.Min.X), float64(hr.Min.Y), float64(hr.Dx()), float64(hr.Dy()), 1.2, overlayColor{R: 56, G: 189, B: 248, A: 255})
			}
		}

		infoText := fmt.Sprintf(" %d × %d px ", r.Dx(), r.Dy())
		if s.badgeSuffix != "" {
			infoText += s.badgeSuffix
		} else if !s.editMode && !s.autoConfirm && !s.dragging {
			infoText += "· 双击/Enter确认 · 右键/Esc取消 "
		}
		s.drawBadge(s.backDC, r.Min.X, r.Min.Y-26, infoText)
	}

	// 3. 尚未进入桌面编辑时，在光标旁绘制放大镜；进入编辑态后绘制悬浮标注工具条
	if s.editMode {
		s.paintToolbar(s.backDC)
	} else {
		s.drawLoupe(s.backDC, int(s.curPt.X), int(s.curPt.Y))
	}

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
	bgBrush, _, _ := procCreateSolidBrush.Call(0x001E1711)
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

	bgBrush, _, _ := procCreateSolidBrush.Call(0x0018120E)
	outer := winRect{Left: int32(lx - 1), Top: int32(ly - 1), Right: int32(lx + loupeSize + 1), Bottom: int32(ly + loupeSize + infoH + 1)}
	procFillRect.Call(dc, uintptr(unsafe.Pointer(&outer)), bgBrush)
	procDeleteObject.Call(bgBrush)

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

	midX := lx + loupeSize/2
	midY := ly + loupeSize/2
	oldPen, _, _ := procSelectObject.Call(dc, s.penBorder)
	procMoveToEx.Call(dc, uintptr(lx), uintptr(midY), 0)
	procLineTo.Call(dc, uintptr(lx+loupeSize), uintptr(midY))
	procMoveToEx.Call(dc, uintptr(midX), uintptr(ly), 0)
	procLineTo.Call(dc, uintptr(midX), uintptr(ly+loupeSize))
	procSelectObject.Call(dc, oldPen)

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
