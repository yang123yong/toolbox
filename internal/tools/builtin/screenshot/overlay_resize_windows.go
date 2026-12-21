//go:build windows

package screenshot

import (
	"image"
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
