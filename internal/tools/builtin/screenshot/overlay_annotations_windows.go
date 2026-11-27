//go:build windows

package screenshot

import (
	"image"
	"math"
	"strconv"
	"unsafe"
)

const (
	annoSelect  = "select"
	annoRect    = "rect"
	annoEllipse = "ellipse"
	annoArrow   = "arrow"
	annoPen     = "pen"
	annoMosaic  = "mosaic"
	annoText    = "text"
	annoStep    = "step"

	maxOverlayHistory = 50
)

var overlayPalette = []string{
	"#ef4444",
	"#f59e0b",
	"#10b981",
	"#3b82f6",
	"#a855f7",
	"#ffffff",
	"#0f172a",
}

var overlayWidths = []int{2, 4, 6}

type overlayShape struct {
	Type   string
	Color  string
	Width  int
	X1     float64
	Y1     float64
	X2     float64
	Y2     float64
	Points []winPointF
	Text   string
	Number int
	TextW  int
	TextH  int
}

func stepRadiusForWidth(w int) float64 {
	r := 9 + w*2
	if r < 10 {
		r = 10
	}
	return float64(r)
}

func textFontSizeForWidth(w int) int {
	fs := 10 + w*3
	if fs < 14 {
		fs = 14
	}
	return fs
}

func cloneOverlayShapes(src []overlayShape) []overlayShape {
	if len(src) == 0 {
		return nil
	}
	out := make([]overlayShape, len(src))
	for i, sh := range src {
		out[i] = sh
		if len(sh.Points) > 0 {
			pts := make([]winPointF, len(sh.Points))
			copy(pts, sh.Points)
			out[i].Points = pts
		}
	}
	return out
}

func (s *overlaySession) nextStepNumber() int {
	maxNum := 0
	for _, sh := range s.shapes {
		if sh.Type == annoStep && sh.Number > maxNum {
			maxNum = sh.Number
		}
	}
	return maxNum + 1
}

func (s *overlaySession) pushUndoSnapshot() {
	s.undoStack = append(s.undoStack, cloneOverlayShapes(s.shapes))
	if len(s.undoStack) > maxOverlayHistory {
		s.undoStack = s.undoStack[len(s.undoStack)-maxOverlayHistory:]
	}
	s.redoStack = nil
}

func (s *overlaySession) beginDragSnap() {
	s.dragBeforeSnap = cloneOverlayShapes(s.shapes)
	s.hasDragSnap = true
}

func (s *overlaySession) commitDragSnap(moved bool) {
	if !s.hasDragSnap {
		return
	}
	snap := s.dragBeforeSnap
	s.dragBeforeSnap = nil
	s.hasDragSnap = false
	if moved {
		s.undoStack = append(s.undoStack, snap)
		if len(s.undoStack) > maxOverlayHistory {
			s.undoStack = s.undoStack[len(s.undoStack)-maxOverlayHistory:]
		}
		s.redoStack = nil
	}
}

func (s *overlaySession) undoAnnotation() bool {
	if len(s.undoStack) == 0 {
		return false
	}
	s.redoStack = append(s.redoStack, cloneOverlayShapes(s.shapes))
	s.shapes = s.undoStack[len(s.undoStack)-1]
	s.undoStack = s.undoStack[:len(s.undoStack)-1]
	s.selectedIdx = -1
	s.hoveredIdx = -1
	return true
}

func (s *overlaySession) redoAnnotation() bool {
	if len(s.redoStack) == 0 {
		return false
	}
	s.undoStack = append(s.undoStack, cloneOverlayShapes(s.shapes))
	s.shapes = s.redoStack[len(s.redoStack)-1]
	s.redoStack = s.redoStack[:len(s.redoStack)-1]
	s.selectedIdx = -1
	s.hoveredIdx = -1
	return true
}

