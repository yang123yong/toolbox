//go:build windows

package screenshot

import (
	"image"
	"math"
	"unsafe"
)

const (
	handleNone = iota
	handleNW
	handleN
	handleNE
	handleE
	handleSE
	handleS
	handleSW
	handleW
)

const (
	idcArrow    = 32512
	idcIbeam    = 32513
	idcSizenwse = 32642
	idcSizenesw = 32643
	idcSizewe   = 32644
	idcSizens   = 32645

	overlayTbW = 568
	overlayTbH = 68
)

type tbItem struct {
	id      string
	kind    string // "tool" | "action" | "color" | "width"
	valStr  string
	valInt  int
	rect    image.Rectangle
	hint    string
	enabled bool
	active  bool
}

func (s *overlaySession) getResizeHandleRects() [9]image.Rectangle {
	var out [9]image.Rectangle
	if !s.hasSel || s.selRect.Empty() {
		return out
	}
	r := s.selRect
	mx := (r.Min.X + r.Max.X) / 2
	my := (r.Min.Y + r.Max.Y) / 2
	const hs = 4
	pts := [9]winPoint{
		handleNW: {X: int32(r.Min.X), Y: int32(r.Min.Y)},
		handleN:  {X: int32(mx), Y: int32(r.Min.Y)},
		handleNE: {X: int32(r.Max.X), Y: int32(r.Min.Y)},
		handleE:  {X: int32(r.Max.X), Y: int32(my)},
		handleSE: {X: int32(r.Max.X), Y: int32(r.Max.Y)},
		handleS:  {X: int32(mx), Y: int32(r.Max.Y)},
		handleSW: {X: int32(r.Min.X), Y: int32(r.Max.Y)},
		handleW:  {X: int32(r.Min.X), Y: int32(my)},
	}
	for i := handleNW; i <= handleW; i++ {
		out[i] = image.Rect(int(pts[i].X)-hs, int(pts[i].Y)-hs, int(pts[i].X)+hs, int(pts[i].Y)+hs)
	}
	return out
}

func (s *overlaySession) hitTestResizeHandle(pt winPoint) int {
	if !s.hasSel || s.selRect.Empty() || s.dragging {
		return handleNone
	}
	rects := s.getResizeHandleRects()
	const pad = 4
	p := image.Pt(int(pt.X), int(pt.Y))
	for i := handleNW; i <= handleW; i++ {
		hitRc := image.Rect(rects[i].Min.X-pad, rects[i].Min.Y-pad, rects[i].Max.X+pad, rects[i].Max.Y+pad)
		if p.In(hitRc) {
			return i
		}
	}
	return handleNone
}

func cursorIDForHandle(h int) uintptr {
	switch h {
	case handleNW, handleSE:
		return idcSizenwse
	case handleNE, handleSW:
		return idcSizenesw
	case handleE, handleW:
		return idcSizewe
	case handleN, handleS:
		return idcSizens
	default:
		return idcArrow
	}
}

func (s *overlaySession) applyResizeHandle(handle int, pt winPoint) {
	if handle == handleNone {
		return
	}
	r := s.resizeOrigRect
	px := clampInt(int(pt.X), 0, s.vw)
	py := clampInt(int(pt.Y), 0, s.vh)
	const minSz = 8

	switch handle {
	case handleNW:
		r.Min.X = min(px, r.Max.X-minSz)
		r.Min.Y = min(py, r.Max.Y-minSz)
	case handleN:
		r.Min.Y = min(py, r.Max.Y-minSz)
	case handleNE:
		r.Max.X = max(px, r.Min.X+minSz)
		r.Min.Y = min(py, r.Max.Y-minSz)
	case handleE:
		r.Max.X = max(px, r.Min.X+minSz)
	case handleSE:
		r.Max.X = max(px, r.Min.X+minSz)
		r.Max.Y = max(py, r.Min.Y+minSz)
	case handleS:
		r.Max.Y = max(py, r.Min.Y+minSz)
	case handleSW:
		r.Min.X = min(px, r.Max.X-minSz)
		r.Max.Y = max(py, r.Min.Y+minSz)
	case handleW:
		r.Min.X = min(px, r.Max.X-minSz)
	}
	s.selRect = r
}

