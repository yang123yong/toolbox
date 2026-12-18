//go:build windows

package screenshot

import (
	"context"
	"fmt"
	"image"
	"sync"
	"syscall"
	"unsafe"
)

var (
	procRegisterClassExW = modUser32.NewProc("RegisterClassExW")
	procUnregisterClassW = modUser32.NewProc("UnregisterClassW")
	procCreateWindowExW  = modUser32.NewProc("CreateWindowExW")
	procDestroyWindow    = modUser32.NewProc("DestroyWindow")
	procDefWindowProcW   = modUser32.NewProc("DefWindowProcW")
	procGetMessageW      = modUser32.NewProc("GetMessageW")
	procTranslateMessage = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW = modUser32.NewProc("DispatchMessageW")
	procPostQuitMessage  = modUser32.NewProc("PostQuitMessage")
	procPostMessageW     = modUser32.NewProc("PostMessageW")
	procInvalidateRect   = modUser32.NewProc("InvalidateRect")
	procBeginPaint       = modUser32.NewProc("BeginPaint")
	procEndPaint         = modUser32.NewProc("EndPaint")
	procLoadCursorW      = modUser32.NewProc("LoadCursorW")
	procSetCursor        = modUser32.NewProc("SetCursor")
	procSetCapture       = modUser32.NewProc("SetCapture")
	procReleaseCapture   = modUser32.NewProc("ReleaseCapture")
	procGetCursorPos     = modUser32.NewProc("GetCursorPos")
	procSetForegroundWin = modUser32.NewProc("SetForegroundWindow")
	procSetFocus         = modUser32.NewProc("SetFocus")
	procShowWindow       = modUser32.NewProc("ShowWindow")
	procUpdateWindow     = modUser32.NewProc("UpdateWindow")
	procGetModuleHandleW = modKernel32.NewProc("GetModuleHandleW")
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

	hwnd         uintptr
	dragging     bool
	moving       bool
	startPt      winPoint
	curPt        winPoint
	moveOffX     int32
	moveOffY     int32
	hasSel       bool
	selRect      image.Rectangle
	confirmed    bool
	cancelled    bool
	forceCopy    bool
	saveAfter    bool
	pinAfter     bool
	scrollAfter  bool
	silentAction bool
	panicErr     error

	// 桌面直编标注与工具条状态
	editMode        bool
	activeTool      string
	strokeColor     string
	strokeWidth     int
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
	absRect      image.Rectangle
	cropped      *image.NRGBA
	cancelled    bool
	forceCopy    bool
	saveAfter    bool
	pinAfter     bool
	scrollAfter  bool
	silentAction bool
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
		absRect:      absRect,
		cropped:      cropped,
		forceCopy:    s.forceCopy,
		saveAfter:    s.saveAfter,
		pinAfter:     s.pinAfter,
		scrollAfter:  s.scrollAfter,
		silentAction: s.silentAction,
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
	if out.silentAction {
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
			SilentAction:    true,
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
