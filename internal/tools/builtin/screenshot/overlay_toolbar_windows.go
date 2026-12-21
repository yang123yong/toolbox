//go:build windows

package screenshot

import (
	"image"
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
			s.skipHistory = true
			s.confirmed = true
			procDestroyWindow.Call(hwnd)
			return
		case "save":
			s.saveAfter = true
			s.confirmed = true
			procDestroyWindow.Call(hwnd)
			return
		case "toolbox":
			s.skipHistory = false
			s.confirmed = true
			procDestroyWindow.Call(hwnd)
			return
		case "cancel":
			s.cancelled = true
			procDestroyWindow.Call(hwnd)
			return
		case "copy":
			s.forceCopy = true
			s.skipHistory = true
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