func (s *overlaySession) deleteShapeAt(idx int) bool {
	if idx < 0 || idx >= len(s.shapes) {
		return false
	}
	s.pushUndoSnapshot()
	s.shapes = append(s.shapes[:idx], s.shapes[idx+1:]...)
	if s.selectedIdx == idx {
		s.selectedIdx = -1
	} else if s.selectedIdx > idx {
		s.selectedIdx--
	}
	if s.hoveredIdx == idx {
		s.hoveredIdx = -1
	} else if s.hoveredIdx > idx {
		s.hoveredIdx--
	}
	return true
}

func (s *overlaySession) applyStyleToSelected(color string, width int) bool {
	idx := s.selectedIdx
	if idx < 0 || idx >= len(s.shapes) {
		return false
	}
	sh := s.shapes[idx]
	changed := false
	if color != "" && sh.Type != annoMosaic && sh.Color != color {
		changed = true
	}
	if width > 0 && sh.Width != width {
		changed = true
	}
	if !changed {
		return false
	}
	s.pushUndoSnapshot()
	if color != "" && sh.Type != annoMosaic {
		s.shapes[idx].Color = color
	}
	if width > 0 {
		s.shapes[idx].Width = width
		if s.shapes[idx].Type == annoText && s.backDC != 0 {
			tw, th := measureTextGdip(s.backDC, s.shapes[idx].Text, "Microsoft YaHei UI", textFontSizeForWidth(width), true)
			s.shapes[idx].TextW = tw
			s.shapes[idx].TextH = th
		}
	}
	return true
}

func moveShapeBy(sh *overlayShape, dx, dy float64) {
	sh.X1 += dx
	sh.Y1 += dy
	sh.X2 += dx
	sh.Y2 += dy
	for i := range sh.Points {
		sh.Points[i].X += dx
		sh.Points[i].Y += dy
	}
}

func shapeBounds(sh *overlayShape, hdc uintptr) (image.Rectangle, bool) {
	switch sh.Type {
	case annoRect, annoEllipse, annoMosaic:
		x0 := int(math.Floor(math.Min(sh.X1, sh.X2)))
		y0 := int(math.Floor(math.Min(sh.Y1, sh.Y2)))
		x1 := int(math.Ceil(math.Max(sh.X1, sh.X2)))
		y1 := int(math.Ceil(math.Max(sh.Y1, sh.Y2)))
		return image.Rect(x0, y0, x1, y1), true
	case annoArrow:
		x0 := int(math.Floor(math.Min(sh.X1, sh.X2))) - 6
		y0 := int(math.Floor(math.Min(sh.Y1, sh.Y2))) - 6
		x1 := int(math.Ceil(math.Max(sh.X1, sh.X2))) + 6
		y1 := int(math.Ceil(math.Max(sh.Y1, sh.Y2))) + 6
		return image.Rect(x0, y0, x1, y1), true
	case annoPen:
		if len(sh.Points) == 0 {
			return image.Rectangle{}, false
		}
		minX, minY := sh.Points[0].X, sh.Points[0].Y
		maxX, maxY := minX, minY
		for _, p := range sh.Points[1:] {
			if p.X < minX {
				minX = p.X
			}
			if p.Y < minY {
				minY = p.Y
			}
			if p.X > maxX {
				maxX = p.X
			}
			if p.Y > maxY {
				maxY = p.Y
			}
		}
		return image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY))), true
	case annoStep:
		r := int(math.Ceil(stepRadiusForWidth(sh.Width)))
		return image.Rect(int(math.Round(sh.X1))-r, int(math.Round(sh.Y1))-r, int(math.Round(sh.X1))+r, int(math.Round(sh.Y1))+r), true
	case annoText:
		if sh.TextW <= 0 || sh.TextH <= 0 {
			if hdc != 0 {
				sh.TextW, sh.TextH = measureTextGdip(hdc, sh.Text, "Microsoft YaHei UI", textFontSizeForWidth(sh.Width), true)
			} else {
				sh.TextW = 60
				sh.TextH = 24
			}
		}
		return image.Rect(int(sh.X1), int(sh.Y1), int(sh.X1)+sh.TextW, int(sh.Y1)+sh.TextH), true
	}
	return image.Rectangle{}, false
}

