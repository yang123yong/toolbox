//go:build windows

package screenshot

import (
	"fmt"
	"image"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

var (
	procSetLayeredWindowAttributes = modUser32.NewProc("SetLayeredWindowAttributes")
	procCreatePopupMenu            = modUser32.NewProc("CreatePopupMenu")
	procAppendMenuW                = modUser32.NewProc("AppendMenuW")
	procTrackPopupMenu             = modUser32.NewProc("TrackPopupMenu")
	procDestroyMenu                = modUser32.NewProc("DestroyMenu")
	procSetStretchBltMode          = modGdi32.NewProc("SetStretchBltMode")
)

const (
	wsExLayered  = 0x00080000
	lwaAlpha     = 0x00000002
	halftoneMode = 4

	wmMouseWheel = 0x020A

	hwndTopmost   = ^uintptr(0) // (HWND)-1
	hwndNoTopmost = ^uintptr(1) // (HWND)-2

	mfString     = 0x00000000
	mfSeparator  = 0x00000800
	tpmReturnCmd = 0x0100
	tpmRightBtn  = 0x0002

	pinMenuCopy      = 1001
	pinMenuResetSize = 1002
	pinMenuTopmost   = 1003
	pinMenuAlpha100  = 1010
	pinMenuAlpha75   = 1011
	pinMenuAlpha45   = 1012
	pinMenuCloseOne  = 1020
	pinMenuCloseAll  = 1021
)

type pinSession struct {
	img     *image.NRGBA
	bgra    []byte
	srcW    int
	srcH    int
	winX    int
	winY    int
	scale   float64
	alpha   uint8
	topmost bool

	screenDC  uintptr
	srcDC     uintptr
	srcBmp    uintptr
	penBorder uintptr
	penMuted  uintptr

	hwnd            uintptr
	dragging        bool
	dragStartCursor winPoint
	dragStartWinX   int
	dragStartWinY   int
	panicErr        error
}

var (
	pinSessionsMu sync.RWMutex
	pinSessions   = make(map[uintptr]*pinSession)
	pinClsOnce    sync.Once
	pinClsErr     error
	pinWndProcPtr uintptr
)

func init() {
	pinWndProcPtr = syscall.NewCallback(func(hwnd, msg, wparam, lparam uintptr) uintptr {
		pinSessionsMu.RLock()
		ps := pinSessions[hwnd]
		pinSessionsMu.RUnlock()
		if ps == nil {
			ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wparam, lparam)
			return ret
		}
		defer func() {
			if r := recover(); r != nil {
				ps.panicErr = fmt.Errorf("贴图窗口回调异常: %v", r)
				procDestroyWindow.Call(hwnd)
			}
		}()
		return ps.handleMessage(hwnd, uint32(msg), wparam, lparam)
	})
}

func ensurePinWindowClass(hInst uintptr) error {
	pinClsOnce.Do(func() {
		clsName, _ := syscall.UTF16PtrFromString("ToolboxScreenshotPinWnd")
		hCursor, _, _ := procLoadCursorW.Call(0, idcSizeAll)
		wc := wndClassExW{
			CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			Style:         csDblClks | csOwnDC,
			LpfnWndProc:   pinWndProcPtr,
			HInstance:     hInst,
			HCursor:       hCursor,
			LpszClassName: clsName,
		}
		atom, _, regErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		if atom == 0 && regErr != syscall.Errno(1410) {
			pinClsErr = fmt.Errorf("注册置顶贴图窗口类失败: %w", regErr)
		}
	})
	return pinClsErr
}

func nrgbaToTopDownBGRA(img *image.NRGBA) ([]byte, int, int) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	bgra := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		srcRow := img.Pix[(b.Min.Y+y-img.Rect.Min.Y)*img.Stride+(b.Min.X-img.Rect.Min.X)*4:]
		dstRow := bgra[y*w*4:]
		for x := 0; x < w; x++ {
			si := x * 4
			dstRow[si+0] = srcRow[si+2]
			dstRow[si+1] = srcRow[si+1]
			dstRow[si+2] = srcRow[si+0]
			dstRow[si+3] = srcRow[si+3]
		}
	}
	return bgra, w, h
}

