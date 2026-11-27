package screenshot

import (
	"image"
	"math"
)

type overlayColor struct {
	R, G, B, A uint8
}

type winPointF struct {
	X, Y float64
}

func parseHexColor(hex string) overlayColor {
	if len(hex) == 7 && hex[0] == '#' {
		var r, g, b uint8
		for i, dst := range []*uint8{&r, &g, &b} {
			hi := hexNibble(hex[1+i*2])
			lo := hexNibble(hex[2+i*2])
			if hi < 0 || lo < 0 {
				return overlayColor{R: 239, G: 68, B: 68, A: 255}
			}
			*dst = uint8((hi << 4) | lo)
		}
		return overlayColor{R: r, G: g, B: b, A: 255}
	}
	return overlayColor{R: 239, G: 68, B: 68, A: 255}
}

func hexNibble(ch byte) int {
	switch {
	case ch >= '0' && ch <= '9':
		return int(ch - '0')
	case ch >= 'a' && ch <= 'f':
		return int(ch-'a') + 10
	case ch >= 'A' && ch <= 'F':
		return int(ch-'A') + 10
	default:
		return -1
	}
}

func blendBGRAPixel(buf []byte, stride, w, h int, clip image.Rectangle, x, y int, c overlayColor, cov float64) {
	if cov <= 0 || c.A == 0 || x < 0 || y < 0 || x >= w || y >= h {
		return
	}
	if !clip.Empty() && (x < clip.Min.X || x >= clip.Max.X || y < clip.Min.Y || y >= clip.Max.Y) {
		return
	}
	if cov > 1 {
		cov = 1
	}
	alpha := cov * (float64(c.A) / 255.0)
	if alpha <= 0 {
		return
	}
	off := y*stride + x*4
	if alpha >= 0.996 {
		buf[off+0] = c.B
		buf[off+1] = c.G
		buf[off+2] = c.R
		buf[off+3] = 255
		return
	}
	inv := 1.0 - alpha
	buf[off+0] = uint8(float64(buf[off+0])*inv + float64(c.B)*alpha + 0.5)
	buf[off+1] = uint8(float64(buf[off+1])*inv + float64(c.G)*alpha + 0.5)
	buf[off+2] = uint8(float64(buf[off+2])*inv + float64(c.R)*alpha + 0.5)
	buf[off+3] = 255
}

func fillRectBGRA(buf []byte, w, h int, clip, rc image.Rectangle, c overlayColor) {
	if rc.Empty() || c.A == 0 {
		return
	}
	draw := rc.Intersect(image.Rect(0, 0, w, h))
	if !clip.Empty() {
		draw = draw.Intersect(clip)
	}
	if draw.Empty() {
		return
	}
	stride := w * 4
	if c.A == 255 {
		for y := draw.Min.Y; y < draw.Max.Y; y++ {
			row := buf[y*stride+draw.Min.X*4 : y*stride+draw.Max.X*4]
			for i := 0; i < len(row); i += 4 {
				row[i+0] = c.B
				row[i+1] = c.G
				row[i+2] = c.R
				row[i+3] = 255
			}
		}
		return
	}
	alpha := float64(c.A) / 255.0
	inv := 1.0 - alpha
	rb := float64(c.B) * alpha
	rg := float64(c.G) * alpha
	rr := float64(c.R) * alpha
	for y := draw.Min.Y; y < draw.Max.Y; y++ {
		row := buf[y*stride+draw.Min.X*4 : y*stride+draw.Max.X*4]
		for i := 0; i < len(row); i += 4 {
			row[i+0] = uint8(float64(row[i+0])*inv + rb + 0.5)
			row[i+1] = uint8(float64(row[i+1])*inv + rg + 0.5)
			row[i+2] = uint8(float64(row[i+2])*inv + rr + 0.5)
			row[i+3] = 255
		}
	}
}

