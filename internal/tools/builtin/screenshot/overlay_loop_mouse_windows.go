//go:build windows

package screenshot

import (
	"image"
	"math"
)

func (s *overlaySession) handleLButtonDown(hwnd uintptr, pt winPoint) uintptr {
	s.curPt = pt

	if s.editHwnd != 0 {
		if !image.Pt(int(pt.X), int(pt.Y)).In(s.editRect) {
			s.commitTextEditor(true)
			if it, inTb := s.hitTestToolbar(pt); inTb {
				if it != nil {
					s.handleToolbarAction(it, hwnd)
				}
				return 0
			}
			// 刚点击空白提交文字框后先落笔呈现文字，不立即弹出新空框
			return 0
		}
	}

	if s.editMode {
		if it, inTb := s.hitTestToolbar(pt); inTb {
			if it != nil {
				s.handleToolbarAction(it, hwnd)
			}
			return 0
		}
		if h := s.hitTestResizeHandle(pt); h != handleNone {
			s.resizingHandle = h
			s.resizeOrigRect = s.selRect
			procSetCapture.Call(hwnd)
			procInvalidateRect.Call(hwnd, 0, 0)
			return 0
		}
		if s.hasSel && s.pointInSel(pt) {
			hit := hitTestOverlayShape(s.shapes, s.backDC, float64(pt.X), float64(pt.Y))
			if hit >= 0 && s.activeTool != annoMosaic {
				s.selectedIdx = hit
				s.draggingShape = hit
				s.isDraggingShape = true
				s.dragShapeLast = pt
				s.dragShapeMoved = false
				s.beginDragSnap()
				procSetCapture.Call(hwnd)
				procInvalidateRect.Call(hwnd, 0, 0)
				return 0
			}
			s.selectedIdx = -1
			switch s.activeTool {
			case annoSelect:
				s.moving = true
				s.moveOffX = pt.X - int32(s.selRect.Min.X)
				s.moveOffY = pt.Y - int32(s.selRect.Min.Y)
				procSetCapture.Call(hwnd)
			case annoText:
				s.openTextEditor(int(pt.X), int(pt.Y), -1)
				return 0
			case annoStep:
				s.pushUndoSnapshot()
				s.shapes = append(s.shapes, overlayShape{
					Type:   annoStep,
					X1:     float64(pt.X),
					Y1:     float64(pt.Y),
					Color:  s.strokeColor,
					Width:  s.strokeWidth,
					Number: s.nextStepNumber(),
				})
				s.selectedIdx = len(s.shapes) - 1
			case annoPen:
				s.drawingShape = true
				s.draftShape = &overlayShape{
					Type:   annoPen,
					Color:  s.strokeColor,
					Width:  s.strokeWidth,
					Points: []winPointF{{X: float64(pt.X), Y: float64(pt.Y)}},
				}
				procSetCapture.Call(hwnd)
			default:
				s.drawingShape = true
				s.draftShape = &overlayShape{
					Type:  s.activeTool,
					Color: s.strokeColor,
					Width: s.strokeWidth,
					X1:    float64(pt.X),
					Y1:    float64(pt.Y),
					X2:    float64(pt.X),
					Y2:    float64(pt.Y),
				}
				procSetCapture.Call(hwnd)
			}
			procInvalidateRect.Call(hwnd, 0, 0)
			return 0
		}
		if s.selectedIdx >= 0 {
			s.selectedIdx = -1
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	}

	if s.hasSel && s.pointInSel(pt) {
		s.moving = true
		s.moveOffX = pt.X - int32(s.selRect.Min.X)
		s.moveOffY = pt.Y - int32(s.selRect.Min.Y)
	} else {
		s.dragging = true
		s.hasSel = true
		s.startPt = pt
		s.selRect = image.Rect(int(pt.X), int(pt.Y), int(pt.X), int(pt.Y))
	}
	procSetCapture.Call(hwnd)
	procInvalidateRect.Call(hwnd, 0, 0)
	return 0
}

func (s *overlaySession) handleMouseMove(hwnd uintptr, pt winPoint) uintptr {
	s.curPt = pt

	if s.resizingHandle != handleNone {
		s.applyResizeHandle(s.resizingHandle, pt)
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	if s.isDraggingShape && s.draggingShape >= 0 && s.draggingShape < len(s.shapes) {
		dx := float64(pt.X - s.dragShapeLast.X)
		dy := float64(pt.Y - s.dragShapeLast.Y)
		if dx != 0 || dy != 0 {
			moveShapeBy(&s.shapes[s.draggingShape], dx, dy)
			s.dragShapeLast = pt
			s.dragShapeMoved = true
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	}

	if s.drawingShape && s.draftShape != nil {
		if s.draftShape.Type == annoPen {
			n := len(s.draftShape.Points)
			if n == 0 || math.Hypot(float64(pt.X)-s.draftShape.Points[n-1].X, float64(pt.Y)-s.draftShape.Points[n-1].Y) >= 1.5 {
				s.draftShape.Points = append(s.draftShape.Points, winPointF{X: float64(pt.X), Y: float64(pt.Y)})
			}
		} else {
			s.draftShape.X2 = float64(pt.X)
			s.draftShape.Y2 = float64(pt.Y)
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	if s.dragging {
		s.selRect = normalizeRect(s.startPt, pt, s.vw, s.vh)
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	if s.moving {
		w, h := s.selRect.Dx(), s.selRect.Dy()
		nx := clampInt(int(pt.X-s.moveOffX), 0, s.vw-w)
		ny := clampInt(int(pt.Y-s.moveOffY), 0, s.vh-h)
		s.selRect = image.Rect(nx, ny, nx+w, ny+h)
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	if s.editMode {
		needPaint := false
		it, inTb := s.hitTestToolbar(pt)
		newTbID, newTbW := "", 0
		if inTb && it != nil && it.enabled {
			newTbID = it.id
			if it.kind == "width" {
				newTbW = it.valInt
			}
		}
		if newTbID != s.hoveredTbID || newTbW != s.hoveredTbWidth {
			s.hoveredTbID = newTbID
			s.hoveredTbWidth = newTbW
			needPaint = true
		}

		newHover := -1
		if !inTb && s.hasSel && s.pointInSel(pt) && s.hitTestResizeHandle(pt) == handleNone {
			newHover = hitTestOverlayShape(s.shapes, s.backDC, float64(pt.X), float64(pt.Y))
		}
		if newHover != s.hoveredIdx {
			s.hoveredIdx = newHover
			needPaint = true
		}
		s.updateCursor(pt)
		if needPaint {
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	}

	procInvalidateRect.Call(hwnd, 0, 0)
	return 0
}

func (s *overlaySession) handleLButtonUp(hwnd uintptr, pt winPoint) uintptr {
	s.curPt = pt

	if s.resizingHandle != handleNone {
		s.resizingHandle = handleNone
		procReleaseCapture.Call()
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	if s.isDraggingShape {
		s.isDraggingShape = false
		s.draggingShape = -1
		s.commitDragSnap(s.dragShapeMoved)
		s.dragShapeMoved = false
		procReleaseCapture.Call()
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	if s.drawingShape {
		s.drawingShape = false
		procReleaseCapture.Call()
		draft := s.draftShape
		s.draftShape = nil
		if draft != nil {
			valid := false
			if draft.Type == annoPen {
				valid = len(draft.Points) >= 2
			} else {
				valid = math.Hypot(draft.X2-draft.X1, draft.Y2-draft.Y1) >= 4
			}
			if valid {
				s.pushUndoSnapshot()
				s.shapes = append(s.shapes, *draft)
				s.selectedIdx = len(s.shapes) - 1
			}
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	if s.dragging {
		s.dragging = false
		procReleaseCapture.Call()
		s.selRect = normalizeRect(s.startPt, pt, s.vw, s.vh)
		if s.selRect.Dx() < 4 || s.selRect.Dy() < 4 {
			s.hasSel = false
			s.selRect = image.Rectangle{}
		} else if s.enableOverlayEdit {
			s.editMode = true
			s.updateCursor(pt)
		} else if s.autoConfirm {
			s.confirmed = true
			procDestroyWindow.Call(hwnd)
			return 0
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	if s.moving {
		s.moving = false
		procReleaseCapture.Call()
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	}

	return 0
}

func (s *overlaySession) handleLButtonDblClk(hwnd uintptr, pt winPoint) uintptr {
	if s.editMode {
		if _, inTb := s.hitTestToolbar(pt); inTb {
			return 0
		}
		if s.hasSel && s.pointInSel(pt) {
			if txtIdx := s.findTextShapeAt(float64(pt.X), float64(pt.Y)); txtIdx >= 0 {
				s.activeTool = annoText
				s.openTextEditor(0, 0, txtIdx)
				return 0
			}
			if s.activeTool == annoSelect {
				s.confirmed = true
				procDestroyWindow.Call(hwnd)
				return 0
			}
		}
		return 0
	}
	if s.hasSel && !s.selRect.Empty() {
		s.confirmed = true
		procDestroyWindow.Call(hwnd)
	}
	return 0
}