// spawnPinWindow 启动一个独立无边框始终置顶的桌面贴图窗口（非阻塞，独立 OS 线程消息循环）
func spawnPinWindow(img *image.NRGBA, x, y int) (*pinSession, error) {
	if img == nil || img.Bounds().Empty() {
		return nil, fmt.Errorf("贴图图像为空")
	}
	ensurePerMonitorDPIAwareness()
	bgra, w, h := nrgbaToTopDownBGRA(img)

	if x == 0 && y == 0 {
		vx, vy, vw, vh := getVirtualScreenBounds()
		x = vx + max(24, (vw-w)/2)
		y = vy + max(24, (vh-h)/2)
	}

	ps := &pinSession{
		img:     img,
		bgra:    bgra,
		srcW:    w,
		srcH:    h,
		winX:    x,
		winY:    y,
		scale:   1.0,
		alpha:   255,
		topmost: true,
	}

	ready := make(chan error, 1)
	go ps.runLoop(ready)
	if err := <-ready; err != nil {
		return nil, err
	}
	return ps, nil
}

func pinImageNative(img image.Image, x, y int) error {
	if img == nil || img.Bounds().Empty() {
		return fmt.Errorf("贴图图像为空")
	}
	b := img.Bounds()
	nrgba, ok := img.(*image.NRGBA)
	if !ok {
		nrgba = image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		for py := 0; py < b.Dy(); py++ {
			for px := 0; px < b.Dx(); px++ {
				nrgba.Set(px, py, img.At(b.Min.X+px, b.Min.Y+py))
			}
		}
	}
	_, err := spawnPinWindow(nrgba, x, y)
	return err
}

func closeAllPinWindows() {
	pinSessionsMu.RLock()
	hwnds := make([]uintptr, 0, len(pinSessions))
	for hwnd := range pinSessions {
		hwnds = append(hwnds, hwnd)
	}
	pinSessionsMu.RUnlock()

	for _, hwnd := range hwnds {
		if hwnd != 0 {
			procPostMessageW.Call(hwnd, wmClose, 0, 0)
		}
	}
}

func activePinWindowCount() int {
	pinSessionsMu.RLock()
	n := len(pinSessions)
	pinSessionsMu.RUnlock()
	return n
}

func (ps *pinSession) initGDI() error {
	ps.screenDC, _, _ = procGetDC.Call(0)
	if ps.screenDC == 0 {
		return fmt.Errorf("无法获取屏幕 DC")
	}
	var err error
	ps.srcDC, ps.srcBmp, _, err = createDIBWithBits(ps.screenDC, ps.srcW, ps.srcH, ps.bgra)
	if err != nil {
		return err
	}
	ps.penBorder, _, _ = procCreatePen.Call(psSolid, 1, 0x00F8BD38) // #38BDF8 置顶天蓝边框
	ps.penMuted, _, _ = procCreatePen.Call(psSolid, 1, 0x00A09080)  // 取消置顶时的灰蓝边框
	return nil
}

func (ps *pinSession) cleanupGDI() {
	for _, obj := range []uintptr{ps.penBorder, ps.penMuted, ps.srcBmp} {
		if obj != 0 {
			procDeleteObject.Call(obj)
		}
	}
	if ps.srcDC != 0 {
		procDeleteDC.Call(ps.srcDC)
		ps.srcDC = 0
	}
	if ps.screenDC != 0 {
		procReleaseDC.Call(0, ps.screenDC)
		ps.screenDC = 0
	}
}

func (ps *pinSession) scaledSize() (int, int) {
	w := max(24, int(math.Round(float64(ps.srcW)*ps.scale)))
	h := max(24, int(math.Round(float64(ps.srcH)*ps.scale)))
	return w + 2, h + 2 // 四周保留 1px 描边
}