func roundedRectSDF(px, py, x, y, rw, rh, rad float64) float64 {
	cx := x + rw*0.5
	cy := y + rh*0.5
	hx := rw*0.5 - rad
	hy := rh*0.5 - rad
	if hx < 0 {
		hx = 0
	}
	if hy < 0 {
		hy = 0
	}
	dx := math.Abs(px-cx) - hx
	dy := math.Abs(py-cy) - hy
	ox := math.Max(dx, 0)
	oy := math.Max(dy, 0)
	return math.Hypot(ox, oy) + math.Min(math.Max(dx, dy), 0) - rad
}

func fillRoundedRectAA(buf []byte, w, h int, clip image.Rectangle, x, y, rw, rh, rad float64, c overlayColor) {
	if rw <= 0 || rh <= 0 || c.A == 0 {
		return
	}
	maxR := math.Min(rw, rh) * 0.5
	if rad > maxR {
		rad = maxR
	}
	if rad < 0 {
		rad = 0
	}
	x0 := max(0, int(math.Floor(x-1)))
	y0 := max(0, int(math.Floor(y-1)))
	x1 := min(w, int(math.Ceil(x+rw+1)))
	y1 := min(h, int(math.Ceil(y+rh+1)))
	stride := w * 4
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			d := roundedRectSDF(float64(px)+0.5, float64(py)+0.5, x, y, rw, rh, rad)
			if d < 0.75 {
				cov := clampFloat(0.75-d, 0, 1)
				blendBGRAPixel(buf, stride, w, h, clip, px, py, c, cov)
			}
		}
	}
}

func strokeRoundedRectAA(buf []byte, w, h int, clip image.Rectangle, x, y, rw, rh, rad, thickness float64, c overlayColor) {
	if rw <= 0 || rh <= 0 || thickness <= 0 || c.A == 0 {
		return
	}
	maxR := math.Min(rw, rh) * 0.5
	if rad > maxR {
		rad = maxR
	}
	halfT := thickness * 0.5
	pad := halfT + 1.5
	x0 := max(0, int(math.Floor(x-pad)))
	y0 := max(0, int(math.Floor(y-pad)))
	x1 := min(w, int(math.Ceil(x+rw+pad)))
	y1 := min(h, int(math.Ceil(y+rh+pad)))
	stride := w * 4
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			d := math.Abs(roundedRectSDF(float64(px)+0.5, float64(py)+0.5, x, y, rw, rh, rad)) - halfT
			if d < 0.75 {
				cov := clampFloat(0.75-d, 0, 1)
				blendBGRAPixel(buf, stride, w, h, clip, px, py, c, cov)
			}
		}
	}
}

func strokeRectAA(buf []byte, w, h int, clip image.Rectangle, x, y, rw, rh, thickness float64, c overlayColor) {
	strokeRoundedRectAA(buf, w, h, clip, x, y, rw, rh, 0, thickness, c)
}

func strokeDashedRectAA(buf []byte, w, h int, clip image.Rectangle, rc image.Rectangle, c overlayColor) {
	if rc.Empty() {
		return
	}
	const dash, gap = 5, 4
	x0, y0, x1, y1 := rc.Min.X, rc.Min.Y, rc.Max.X-1, rc.Max.Y-1
	stride := w * 4
	for x := x0; x <= x1; x++ {
		if ((x - x0) % (dash + gap)) < dash {
			blendBGRAPixel(buf, stride, w, h, clip, x, y0, c, 1)
			blendBGRAPixel(buf, stride, w, h, clip, x, y1, c, 1)
		}
	}
	for y := y0; y <= y1; y++ {
		if ((y - y0) % (dash + gap)) < dash {
			blendBGRAPixel(buf, stride, w, h, clip, x0, y, c, 1)
			blendBGRAPixel(buf, stride, w, h, clip, x1, y, c, 1)
		}
	}
}

