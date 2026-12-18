//go:build windows

package screenshot

import (
	"fmt"
	"image"
	"syscall"
	"unsafe"
)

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