func (s *overlaySession) computeToolbarRect() image.Rectangle {
	if !s.editMode || !s.hasSel || s.selRect.Empty() || s.dragging {
		return image.Rectangle{}
	}
	r := s.selRect
	x := r.Max.X - overlayTbW
	if x < r.Min.X {
		x = r.Min.X
	}
	x = clampInt(x, 8, max(8, s.vw-overlayTbW-8))

	var y int
	if r.Max.Y+8+overlayTbH <= s.vh-8 {
		y = r.Max.Y + 8
	} else if r.Min.Y-8-overlayTbH >= 8 {
		y = r.Min.Y - 8 - overlayTbH
	} else {
		y = clampInt(r.Max.Y-overlayTbH-8, 8, max(8, s.vh-overlayTbH-8))
	}
	return image.Rect(x, y, x+overlayTbW, y+overlayTbH)
}

func (s *overlaySession) buildToolbarItems() (image.Rectangle, []tbItem) {
	tb := s.computeToolbarRect()
	if tb.Empty() {
		return image.Rectangle{}, nil
	}
	items := make([]tbItem, 0, 24)

	// Row 1: 8 个工具 + 单删/撤销/重做 + 保存/取消/✓复制
	x := tb.Min.X + 8
	y1 := tb.Min.Y + 6
	toolSpecs := [][2]string{
		{annoSelect, "移动选区 / 点选移动标注"},
		{annoRect, "矩形框"},
		{annoEllipse, "椭圆标注"},
		{annoArrow, "箭头标注"},
		{annoPen, "自由画笔"},
		{annoMosaic, "马赛克打码"},
		{annoText, "文字标注 (Enter确定)"},
		{annoStep, "序号圆标 ①②③"},
	}
	for _, ts := range toolSpecs {
		items = append(items, tbItem{
			id:      ts[0],
			kind:    "tool",
			valStr:  ts[0],
			rect:    image.Rect(x, y1, x+28, y1+26),
			hint:    ts[1],
			enabled: true,
			active:  s.activeTool == ts[0],
		})
		x += 30
	}

	x += 7 // 分隔线留白
	actSpecs := []struct {
		id      string
		w       int
		enabled bool
		hint    string
	}{
		{"delete", 26, s.selectedIdx >= 0, "删除选中标注 (Delete)"},
		{"undo", 26, len(s.undoStack) > 0, "撤销 (Ctrl+Z)"},
		{"redo", 26, len(s.redoStack) > 0, "重做 (Ctrl+Y)"},
	}
	for _, as := range actSpecs {
		items = append(items, tbItem{
			id:      as.id,
			kind:    "action",
			rect:    image.Rect(x, y1, x+as.w, y1+26),
			hint:    as.hint,
			enabled: as.enabled,
		})
		x += as.w + 2
	}

	x += 7
	canScroll := s.selRect.Dx() >= 24 && s.selRect.Dy() >= 24
	expSpecs := []struct {
		id      string
		w       int
		enabled bool
		hint    string
	}{
		{"scroll", 28, canScroll, "转为长截屏滚动拼接该区域 (Ctrl+L)"},
		{"pin", 28, true, "贴图置顶到桌面，不弹出工具箱 (Ctrl+P)"},
		{"save", 28, true, "另存为本地图片 (Ctrl+S)"},
		{"toolbox", 28, true, "完成并打开工具箱画板查看与存档"},
		{"cancel", 26, true, "退出截图 (Esc)"},
		{"copy", 58, true, "直接复制到剪贴板，不弹出工具箱 (Ctrl+C / Enter)"},
	}
	for _, es := range expSpecs {
		items = append(items, tbItem{
			id:      es.id,
			kind:    "action",
			rect:    image.Rect(x, y1, x+es.w, y1+26),
			hint:    es.hint,
			enabled: es.enabled,
		})
		x += es.w + 3
	}

	// Row 2: 7 色板 + 3 线宽档位
	cx := tb.Min.X + 10
	y2 := tb.Min.Y + 39
	for _, hex := range overlayPalette {
		items = append(items, tbItem{
			id:      "color_" + hex,
			kind:    "color",
			valStr:  hex,
			rect:    image.Rect(cx, y2, cx+20, y2+22),
			hint:    "颜色 " + hex + "（选中图形时实时换色）",
			enabled: true,
			active:  s.strokeColor == hex,
		})
		cx += 21
	}

	cx += 10
	for _, w := range overlayWidths {
		items = append(items, tbItem{
			id:      "width",
			kind:    "width",
			valInt:  w,
			rect:    image.Rect(cx, y2, cx+22, y2+22),
			hint:    "粗细/大小档位（选中图形时实时调整）",
			enabled: true,
			active:  s.strokeWidth == w,
		})
		cx += 23
	}

	return tb, items
}