func fillCircleAA(buf []byte, w, h int, clip image.Rectangle, cx, cy, rad float64, c overlayColor) {
	if rad <= 0 || c.A == 0 {
		return
	}
	pad := rad + 1.5
	x0 := max(0, int(math.Floor(cx-pad)))
	y0 := max(0, int(math.Floor(cy-pad)))
	x1 := min(w, int(math.Ceil(cx+pad)))
	y1 := min(h, int(math.Ceil(cy+pad)))
	stride := w * 4
	for py := y0; py < y1; py++ {
		dy := float64(py) + 0.5 - cy
		for px := x0; px < x1; px++ {
			dx := float64(px) + 0.5 - cx
			d := math.Hypot(dx, dy) - rad
			if d < 0.75 {
				cov := clampFloat(0.75-d, 0, 1)
				blendBGRAPixel(buf, stride, w, h, clip, px, py, c, cov)
			}
		}
	}
}

func strokeCircleAA(buf []byte, w, h int, clip image.Rectangle, cx, cy, rad, thickness float64, c overlayColor) {
	if rad <= 0 || thickness <= 0 || c.A == 0 {
		return
	}
	halfT := thickness * 0.5
	pad := rad + halfT + 1.5
	x0 := max(0, int(math.Floor(cx-pad)))
	y0 := max(0, int(math.Floor(cy-pad)))
	x1 := min(w, int(math.Ceil(cx+pad)))
	y1 := min(h, int(math.Ceil(cy+pad)))
	stride := w * 4
	for py := y0; py < y1; py++ {
		dy := float64(py) + 0.5 - cy
		for px := x0; px < x1; px++ {
			dx := float64(px) + 0.5 - cx
			d := math.Abs(math.Hypot(dx, dy)-rad) - halfT
			if d < 0.75 {
				cov := clampFloat(0.75-d, 0, 1)
				blendBGRAPixel(buf, stride, w, h, clip, px, py, c, cov)
			}
		}
	}
}

func strokeEllipseAA(buf []byte, w, h int, clip image.Rectangle, cx, cy, rx, ry, thickness float64, c overlayColor) {
	if rx < 0.5 || ry < 0.5 || thickness <= 0 || c.A == 0 {
		return
	}
	halfT := thickness * 0.5
	x0 := max(0, int(math.Floor(cx-rx-halfT-2)))
	y0 := max(0, int(math.Floor(cy-ry-halfT-2)))
	x1 := min(w, int(math.Ceil(cx+rx+halfT+2)))
	y1 := min(h, int(math.Ceil(cy+ry+halfT+2)))
	invRx2 := 1.0 / (rx * rx)
	invRy2 := 1.0 / (ry * ry)
	invRx4 := invRx2 * invRx2
	invRy4 := invRy2 * invRy2
	stride := w * 4
	for py := y0; py < y1; py++ {
		ny := float64(py) + 0.5 - cy
		ny2 := ny * ny
		for px := x0; px < x1; px++ {
			nx := float64(px) + 0.5 - cx
			nx2 := nx * nx
			f := math.Sqrt(nx2*invRx2 + ny2*invRy2)
			var d float64
			if f < 1e-6 {
				d = math.Min(rx, ry) - halfT
			} else {
				grad := math.Sqrt(nx2*invRx4+ny2*invRy4) / f
				if grad < 1e-6 {
					grad = 1e-6
				}
				d = math.Abs(f-1.0)/grad - halfT
			}
			if d < 0.75 {
				cov := clampFloat(0.75-d, 0, 1)
				blendBGRAPixel(buf, stride, w, h, clip, px, py, c, cov)
			}
		}
	}
}

func distPointToSeg(px, py, x1, y1, x2, y2 float64) float64 {
	dx, dy := x2-x1, y2-y1
	len2 := dx*dx + dy*dy
	if len2 < 1e-9 {
		return math.Hypot(px-x1, py-y1)
	}
	t := clampFloat(((px-x1)*dx+(py-y1)*dy)/len2, 0, 1)
	return math.Hypot(px-(x1+t*dx), py-(y1+t*dy))
}

