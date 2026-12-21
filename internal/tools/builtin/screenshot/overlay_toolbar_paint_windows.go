//go:build windows

package screenshot

import (
	"image"
	"math"
	"unsafe"
)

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