func (s *overlaySession) paintToolbar(hdc uintptr) {
	tb, items := s.buildToolbarItems()
	if tb.Empty() {
		return
	}
	buf := unsafe.Slice((*byte)(s.backBits), s.vw*s.vh*4)
	fullClip := image.Rect(0, 0, s.vw, s.vh)

	// 深色半透明浮窗背景与边框
	fillRoundedRectAA(buf, s.vw, s.vh, fullClip, float64(tb.Min.X), float64(tb.Min.Y), float64(tb.Dx()), float64(tb.Dy()), 8, overlayColor{R: 20, G: 25, B: 34, A: 238})
	strokeRoundedRectAA(buf, s.vw, s.vh, fullClip, float64(tb.Min.X), float64(tb.Min.Y), float64(tb.Dx()), float64(tb.Dy()), 8, 1, overlayColor{R: 62, G: 76, B: 98, A: 240})

	// 垂直与水平分割线
	fillRectBGRA(buf, s.vw, s.vh, fullClip, image.Rect(tb.Min.X+251, tb.Min.Y+9, tb.Min.X+252, tb.Min.Y+29), overlayColor{R: 55, G: 65, B: 81, A: 220})
	fillRectBGRA(buf, s.vw, s.vh, fullClip, image.Rect(tb.Min.X+344, tb.Min.Y+9, tb.Min.X+345, tb.Min.Y+29), overlayColor{R: 55, G: 65, B: 81, A: 220})
	fillRectBGRA(buf, s.vw, s.vh, fullClip, image.Rect(tb.Min.X+8, tb.Min.Y+35, tb.Max.X-8, tb.Min.Y+36), overlayColor{R: 42, G: 51, B: 66, A: 200})
	fillRectBGRA(buf, s.vw, s.vh, fullClip, image.Rect(tb.Min.X+161, tb.Min.Y+42, tb.Min.X+162, tb.Min.Y+58), overlayColor{R: 55, G: 65, B: 81, A: 220})

	hoverHint := ""
	for _, it := range items {
		isHovered := s.hoveredTbID == it.id && (it.kind != "width" || s.hoveredTbWidth == it.valInt)
		if isHovered && it.hint != "" {
			hoverHint = it.hint
		}
		s.paintToolbarItem(hdc, buf, fullClip, it, isHovered)
	}

	// Row 2 右侧提示区
	if hoverHint == "" {
		if s.selectedIdx >= 0 {
			hoverHint = "Delete 单删 · 选色/粗细实时改"
		} else if s.activeTool == annoText {
			hoverHint = "单击写字 · Enter确定 · 双击改字"
		} else if s.activeTool == annoStep {
			hoverHint = "左键单击放置递增序号 ①②③"
		} else {
			hoverHint = "Esc取消 · Enter/双击完成复制"
		}
	}
	hintClip := image.Rect(tb.Min.X+240, tb.Min.Y+38, tb.Max.X-8, tb.Max.Y-4)
	drawTextGdip(hdc, hoverHint, "Microsoft YaHei UI", 11, false, overlayColor{R: 165, G: 180, B: 200, A: 255}, tb.Min.X+242, tb.Min.Y+42, &hintClip)
}