func (ps *pinSession) runLoop(ready chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := ps.initGDI(); err != nil {
		ps.cleanupGDI()
		ready <- err
		return
	}
	defer ps.cleanupGDI()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	if err := ensurePinWindowClass(hInst); err != nil {
		ready <- err
		return
	}

	clsName, _ := syscall.UTF16PtrFromString("ToolboxScreenshotPinWnd")
	titlePtr, _ := syscall.UTF16PtrFromString("Toolbox Pin Image")
	winW, winH := ps.scaledSize()

	hwnd, _, err := procCreateWindowExW.Call(
		wsExTopmost|wsExToolWindow|wsExLayered,
		uintptr(unsafe.Pointer(clsName)),
		uintptr(unsafe.Pointer(titlePtr)),
		wsPopup,
		uintptr(int32(ps.winX)),
		uintptr(int32(ps.winY)),
		uintptr(int32(winW)),
		uintptr(int32(winH)),
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		ready <- fmt.Errorf("创建贴图窗口失败: %w", err)
		return
	}

	pinSessionsMu.Lock()
	pinSessions[hwnd] = ps
	pinSessionsMu.Unlock()
	atomic.StoreUintptr(&ps.hwnd, hwnd)

	defer func() {
		pinSessionsMu.Lock()
		delete(pinSessions, hwnd)
		pinSessionsMu.Unlock()
		atomic.StoreUintptr(&ps.hwnd, 0)
	}()

	procSetLayeredWindowAttributes.Call(hwnd, 0, uintptr(ps.alpha), lwaAlpha)
	procShowWindow.Call(hwnd, swShowNoAct)
	procUpdateWindow.Call(hwnd)
	ready <- nil

	var msg winMsg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func (ps *pinSession) handleMessage(hwnd uintptr, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmEraseBkgnd:
		return 1

	case wmPaint:
		ps.paint(hwnd)
		return 0

	case wmLButtonDown:
		var cp winPoint
		procGetCursorPos.Call(uintptr(unsafe.Pointer(&cp)))
		ps.dragging = true
		ps.dragStartCursor = cp
		ps.dragStartWinX = ps.winX
		ps.dragStartWinY = ps.winY
		procSetFocus.Call(hwnd)
		procSetCapture.Call(hwnd)
		return 0

	case wmMouseMove:
		if ps.dragging {
			var cp winPoint
			procGetCursorPos.Call(uintptr(unsafe.Pointer(&cp)))
			ps.winX = ps.dragStartWinX + int(cp.X-ps.dragStartCursor.X)
			ps.winY = ps.dragStartWinY + int(cp.Y-ps.dragStartCursor.Y)
			procSetWindowPos.Call(hwnd, 0, uintptr(int32(ps.winX)), uintptr(int32(ps.winY)), 0, 0, swpNoSize|swpNoZOrder|swpNoActivate)
		}
		return 0

	case wmLButtonUp:
		if ps.dragging {
			ps.dragging = false
			procReleaseCapture.Call()
		}
		return 0

	case wmLButtonDblClk:
		procDestroyWindow.Call(hwnd)
		return 0

	case wmRButtonUp:
		ps.showContextMenu(hwnd)
		return 0

	case wmMouseWheel:
		delta := int16((wparam >> 16) & 0xFFFF)
		if delta == 0 {
			return 0
		}
		ctrlState, _, _ := procGetKeyState.Call(vkControl)
		if (uint16(ctrlState) & 0x8000) != 0 {
			step := 20
			if delta < 0 {
				step = -20
			}
			nextAlpha := clampInt(int(ps.alpha)+step, 55, 255)
			ps.alpha = uint8(nextAlpha)
			procSetLayeredWindowAttributes.Call(hwnd, 0, uintptr(ps.alpha), lwaAlpha)
			return 0
		}

		oldW, oldH := ps.scaledSize()
		if delta > 0 {
			ps.scale *= 1.1
		} else {
			ps.scale /= 1.1
		}
		if ps.scale > 0.96 && ps.scale < 1.04 {
			ps.scale = 1.0
		}
		ps.scale = clampFloat(ps.scale, 0.25, 4.0)
		newW, newH := ps.scaledSize()
		if newW != oldW || newH != oldH {
			// 围绕中心平滑缩放
			ps.winX -= (newW - oldW) / 2
			ps.winY -= (newH - oldH) / 2
			procSetWindowPos.Call(hwnd, 0, uintptr(int32(ps.winX)), uintptr(int32(ps.winY)), uintptr(int32(newW)), uintptr(int32(newH)), swpNoZOrder|swpNoActivate)
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0

	case wmKeyDown:
		ctrlState, _, _ := procGetKeyState.Call(vkControl)
		ctrlDown := (uint16(ctrlState) & 0x8000) != 0
		if ctrlDown && wparam == 'C' {
			_ = writeImageToClipboardNative(ps.img)
			return 0
		}
		switch wparam {
		case vkEscape:
			procDestroyWindow.Call(hwnd)
			return 0
		}

	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0

	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wparam, lparam)
	return ret
}

func (ps *pinSession) paint(hwnd uintptr) {
	var pStruct paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&pStruct)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&pStruct)))

	winW, winH := ps.scaledSize()
	imgW, imgH := winW-2, winH-2
	if imgW == ps.srcW && imgH == ps.srcH {
		procBitBlt.Call(hdc, 1, 1, uintptr(imgW), uintptr(imgH), ps.srcDC, 0, 0, srccopy)
	} else {
		procSetStretchBltMode.Call(hdc, halftoneMode)
		procStretchBlt.Call(hdc, 1, 1, uintptr(imgW), uintptr(imgH), ps.srcDC, 0, 0, uintptr(ps.srcW), uintptr(ps.srcH), srccopy)
	}

	hollowBrush, _, _ := procGetStockObject.Call(nullBrush)
	oldBrush, _, _ := procSelectObject.Call(hdc, hollowBrush)
	pen := ps.penBorder
	if !ps.topmost && ps.penMuted != 0 {
		pen = ps.penMuted
	}
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	procRectangle.Call(hdc, 0, 0, uintptr(winW), uintptr(winH))
	procSelectObject.Call(hdc, oldPen)
	procSelectObject.Call(hdc, oldBrush)
}