func hitTestOverlayShape(shapes []overlayShape, hdc uintptr, px, py float64) int {
	const tol = 8.0
	for i := len(shapes) - 1; i >= 0; i-- {
		sh := &shapes[i]
		switch sh.Type {
		case annoRect:
			minX, maxX := math.Min(sh.X1, sh.X2), math.Max(sh.X1, sh.X2)
			minY, maxY := math.Min(sh.Y1, sh.Y2), math.Max(sh.Y1, sh.Y2)
			if px >= minX-tol && px <= maxX+tol && py >= minY-tol && py <= maxY+tol {
				if math.Abs(px-minX) <= tol || math.Abs(px-maxX) <= tol || math.Abs(py-minY) <= tol || math.Abs(py-maxY) <= tol {
					return i
				}
			}
		case annoMosaic:
			minX, maxX := math.Min(sh.X1, sh.X2), math.Max(sh.X1, sh.X2)
			minY, maxY := math.Min(sh.Y1, sh.Y2), math.Max(sh.Y1, sh.Y2)
			if px >= minX-4 && px <= maxX+4 && py >= minY-4 && py <= maxY+4 {
				return i
			}
		case annoEllipse:
			rx := math.Abs(sh.X2-sh.X1) * 0.5
			ry := math.Abs(sh.Y2-sh.Y1) * 0.5
			if rx >= 2 && ry >= 2 {
				cx := (sh.X1 + sh.X2) * 0.5
				cy := (sh.Y1 + sh.Y2) * 0.5
				dx := (px - cx) / (rx + tol)
				dy := (py - cy) / (ry + tol)
				if dx*dx+dy*dy <= 1.05 {
					return i
				}
			}
		case annoArrow:
			if distPointToSeg(px, py, sh.X1, sh.Y1, sh.X2, sh.Y2) <= math.Max(tol, float64(sh.Width)+4) {
				return i
			}
		case annoPen:
			hitTol := math.Max(tol, float64(sh.Width)+4)
			for j := 0; j < len(sh.Points)-1; j++ {
				if distPointToSeg(px, py, sh.Points[j].X, sh.Points[j].Y, sh.Points[j+1].X, sh.Points[j+1].Y) <= hitTol {
					return i
				}
			}
		case annoStep:
			if math.Hypot(px-sh.X1, py-sh.Y1) <= stepRadiusForWidth(sh.Width)+4 {
				return i
			}
		case annoText:
			b, ok := shapeBounds(sh, hdc)
			if ok && px >= float64(b.Min.X-4) && px <= float64(b.Max.X+4) && py >= float64(b.Min.Y-4) && py <= float64(b.Max.Y+4) {
				return i
			}
		}
	}
	return -1
}

func (s *overlaySession) findTextShapeAt(px, py float64) int {
	for i := len(s.shapes) - 1; i >= 0; i-- {
		if s.shapes[i].Type != annoText {
			continue
		}
		b, ok := shapeBounds(&s.shapes[i], s.backDC)
		if ok && px >= float64(b.Min.X-4) && px <= float64(b.Max.X+4) && py >= float64(b.Min.Y-4) && py <= float64(b.Max.Y+4) {
			return i
		}
	}
	return -1
}