func (s *overlaySession) paintToolbarItem(hdc uintptr, buf []byte, clip image.Rectangle, it tbItem, hovered bool) {
	rc := it.rect
	w := float64(rc.Dx())
	h := float64(rc.Dy())
	x := float64(rc.Min.X)
	y := float64(rc.Min.Y)

	switch it.kind {
	case "tool", "action":
		if it.id == "copy" {
			bg := overlayColor{R: 37, G: 99, B: 235, A: 255}
			if hovered {
				bg = overlayColor{R: 59, G: 130, B: 246, A: 255}
			}
			fillRoundedRectAA(buf, s.vw, s.vh, clip, x, y, w, h, 5, bg)
			drawTextGdip(hdc, "✓ 复制", "Microsoft YaHei UI", 12, true, overlayColor{R: 255, G: 255, B: 255, A: 255}, rc.Min.X+8, rc.Min.Y+5, &rc)
			return
		}
		if it.active {
			fillRoundedRectAA(buf, s.vw, s.vh, clip, x, y, w, h, 5, overlayColor{R: 37, G: 99, B: 235, A: 185})
			strokeRoundedRectAA(buf, s.vw, s.vh, clip, x, y, w, h, 5, 1, overlayColor{R: 96, G: 165, B: 250, A: 255})
		} else if hovered && it.enabled {
			bg := overlayColor{R: 51, G: 65, B: 85, A: 210}
			if it.id == "delete" || it.id == "cancel" {
				bg = overlayColor{R: 153, G: 27, B: 27, A: 190}
			}
			fillRoundedRectAA(buf, s.vw, s.vh, clip, x, y, w, h, 5, bg)
		}
		fg := overlayColor{R: 226, G: 232, B: 240, A: 255}
		if !it.enabled {
			fg = overlayColor{R: 90, G: 102, B: 120, A: 220}
		} else if it.active {
			fg = overlayColor{R: 255, G: 255, B: 255, A: 255}
		}
		paintVectorIcon(hdc, buf, s.vw, s.vh, clip, it.id, rc, fg)

	case "color":
		cx := x + w*0.5
		cy := y + h*0.5
		c := parseHexColor(it.valStr)
		if it.active {
			fillCircleAA(buf, s.vw, s.vh, clip, cx, cy, 8.8, overlayColor{R: 255, G: 255, B: 255, A: 245})
			fillCircleAA(buf, s.vw, s.vh, clip, cx, cy, 7.2, overlayColor{R: 20, G: 25, B: 34, A: 255})
			fillCircleAA(buf, s.vw, s.vh, clip, cx, cy, 5.8, c)
		} else {
			if hovered {
				strokeCircleAA(buf, s.vw, s.vh, clip, cx, cy, 8.2, 1.2, overlayColor{R: 148, G: 163, B: 184, A: 220})
			}
			fillCircleAA(buf, s.vw, s.vh, clip, cx, cy, 6.2, c)
			if it.valStr == "#0f172a" {
				strokeCircleAA(buf, s.vw, s.vh, clip, cx, cy, 6.4, 1, overlayColor{R: 148, G: 163, B: 184, A: 190})
			}
		}

	case "width":
		if it.active {
			fillRoundedRectAA(buf, s.vw, s.vh, clip, x, y, w, h, 4, overlayColor{R: 51, G: 65, B: 85, A: 230})
		} else if hovered {
			fillRoundedRectAA(buf, s.vw, s.vh, clip, x, y, w, h, 4, overlayColor{R: 40, G: 50, B: 68, A: 190})
		}
		dotR := float64(it.valInt)*0.55 + 1.6
		fg := overlayColor{R: 185, G: 198, B: 215, A: 255}
		if it.active {
			fg = overlayColor{R: 56, G: 189, B: 248, A: 255}
		}
		fillCircleAA(buf, s.vw, s.vh, clip, x+w*0.5, y+h*0.5, dotR, fg)
	}
}