func (ps *pinSession) showContextMenu(hwnd uintptr) {
	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	defer procDestroyMenu.Call(hMenu)

	addItem := func(id uintptr, text string) {
		u16, _ := syscall.UTF16PtrFromString(text)
		procAppendMenuW.Call(hMenu, mfString, id, uintptr(unsafe.Pointer(u16)))
	}
	addSep := func() {
		procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)
	}

	addItem(pinMenuCopy, "复制到剪贴板 (Ctrl+C)")
	addItem(pinMenuResetSize, fmt.Sprintf("还原 100%% 尺寸 (当前 %d%%)", int(math.Round(ps.scale*100))))
	if ps.topmost {
		addItem(pinMenuTopmost, "✓ 始终置顶（点击取消置顶）")
	} else {
		addItem(pinMenuTopmost, "恢复始终置顶")
	}
	addSep()
	addItem(pinMenuAlpha100, "不透明 (100%)")
	addItem(pinMenuAlpha75, "半透明 (75%)")
	addItem(pinMenuAlpha45, "描图模式 (45%)")
	addSep()
	addItem(pinMenuCloseOne, "关闭此贴图 (Esc/双击)")
	if activePinWindowCount() > 1 {
		addItem(pinMenuCloseAll, "关闭全部贴图")
	}

	var cp winPoint
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&cp)))
	procSetForegroundWin.Call(hwnd)
	cmd, _, _ := procTrackPopupMenu.Call(hMenu, tpmReturnCmd|tpmRightBtn, uintptr(int32(cp.X)), uintptr(int32(cp.Y)), 0, hwnd, 0)

	switch cmd {
	case pinMenuCopy:
		_ = writeImageToClipboardNative(ps.img)
	case pinMenuResetSize:
		oldW, oldH := ps.scaledSize()
		ps.scale = 1.0
		newW, newH := ps.scaledSize()
		ps.winX -= (newW - oldW) / 2
		ps.winY -= (newH - oldH) / 2
		procSetWindowPos.Call(hwnd, 0, uintptr(int32(ps.winX)), uintptr(int32(ps.winY)), uintptr(int32(newW)), uintptr(int32(newH)), swpNoZOrder|swpNoActivate)
		procInvalidateRect.Call(hwnd, 0, 0)
	case pinMenuTopmost:
		ps.topmost = !ps.topmost
		zInsert := hwndNoTopmost
		if ps.topmost {
			zInsert = hwndTopmost
		}
		procSetWindowPos.Call(hwnd, zInsert, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
		procInvalidateRect.Call(hwnd, 0, 0)
	case pinMenuAlpha100:
		ps.alpha = 255
		procSetLayeredWindowAttributes.Call(hwnd, 0, uintptr(ps.alpha), lwaAlpha)
	case pinMenuAlpha75:
		ps.alpha = 191
		procSetLayeredWindowAttributes.Call(hwnd, 0, uintptr(ps.alpha), lwaAlpha)
	case pinMenuAlpha45:
		ps.alpha = 115
		procSetLayeredWindowAttributes.Call(hwnd, 0, uintptr(ps.alpha), lwaAlpha)
	case pinMenuCloseOne:
		procDestroyWindow.Call(hwnd)
	case pinMenuCloseAll:
		closeAllPinWindows()
	}
}