func drawLineAA(buf []byte, w, h int, clip image.Rectangle, x1, y1, x2, y2, thickness float64, c overlayColor) {
	if thickness <= 0 || c.A == 0 {
		return
	}
	halfT := thickness * 0.5
	pad := halfT + 1.5
	x0 := max(0, int(math.Floor(math.Min(x1, x2)-pad)))
	y0 := max(0, int(math.Floor(math.Min(y1, y2)-pad)))
	mx := min(w, int(math.Ceil(math.Max(x1, x2)+pad)))
	my := min(h, int(math.Ceil(math.Max(y1, y2)+pad)))
	stride := w * 4
	for py := y0; py < my; py++ {
		for px := x0; px < mx; px++ {
			d := distPointToSeg(float64(px)+0.5, float64(py)+0.5, x1, y1, x2, y2) - halfT
			if d < 0.75 {
				cov := clampFloat(0.75-d, 0, 1)
				blendBGRAPixel(buf, stride, w, h, clip, px, py, c, cov)
			}
		}
	}
}

func drawPolylineAA(buf []byte, w, h int, clip image.Rectangle, pts []winPointF, thickness float64, c overlayColor) {
	if len(pts) < 2 || thickness <= 0 || c.A == 0 {
		if len(pts) == 1 {
			fillCircleAA(buf, w, h, clip, pts[0].X, pts[0].Y, thickness*0.5, c)
		}
		return
	}
	minX, minY := pts[0].X, pts[0].Y
	maxX, maxY := pts[0].X, pts[0].Y
	for _, p := range pts[1:] {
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
	halfT := thickness * 0.5
	pad := halfT + 1.5
	bx0 := max(0, int(math.Floor(minX-pad)))
	by0 := max(0, int(math.Floor(minY-pad)))
	bx1 := min(w, int(math.Ceil(maxX+pad)))
	by1 := min(h, int(math.Ceil(maxY+pad)))
	if !clip.Empty() {
		bx0 = max(bx0, clip.Min.X)
		by0 = max(by0, clip.Min.Y)
		bx1 = min(bx1, clip.Max.X)
		by1 = min(by1, clip.Max.Y)
	}
	bw, bh := bx1-bx0, by1-by0
	if bw <= 0 || bh <= 0 {
		return
	}

	// 使用局部覆盖率缓冲，保证交叉笔画和圆角转折处无双重叠色锯齿
	covBuf := make([]float32, bw*bh)
	for i := 0; i < len(pts)-1; i++ {
		ax, ay := pts[i].X, pts[i].Y
		bx, by := pts[i+1].X, pts[i+1].Y
		sx0 := max(bx0, int(math.Floor(math.Min(ax, bx)-pad)))
		sy0 := max(by0, int(math.Floor(math.Min(ay, by)-pad)))
		sx1 := min(bx1, int(math.Ceil(math.Max(ax, bx)+pad)))
		sy1 := min(by1, int(math.Ceil(math.Max(ay, by)+pad)))
		for py := sy0; py < sy1; py++ {
			rowOff := (py - by0) * bw
			fy := float64(py) + 0.5
			for px := sx0; px < sx1; px++ {
				d := distPointToSeg(float64(px)+0.5, fy, ax, ay, bx, by) - halfT
				if d < 0.75 {
					cov := float32(clampFloat(0.75-d, 0, 1))
					idx := rowOff + (px - bx0)
					if cov > covBuf[idx] {
						covBuf[idx] = cov
					}
				}
			}
		}
	}
	stride := w * 4
	for py := by0; py < by1; py++ {
		rowOff := (py - by0) * bw
		for px := bx0; px < bx1; px++ {
			cov := covBuf[rowOff+(px-bx0)]
			if cov > 0 {
				blendBGRAPixel(buf, stride, w, h, clip, px, py, c, float64(cov))
			}
		}
	}
}

func fillPolygonAA(buf []byte, w, h int, clip image.Rectangle, pts []winPointF, c overlayColor) {
	n := len(pts)
	if n < 3 || c.A == 0 {
		return
	}
	minX, minY := pts[0].X, pts[0].Y
	maxX, maxY := pts[0].X, pts[0].Y
	for _, p := range pts[1:] {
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
	x0 := max(0, int(math.Floor(minX-1.5)))
	y0 := max(0, int(math.Floor(minY-1.5)))
	x1 := min(w, int(math.Ceil(maxX+1.5)))
	y1 := min(h, int(math.Ceil(maxY+1.5)))
	stride := w * 4
	for py := y0; py < y1; py++ {
		fy := float64(py) + 0.5
		for px := x0; px < x1; px++ {
			fx := float64(px) + 0.5
			inside := false
			minDist := 1e9
			j := n - 1
			for i := 0; i < n; i++ {
				pi, pj := pts[i], pts[j]
				if (pi.Y > fy) != (pj.Y > fy) {
					intersectX := (pj.X-pi.X)*(fy-pi.Y)/(pj.Y-pi.Y) + pi.X
					if fx < intersectX {
						inside = !inside
					}
				}
				d := distPointToSeg(fx, fy, pi.X, pi.Y, pj.X, pj.Y)
				if d < minDist {
					minDist = d
				}
				j = i
			}
			var cov float64
			if inside {
				cov = clampFloat(0.5+minDist, 0, 1)
			} else if minDist < 0.75 {
				cov = clampFloat(0.5-minDist, 0, 1)
			}
			if cov > 0 {
				blendBGRAPixel(buf, stride, w, h, clip, px, py, c, cov)
			}
		}
	}
}

// applyMosaicBGRA 从原始干净 desktop BGRA 像素采样并分块均值马赛克到 dstBuf
func applyMosaicBGRA(dstBuf, srcBGRA []byte, srcW, srcH, dstStride, dstW, dstH int, clip, rc image.Rectangle, offX, offY, blockSize int) {
	if len(srcBGRA) < srcW*srcH*4 || rc.Empty() {
		return
	}
	if blockSize < 4 {
		blockSize = 4
	}
	draw := rc.Intersect(image.Rect(0, 0, srcW, srcH))
	if !clip.Empty() {
		draw = draw.Intersect(clip)
	}
	if draw.Empty() {
		return
	}
	srcStride := srcW * 4
	for by := draw.Min.Y; by < draw.Max.Y; by += blockSize {
		bh := min(blockSize, draw.Max.Y-by)
		for bx := draw.Min.X; bx < draw.Max.X; bx += blockSize {
			bw := min(blockSize, draw.Max.X-bx)
			var sumB, sumG, sumR, cnt int
			for py := by; py < by+bh; py++ {
				row := py * srcStride
				for px := bx; px < bx+bw; px++ {
					p := row + px*4
					sumB += int(srcBGRA[p+0])
					sumG += int(srcBGRA[p+1])
					sumR += int(srcBGRA[p+2])
					cnt++
				}
			}
			if cnt == 0 {
				continue
			}
			avgB := uint8(sumB / cnt)
			avgG := uint8(sumG / cnt)
			avgR := uint8(sumR / cnt)
			for py := by; py < by+bh; py++ {
				dy := py - offY
				if dy < 0 || dy >= dstH {
					continue
				}
				dRow := dy * dstStride
				for px := bx; px < bx+bw; px++ {
					dx := px - offX
					if dx < 0 || dx >= dstW {
						continue
					}
					dp := dRow + dx*4
					dstBuf[dp+0] = avgB
					dstBuf[dp+1] = avgG
					dstBuf[dp+2] = avgR
					dstBuf[dp+3] = 255
				}
			}
		}
	}
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