func paintVectorIcon(hdc uintptr, buf []byte, w, h int, clip image.Rectangle, id string, rc image.Rectangle, fg overlayColor) {
	cx := float64(rc.Min.X+rc.Max.X) * 0.5
	cy := float64(rc.Min.Y+rc.Max.Y) * 0.5

	switch id {
	case annoSelect:
		pts := []winPointF{
			{cx - 4, cy - 6},
			{cx + 5, cy + 1},
			{cx + 0.5, cy + 1.5},
			{cx + 3, cy + 6},
			{cx + 1, cy + 7},
			{cx - 1.5, cy + 2.5},
			{cx - 4, cy + 5},
		}
		fillPolygonAA(buf, w, h, clip, pts, fg)
	case annoRect:
		strokeRectAA(buf, w, h, clip, cx-6, cy-4.5, 12, 9, 1.6, fg)
	case annoEllipse:
		strokeCircleAA(buf, w, h, clip, cx, cy, 5.4, 1.6, fg)
	case annoArrow:
		drawLineAA(buf, w, h, clip, cx-5, cy+5, cx+4, cy-4, 1.7, fg)
		fillPolygonAA(buf, w, h, clip, []winPointF{
			{cx + 5.8, cy - 5.8},
			{cx + 0.5, cy - 5.2},
			{cx + 5.2, cy - 0.5},
		}, fg)
	case annoPen:
		drawLineAA(buf, w, h, clip, cx-5, cy+5, cx+4.5, cy-4.5, 2.0, fg)
		drawLineAA(buf, w, h, clip, cx-5.5, cy+5.5, cx-3, cy+5, 1.4, fg)
	case annoMosaic:
		sz := 3
		ox := int(math.Round(cx)) - 5
		oy := int(math.Round(cy)) - 5
		dim := overlayColor{R: fg.R, G: fg.G, B: fg.B, A: 95}
		for r := 0; r < 3; r++ {
			for c := 0; c < 3; c++ {
				col := fg
				if (r+c)%2 == 1 {
					col = dim
				}
				px := ox + c*4
				py := oy + r*4
				fillRectBGRA(buf, w, h, clip, image.Rect(px, py, px+sz, py+sz), col)
			}
		}
	case annoText:
		drawTextGdip(hdc, "T", "Segoe UI", 14, true, fg, rc.Min.X+8, rc.Min.Y+4, &rc)
	case annoStep:
		strokeCircleAA(buf, w, h, clip, cx, cy, 6.2, 1.4, fg)
		drawTextGdip(hdc, "1", "Segoe UI", 10, true, fg, rc.Min.X+10, rc.Min.Y+6, &rc)
	case "delete":
		drawLineAA(buf, w, h, clip, cx-4.5, cy-4.5, cx+4.5, cy+4.5, 1.7, fg)
		drawLineAA(buf, w, h, clip, cx+4.5, cy-4.5, cx-4.5, cy+4.5, 1.7, fg)
	case "undo":
		drawLineAA(buf, w, h, clip, cx-4.5, cy-1, cx+3.5, cy-1, 1.6, fg)
		drawLineAA(buf, w, h, clip, cx+3.5, cy-1, cx+3.5, cy+4, 1.6, fg)
		drawLineAA(buf, w, h, clip, cx-1, cy+4, cx+3.5, cy+4, 1.6, fg)
		fillPolygonAA(buf, w, h, clip, []winPointF{{cx - 6, cy - 1}, {cx - 2, cy - 4.2}, {cx - 2, cy + 2.2}}, fg)
	case "redo":
		drawLineAA(buf, w, h, clip, cx-3.5, cy-1, cx+4.5, cy-1, 1.6, fg)
		drawLineAA(buf, w, h, clip, cx-3.5, cy-1, cx-3.5, cy+4, 1.6, fg)
		drawLineAA(buf, w, h, clip, cx-3.5, cy+4, cx+1, cy+4, 1.6, fg)
		fillPolygonAA(buf, w, h, clip, []winPointF{{cx + 6, cy - 1}, {cx + 2, cy - 4.2}, {cx + 2, cy + 2.2}}, fg)
	case "save":
		drawLineAA(buf, w, h, clip, cx, cy-5.5, cx, cy+2, 1.7, fg)
		fillPolygonAA(buf, w, h, clip, []winPointF{{cx, cy + 3.5}, {cx - 3.5, cy - 0.5}, {cx + 3.5, cy - 0.5}}, fg)
		drawLineAA(buf, w, h, clip, cx-5, cy+5, cx+5, cy+5, 1.7, fg)
	case "scroll":
		// 竖向双向滚动箭头 + 上下界框线
		drawLineAA(buf, w, h, clip, cx-5, cy-6, cx+5, cy-6, 1.4, fg)
		drawLineAA(buf, w, h, clip, cx-5, cy+6, cx+5, cy+6, 1.4, fg)
		drawLineAA(buf, w, h, clip, cx, cy-3.5, cx, cy+3.5, 1.7, fg)
		fillPolygonAA(buf, w, h, clip, []winPointF{{cx, cy - 4.8}, {cx - 2.8, cy - 1.6}, {cx + 2.8, cy - 1.6}}, fg)
		fillPolygonAA(buf, w, h, clip, []winPointF{{cx, cy + 4.8}, {cx - 2.8, cy + 1.6}, {cx + 2.8, cy + 1.6}}, fg)
	case "pin":
		// 图钉/置顶图标
		fillRoundedRectAA(buf, w, h, clip, cx-3.5, cy-5.5, 7, 2.2, 1, fg)
		fillPolygonAA(buf, w, h, clip, []winPointF{{cx - 2.5, cy - 3.3}, {cx + 2.5, cy - 3.3}, {cx + 4.2, cy + 1.5}, {cx - 4.2, cy + 1.5}}, fg)
		drawLineAA(buf, w, h, clip, cx, cy+1.5, cx, cy+6.2, 1.8, fg)
	case "toolbox":
		// 发送到工具箱窗口图标（框 + 向右上展开箭头）
		drawLineAA(buf, w, h, clip, cx-1, cy-4.5, cx-5, cy-4.5, 1.5, fg)
		drawLineAA(buf, w, h, clip, cx-5, cy-4.5, cx-5, cy+5, 1.5, fg)
		drawLineAA(buf, w, h, clip, cx-5, cy+5, cx+4.5, cy+5, 1.5, fg)
		drawLineAA(buf, w, h, clip, cx+4.5, cy+5, cx+4.5, cy+1, 1.5, fg)
		drawLineAA(buf, w, h, clip, cx-0.5, cy+0.5, cx+5, cy-5, 1.6, fg)
		drawLineAA(buf, w, h, clip, cx+1.5, cy-5, cx+5, cy-5, 1.6, fg)
		drawLineAA(buf, w, h, clip, cx+5, cy-5, cx+5, cy-1.5, 1.6, fg)
	case "cancel":
		drawLineAA(buf, w, h, clip, cx-4, cy-4, cx+4, cy+4, 1.8, fg)
		drawLineAA(buf, w, h, clip, cx+4, cy-4, cx-4, cy+4, 1.8, fg)
	}
}