func drawSingleOverlayShape(hdc uintptr, buf []byte, bufW, bufH int, srcBGRA []byte, srcW, srcH int, srcClip, dstClip image.Rectangle, sh *overlayShape, offX, offY int) {
	c := parseHexColor(sh.Color)
	w := float64(max(1, sh.Width))
	ox, oy := float64(offX), float64(offY)

	switch sh.Type {
	case annoMosaic:
		x0 := int(math.Floor(math.Min(sh.X1, sh.X2)))
		y0 := int(math.Floor(math.Min(sh.Y1, sh.Y2)))
		x1 := int(math.Ceil(math.Max(sh.X1, sh.X2)))
		y1 := int(math.Ceil(math.Max(sh.Y1, sh.Y2)))
		block := max(6, sh.Width*3)
		applyMosaicBGRA(buf, srcBGRA, srcW, srcH, bufW*4, bufW, bufH, srcClip, image.Rect(x0, y0, x1, y1), offX, offY, block)

	case annoRect:
		x := math.Min(sh.X1, sh.X2) - ox
		y := math.Min(sh.Y1, sh.Y2) - oy
		rw := math.Abs(sh.X2 - sh.X1)
		rh := math.Abs(sh.Y2 - sh.Y1)
		strokeRectAA(buf, bufW, bufH, dstClip, x, y, rw, rh, w, c)

	case annoEllipse:
		cx := (sh.X1+sh.X2)*0.5 - ox
		cy := (sh.Y1+sh.Y2)*0.5 - oy
		rx := math.Abs(sh.X2-sh.X1) * 0.5
		ry := math.Abs(sh.Y2-sh.Y1) * 0.5
		strokeEllipseAA(buf, bufW, bufH, dstClip, cx, cy, rx, ry, w, c)

	case annoArrow:
		x1, y1 := sh.X1-ox, sh.Y1-oy
		x2, y2 := sh.X2-ox, sh.Y2-oy
		dist := math.Hypot(x2-x1, y2-y1)
		if dist < 2 {
			return
		}
		headLen := math.Min(dist*0.55, 10.0+w*2.1)
		angle := math.Atan2(y2-y1, x2-x1)
		// 箭头杆略缩进三角形底边内，防止露头
		lineEndX := x2 - math.Cos(angle)*(headLen*0.68)
		lineEndY := y2 - math.Sin(angle)*(headLen*0.68)
		drawLineAA(buf, bufW, bufH, dstClip, x1, y1, lineEndX, lineEndY, w, c)
		headPts := []winPointF{
			{X: x2, Y: y2},
			{X: x2 - headLen*math.Cos(angle-math.Pi/6.2), Y: y2 - headLen*math.Sin(angle-math.Pi/6.2)},
			{X: x2 - headLen*math.Cos(angle+math.Pi/6.2), Y: y2 - headLen*math.Sin(angle+math.Pi/6.2)},
		}
		fillPolygonAA(buf, bufW, bufH, dstClip, headPts, c)

	case annoPen:
		if len(sh.Points) == 0 {
			return
		}
		shifted := make([]winPointF, len(sh.Points))
		for i, p := range sh.Points {
			shifted[i] = winPointF{X: p.X - ox, Y: p.Y - oy}
		}
		drawPolylineAA(buf, bufW, bufH, dstClip, shifted, w, c)

	case annoStep:
		cx, cy := sh.X1-ox, sh.Y1-oy
		rad := stepRadiusForWidth(sh.Width)
		// 柔和外白环增强对比度
		fillCircleAA(buf, bufW, bufH, dstClip, cx, cy, rad+1.5, overlayColor{R: 255, G: 255, B: 255, A: 235})
		fillCircleAA(buf, bufW, bufH, dstClip, cx, cy, rad, c)
		if hdc != 0 {
			txt := strconv.Itoa(sh.Number)
			fontPx := int(rad * 1.15)
			if fontPx < 12 {
				fontPx = 12
			}
			tw, th := measureTextGdip(hdc, txt, "Segoe UI", fontPx, true)
			fg := overlayColor{R: 255, G: 255, B: 255, A: 255}
			if c.R > 220 && c.G > 220 && c.B > 220 {
				fg = overlayColor{R: 15, G: 23, B: 42, A: 255}
			}
			tx := int(math.Round(cx)) - tw/2 + 1
			ty := int(math.Round(cy)) - th/2 + 1
			drawTextGdip(hdc, txt, "Segoe UI", fontPx, true, fg, tx, ty, &dstClip)
		}

	case annoText:
		if hdc != 0 && sh.Text != "" {
			fontPx := textFontSizeForWidth(sh.Width)
			drawTextGdip(hdc, sh.Text, "Microsoft YaHei UI", fontPx, true, c, int(math.Round(sh.X1))-offX, int(math.Round(sh.Y1))-offY, &dstClip)
		}
	}
}

