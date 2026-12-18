//go:build windows

package screenshot

import (
	"image"
	"math"
	"strings"
	"syscall"
	"unsafe"
)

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
				Type:  annoText,
				X1:    posX,
				Y1:    posY,
				Text:  norm,
				Color: s.strokeColor,
				Width: s.strokeWidth,
				TextW: tw,
				TextH: th,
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