func (s *overlaySession) hitTestToolbar(pt winPoint) (*tbItem, bool) {
	tb, items := s.buildToolbarItems()
	if tb.Empty() {
		return nil, false
	}
	p := image.Pt(int(pt.X), int(pt.Y))
	if !p.In(tb) {
		return nil, false
	}
	for i := range items {
		if p.In(items[i].rect) {
			cp := items[i]
			return &cp, true
		}
	}
	return nil, true
}

func (s *overlaySession) handleToolbarAction(it *tbItem, hwnd uintptr) {
	if it == nil || !it.enabled {
		return
	}
	// 点击工具栏前先提交正在输入的浮动文本框
	if s.editHwnd != 0 {
		s.commitTextEditor(true)
	}

	switch it.kind {
	case "tool":
		s.activeTool = it.valStr
		s.hoveredIdx = -1
		if it.valStr != annoSelect {
			// 切具体绘制工具时取消当前图形选中，避免误操作
			s.selectedIdx = -1
		}
	case "color":
		s.strokeColor = it.valStr
		s.applyStyleToSelected(it.valStr, 0)
	case "width":
		s.strokeWidth = it.valInt
		s.applyStyleToSelected("", it.valInt)
	case "action":
		switch it.id {
		case "delete":
			s.deleteShapeAt(s.selectedIdx)
		case "undo":
			s.undoAnnotation()
		case "redo":
			s.redoAnnotation()
		case "scroll":
			s.scrollAfter = true
			s.confirmed = true
			procDestroyWindow.Call(hwnd)
			return
		case "pin":
			s.pinAfter = true
			s.silentAction = true
			s.confirmed = true
			procDestroyWindow.Call(hwnd)
			return
		case "save":
			s.saveAfter = true
			s.confirmed = true
			procDestroyWindow.Call(hwnd)
			return
		case "toolbox":
			s.silentAction = false
			s.confirmed = true
			procDestroyWindow.Call(hwnd)
			return
		case "cancel":
			s.cancelled = true
			procDestroyWindow.Call(hwnd)
			return
		case "copy":
			s.forceCopy = true
			s.silentAction = true
			s.confirmed = true
			procDestroyWindow.Call(hwnd)
			return
		}
	}
	procInvalidateRect.Call(hwnd, 0, 0)
}

