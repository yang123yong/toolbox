//go:build windows

package screenshot

import (
	"fmt"
	"sync/atomic"
	"syscall"
	"unsafe"
)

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
