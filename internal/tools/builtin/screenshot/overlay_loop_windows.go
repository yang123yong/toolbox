//go:build windows

package screenshot

import (
	"context"
	"fmt"
	"image"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"unsafe"
)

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