func (s *overlaySession) setCursorByID(id uintptr) {
	cur, _, _ := procLoadCursorW.Call(0, id)
	if cur != 0 {
		procSetCursor.Call(cur)
	}
}

func (s *overlaySession) updateCursor(pt winPoint) {
	if _, inTb := s.hitTestToolbar(pt); inTb {
		s.setCursorByID(idcArrow)
		return
	}
	if s.editMode && s.hasSel && !s.dragging {
		if h := s.hitTestResizeHandle(pt); h != handleNone {
			s.setCursorByID(cursorIDForHandle(h))
			return
		}
	}
	if s.editMode && s.hasSel && s.pointInSel(pt) {
		if s.hoveredIdx >= 0 {
			curMove, _, _ := procLoadCursorW.Call(0, idcSizeAll)
			procSetCursor.Call(curMove)
			return
		}
		switch s.activeTool {
		case annoSelect:
			curMove, _, _ := procLoadCursorW.Call(0, idcSizeAll)
			procSetCursor.Call(curMove)
			return
		case annoText:
			s.setCursorByID(idcIbeam)
			return
		default:
			procSetCursor.Call(s.hCursor)
			return
		}
	}
	if s.hasSel && !s.dragging && s.pointInSel(pt) {
		curMove, _, _ := procLoadCursorW.Call(0, idcSizeAll)
		procSetCursor.Call(curMove)
		return
	}
	procSetCursor.Call(s.hCursor)
}

func isArrowKey(vk uintptr) (dx, dy int, ok bool) {
	switch vk {
	case 0x25: // VK_LEFT
		return -1, 0, true
	case 0x26: // VK_UP
		return 0, -1, true
	case 0x27: // VK_RIGHT
		return 1, 0, true
	case 0x28: // VK_DOWN
		return 0, 1, true
	}
	return 0, 0, false
}