func (s *overlaySession) renderAnnotations(hdc uintptr, buf []byte, bufW, bufH int, srcClip, dstClip image.Rectangle, offX, offY int, forExport bool) {
	// 1. 先绘制所有马赛克层，保证后续框/箭头/文字能清晰压在马赛克上
	for i := range s.shapes {
		if s.shapes[i].Type == annoMosaic {
			drawSingleOverlayShape(hdc, buf, bufW, bufH, s.bgra, s.vw, s.vh, srcClip, dstClip, &s.shapes[i], offX, offY)
		}
	}
	if !forExport && s.draftShape != nil && s.draftShape.Type == annoMosaic {
		drawSingleOverlayShape(hdc, buf, bufW, bufH, s.bgra, s.vw, s.vh, srcClip, dstClip, s.draftShape, offX, offY)
	}

	// 2. 绘制所有矢量/文字/序号标注
	for i := range s.shapes {
		if s.shapes[i].Type == annoMosaic {
			continue
		}
		if !forExport && s.editingTextIdx == i {
			continue
		}
		drawSingleOverlayShape(hdc, buf, bufW, bufH, s.bgra, s.vw, s.vh, srcClip, dstClip, &s.shapes[i], offX, offY)
	}
	if !forExport && s.draftShape != nil && s.draftShape.Type != annoMosaic {
		drawSingleOverlayShape(hdc, buf, bufW, bufH, s.bgra, s.vw, s.vh, srcClip, dstClip, s.draftShape, offX, offY)
	}

	// 3. 绘制选中或悬停虚线高亮框
	if forExport {
		return
	}
	drawFocus := func(idx int, fc overlayColor) {
		if idx < 0 || idx >= len(s.shapes) {
			return
		}
		b, ok := shapeBounds(&s.shapes[idx], hdc)
		if !ok {
			return
		}
		pad := max(5, s.shapes[idx].Width/2+4)
		rc := image.Rect(b.Min.X-offX-pad, b.Min.Y-offY-pad, b.Max.X-offX+pad, b.Max.Y-offY+pad)
		strokeDashedRectAA(buf, bufW, bufH, dstClip, rc, fc)
	}
	if s.hoveredIdx >= 0 && s.hoveredIdx != s.selectedIdx {
		drawFocus(s.hoveredIdx, overlayColor{R: 56, G: 189, B: 248, A: 195})
	}
	if s.selectedIdx >= 0 {
		drawFocus(s.selectedIdx, overlayColor{R: 59, G: 130, B: 246, A: 240})
	}
}

func (s *overlaySession) bakeAnnotatedSelection() *image.NRGBA {
	r := s.selRect
	if r.Empty() {
		return nil
	}
	if len(s.shapes) == 0 {
		return cropNRGBA(s.nrgba, r)
	}

	tmpScreenDC, _, _ := procGetDC.Call(0)
	if tmpScreenDC == 0 {
		return cropNRGBA(s.nrgba, r)
	}
	defer procReleaseDC.Call(0, tmpScreenDC)

	selW, selH := r.Dx(), r.Dy()
	bakeDC, bakeBmp, bakePtr, err := createDIBWithBits(tmpScreenDC, selW, selH, nil)
	if err != nil {
		return cropNRGBA(s.nrgba, r)
	}
	defer procDeleteObject.Call(bakeBmp)
	defer procDeleteDC.Call(bakeDC)

	bits := unsafe.Slice((*byte)(bakePtr), selW*selH*4)
	srcStride := s.vw * 4
	dstStride := selW * 4
	for row := 0; row < selH; row++ {
		srcOff := (r.Min.Y+row)*srcStride + r.Min.X*4
		dstOff := row * dstStride
		copy(bits[dstOff:dstOff+dstStride], s.bgra[srcOff:srcOff+dstStride])
	}

	s.renderAnnotations(bakeDC, bits, selW, selH, r, image.Rect(0, 0, selW, selH), r.Min.X, r.Min.Y, true)
	return bgraToNRGBA(bits, selW, selH)
}
