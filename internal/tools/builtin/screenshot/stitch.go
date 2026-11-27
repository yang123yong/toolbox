package screenshot

import (
	"errors"
	"image"
	"math"
)

const (
	defaultMaxScrollFrames = 400
	defaultMaxScrollHeight = 22000
	matchChunks            = 8
)

// stitchStrip 存储一次滚动新增的一段紧密 NRGBA 行像素，避免过程期重复分配整张大图。
type stitchStrip struct {
	rows int
	pix  []byte // rows * width * 4
}

// scrollStitcher 负责将连续滚动捕获的同宽桌面帧去重拼接为无缝长图。
// 过程期采用头尾增量切片链（O(N) 内存零重复拷贝），仅在最终 Result() 时一次性合成整张长图，
// 并支持直接从切片链快速采样生成实时桌面缩略预览。
type scrollStitcher struct {
	width              int
	frameHeight        int
	maxFrames          int
	maxHeight          int
	frameCount         int
	totalHeight        int
	stickyTop          int
	stickyBottom       int
	stickyChecked      bool
	prevBodyStartInDoc int // 上一帧主体首行在已拼接图中的 Y 坐标
	lastDirection      int // +1=向下滚(内容上移), -1=向上逆向滚(内容下移)
	unmatchedStreak    int // 连续发生变化但无法与旧基准对齐的次数，达阈值触发断点重同步防死锁

	stickyHeader []byte        // stickyTop * width * 4
	stickyFooter []byte        // stickyBottom * width * 4
	headStrips   []stitchStrip // 向上逆向滚动前置片断（倒序存储：越靠后的元素位于越上方）
	tailStrips   []stitchStrip // 初始帧及向下滚动追加片断（正序存储）

	prevFrame *image.NRGBA
}

func newScrollStitcher(width, frameHeight int) *scrollStitcher {
	return &scrollStitcher{
		width:       width,
		frameHeight: frameHeight,
		maxFrames:   defaultMaxScrollFrames,
		maxHeight:   defaultMaxScrollHeight,
	}
}

func makeStripCopy(src *image.NRGBA, startY, rows, width int) stitchStrip {
	rowBytes := width * 4
	buf := make([]byte, rows*rowBytes)
	for i := 0; i < rows; i++ {
		y := startY + i
		copy(buf[i*rowBytes:(i+1)*rowBytes], src.Pix[y*src.Stride:y*src.Stride+rowBytes])
	}
	return stitchStrip{rows: rows, pix: buf}
}

func copyRectRows(src *image.NRGBA, startY, rows, width int) []byte {
	if rows <= 0 {
		return nil
	}
	rowBytes := width * 4
	buf := make([]byte, rows*rowBytes)
	for i := 0; i < rows; i++ {
		y := startY + i
		copy(buf[i*rowBytes:(i+1)*rowBytes], src.Pix[y*src.Stride:y*src.Stride+rowBytes])
	}
	return buf
}

// applyStickyBoundsFirstTime 在首次确认吸顶/吸底栏像素高度时，从初始整帧切片中拆出固定头尾，零全图拷贝。
func (s *scrollStitcher) applyStickyBoundsFirstTime(stickyT, stickyB int) {
	s.stickyTop = stickyT
	s.stickyBottom = stickyB
	s.stickyChecked = true
	s.prevBodyStartInDoc = stickyT

	if (stickyT == 0 && stickyB == 0) || len(s.tailStrips) != 1 {
		return
	}
	base := &s.tailStrips[0]
	if stickyT+stickyB >= base.rows {
		s.stickyTop = 0
		s.stickyBottom = 0
		s.prevBodyStartInDoc = 0
		return
	}
	rowBytes := s.width * 4
	if stickyT > 0 {
		s.stickyHeader = make([]byte, stickyT*rowBytes)
		copy(s.stickyHeader, base.pix[:stickyT*rowBytes])
	}
	if stickyB > 0 {
		s.stickyFooter = make([]byte, stickyB*rowBytes)
		copy(s.stickyFooter, base.pix[(base.rows-stickyB)*rowBytes:])
	}
	bodyRows := base.rows - stickyT - stickyB
	base.pix = base.pix[stickyT*rowBytes : (stickyT+bodyRows)*rowBytes]
	base.rows = bodyRows
}

// AddFrame 追加一帧并尝试双向垂直拼接，返回本次新增的像素高度、是否与上一帧几乎相同、以及是否达到拼接上限。
func (s *scrollStitcher) AddFrame(frame *image.NRGBA) (addedRows int, unchanged bool, limitReached bool, err error) {
	if frame == nil {
		return 0, false, false, errors.New("截图帧不能为空")
	}
	b := frame.Bounds()
	w, h := b.Dx(), b.Dy()
	if w != s.width || h != s.frameHeight {
		return 0, false, false, errors.New("滚动截图帧尺寸不一致")
	}
	if w <= 0 || h <= 0 {
		return 0, false, false, errors.New("截图帧尺寸无效")
	}

	norm := normalizeTopLeftNRGBA(frame)

	if s.prevFrame == nil {
		s.tailStrips = append(s.tailStrips, makeStripCopy(norm, 0, h, w))
		s.prevFrame = norm
		s.frameCount = 1
		s.totalHeight = h
		s.prevBodyStartInDoc = 0
		return h, false, false, nil
	}

	if s.frameCount >= s.maxFrames || s.totalHeight >= s.maxHeight {
		return 0, false, true, nil
	}

	if framesNearlyEqual(s.prevFrame, norm) {
		return 0, true, false, nil
	}

	signedDy, stickyT, stickyB, ok := matchScrollShift(s.prevFrame, norm, s.stickyTop, s.stickyBottom)
	if !ok || signedDy == 0 {
		s.unmatchedStreak++
		if s.unmatchedStreak >= 14 {
			added := s.resyncFrame(norm)
			if added > 0 {
				limit := s.frameCount >= s.maxFrames || s.totalHeight >= s.maxHeight
				return added, false, limit, nil
			}
		}
		return 0, true, false, nil
	}
	s.unmatchedStreak = 0

	if !s.stickyChecked {
		s.applyStickyBoundsFirstTime(stickyT, stickyB)
	}

	bodyLen := h - s.stickyTop - s.stickyBottom
	if bodyLen <= 8 {
		s.stickyTop = 0
		s.stickyBottom = 0
		s.prevBodyStartInDoc = 0
		bodyLen = h
	}

	if signedDy > 0 {
		s.lastDirection = 1
		newBodyStart := s.prevBodyStartInDoc + signedDy
		curBodyEnd := s.totalHeight - s.stickyBottom
		newBodyEnd := newBodyStart + bodyLen

		if newBodyEnd <= curBodyEnd {
			s.prevBodyStartInDoc = newBodyStart
			s.prevFrame = norm
			return 0, false, false, nil
		}

		extra := newBodyEnd - curBodyEnd
		if extra > bodyLen {
			extra = bodyLen
		}
		if s.totalHeight+extra > s.maxHeight {
			extra = s.maxHeight - s.totalHeight
			if extra <= 0 {
				return 0, false, true, nil
			}
			limitReached = true
		}

		srcStartY := h - s.stickyBottom - extra
		s.tailStrips = append(s.tailStrips, makeStripCopy(norm, srcStartY, extra, w))
		if s.stickyBottom > 0 {
			s.stickyFooter = copyRectRows(norm, h-s.stickyBottom, s.stickyBottom, w)
		}

		s.prevBodyStartInDoc = newBodyStart
		s.prevFrame = norm
		s.frameCount++
		s.totalHeight += extra
		if s.frameCount >= s.maxFrames || s.totalHeight >= s.maxHeight {
			limitReached = true
		}
		return extra, false, limitReached, nil
	}

	// signedDy < 0：向上逆向滚动，新历史内容仅分配 extra 行追加到 headStrips
	shift := -signedDy
	s.lastDirection = -1
	newBodyStart := s.prevBodyStartInDoc - shift

	if newBodyStart >= s.stickyTop {
		s.prevBodyStartInDoc = newBodyStart
		s.prevFrame = norm
		return 0, false, false, nil
	}

	extra := s.stickyTop - newBodyStart
	if extra > bodyLen {
		extra = bodyLen
	}
	if s.totalHeight+extra > s.maxHeight {
		extra = s.maxHeight - s.totalHeight
		if extra <= 0 {
			return 0, false, true, nil
		}
		limitReached = true
	}

	s.headStrips = append(s.headStrips, makeStripCopy(norm, s.stickyTop, extra, w))
	if s.stickyTop > 0 {
		s.stickyHeader = copyRectRows(norm, 0, s.stickyTop, w)
	}

	s.prevBodyStartInDoc = s.stickyTop
	s.prevFrame = norm
	s.frameCount++
	s.totalHeight += extra
	if s.frameCount >= s.maxFrames || s.totalHeight >= s.maxHeight {
		limitReached = true
	}
	return extra, false, limitReached, nil
}

// resyncFrame 在发生整屏瞬移导致 0% 重合时，按最近滚动方向插入新切片并推进 prevFrame 游标
func (s *scrollStitcher) resyncFrame(norm *image.NRGBA) int {
	s.unmatchedStreak = 0
	w, h := s.width, s.frameHeight
	bodyLen := h - s.stickyTop - s.stickyBottom
	if bodyLen <= 8 {
		bodyLen = h
		s.stickyTop = 0
		s.stickyBottom = 0
	}
	if s.totalHeight+bodyLen > s.maxHeight {
		bodyLen = s.maxHeight - s.totalHeight
	}
	if bodyLen <= 0 {
		s.prevFrame = norm
		return 0
	}

	if s.lastDirection < 0 {
		s.headStrips = append(s.headStrips, makeStripCopy(norm, s.stickyTop, bodyLen, w))
		if s.stickyTop > 0 {
			s.stickyHeader = copyRectRows(norm, 0, s.stickyTop, w)
		}
		s.prevBodyStartInDoc = s.stickyTop
	} else {
		curBodyEnd := s.totalHeight - s.stickyBottom
		s.tailStrips = append(s.tailStrips, makeStripCopy(norm, s.stickyTop, bodyLen, w))
		if s.stickyBottom > 0 {
			s.stickyFooter = copyRectRows(norm, h-s.stickyBottom, s.stickyBottom, w)
		}
		s.prevBodyStartInDoc = curBodyEnd
	}

	s.prevFrame = norm
	s.frameCount++
	s.totalHeight += bodyLen
	return bodyLen
}

// Result 仅在长截屏完成时一次性分配总画布并将所有增量切片顺序拷贝合成为 *image.NRGBA。
func (s *scrollStitcher) Result() *image.NRGBA {
	if s.prevFrame == nil || s.totalHeight <= 0 || s.width <= 0 {
		return nil
	}
	out := image.NewNRGBA(image.Rect(0, 0, s.width, s.totalHeight))
	rowBytes := s.width * 4
	dstY := 0

	appendBytes := func(pix []byte, rows int) {
		if rows <= 0 || len(pix) == 0 {
			return
		}
		for i := 0; i < rows && dstY < s.totalHeight; i++ {
			copy(out.Pix[dstY*out.Stride:dstY*out.Stride+rowBytes], pix[i*rowBytes:(i+1)*rowBytes])
			dstY++
		}
	}

	if s.stickyTop > 0 {
		appendBytes(s.stickyHeader, s.stickyTop)
	}
	for i := len(s.headStrips) - 1; i >= 0; i-- {
		appendBytes(s.headStrips[i].pix, s.headStrips[i].rows)
	}
	for i := 0; i < len(s.tailStrips); i++ {
		appendBytes(s.tailStrips[i].pix, s.tailStrips[i].rows)
	}
	if s.stickyBottom > 0 {
		appendBytes(s.stickyFooter, s.stickyBottom)
	}
	return out
}

// rowAtY 按绝对 Y 坐标从切片链中 O(strips) 定位行像素（无需拼接整张大图即可预览）
func (s *scrollStitcher) rowAtY(y int) ([]byte, int) {
	rowBytes := s.width * 4
	if y < 0 || y >= s.totalHeight {
		return nil, 0
	}
	cur := 0
	if s.stickyTop > 0 {
		if y < cur+s.stickyTop && len(s.stickyHeader) >= s.stickyTop*rowBytes {
			off := (y - cur) * rowBytes
			return s.stickyHeader[off : off+rowBytes], rowBytes
		}
		cur += s.stickyTop
	}
	for i := len(s.headStrips) - 1; i >= 0; i-- {
		st := &s.headStrips[i]
		if y < cur+st.rows {
			off := (y - cur) * rowBytes
			return st.pix[off : off+rowBytes], rowBytes
		}
		cur += st.rows
	}
	for i := 0; i < len(s.tailStrips); i++ {
		st := &s.tailStrips[i]
		if y < cur+st.rows {
			off := (y - cur) * rowBytes
			return st.pix[off : off+rowBytes], rowBytes
		}
		cur += st.rows
	}
	if s.stickyBottom > 0 && y < cur+s.stickyBottom && len(s.stickyFooter) >= s.stickyBottom*rowBytes {
		off := (y - cur) * rowBytes
		return s.stickyFooter[off : off+rowBytes], rowBytes
	}
	return nil, 0
}

// RenderPreviewBGRA 直接从增量切片按固定缩略图宽度采样生成 32bpp Top-Down BGRA 预览像素：
// 当长图等比缩放高度超过 maxThumbH 时，自动锁定到当前正在增长的一端（向上滚锁顶部，向下滚锁底部），
// 让每一条新增内容在预览窗内始终清晰可读。
func (s *scrollStitcher) RenderPreviewBGRA(thumbW, maxThumbH int) (bgra []byte, outW, outH int, fullScaledH int, pinTop bool) {
	if s.totalHeight <= 0 || s.width <= 0 || thumbW <= 0 || maxThumbH <= 0 {
		return nil, 0, 0, 0, false
	}
	outW = thumbW
	fullScaledH = maxInt(1, (s.totalHeight*thumbW+s.width/2)/s.width)
	outH = minInt(fullScaledH, maxThumbH)
	pinTop = s.lastDirection < 0

	// 在源图上对应的纵坐标起止窗口 [srcYStart .. srcYEnd)
	srcSpan := s.totalHeight
	srcStart := 0
	if fullScaledH > maxThumbH {
		srcSpan = maxInt(1, (outH*s.width)/thumbW)
		if srcSpan > s.totalHeight {
			srcSpan = s.totalHeight
		}
		if pinTop {
			srcStart = 0
		} else {
			srcStart = s.totalHeight - srcSpan
		}
	}

	bgra = make([]byte, outW*outH*4)
	for dy := 0; dy < outH; dy++ {
		sy := srcStart + (dy*srcSpan)/outH
		if sy >= s.totalHeight {
			sy = s.totalHeight - 1
		}
		srcRow, rowLen := s.rowAtY(sy)
		if len(srcRow) < rowLen || rowLen == 0 {
			continue
		}
		dstOff := dy * outW * 4
		for dx := 0; dx < outW; dx++ {
			sx := (dx * s.width) / outW
			if sx >= s.width {
				sx = s.width - 1
			}
			si := sx * 4
			di := dstOff + dx*4
			bgra[di+0] = srcRow[si+2] // B
			bgra[di+1] = srcRow[si+1] // G
			bgra[di+2] = srcRow[si+0] // R
			bgra[di+3] = 255
		}
	}
	return bgra, outW, outH, fullScaledH, pinTop
}

func cropNRGBA(src *image.NRGBA, rect image.Rectangle) *image.NRGBA {
	rect = rect.Intersect(src.Bounds())
	w, h := rect.Dx(), rect.Dy()
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for row := 0; row < h; row++ {
		srcStart := (rect.Min.Y+row)*src.Stride + rect.Min.X*4
		dstStart := row * out.Stride
		copy(out.Pix[dstStart:dstStart+w*4], src.Pix[srcStart:srcStart+w*4])
	}
	return out
}

func normalizeTopLeftNRGBA(img *image.NRGBA) *image.NRGBA {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if b.Min.X == 0 && b.Min.Y == 0 && img.Stride == w*4 {
		cp := image.NewNRGBA(image.Rect(0, 0, w, h))
		copy(cp.Pix, img.Pix[:h*img.Stride])
		return cp
	}
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	rowBytes := w * 4
	for y := 0; y < h; y++ {
		srcOff := (b.Min.Y+y)*img.Stride + b.Min.X*4
		copy(out.Pix[y*out.Stride:y*out.Stride+rowBytes], img.Pix[srcOff:srcOff+rowBytes])
	}
	return out
}

func sampleStepX(w int) int {
	step := w / 128
	if step < 1 {
		return 1
	}
	return step
}

func framesNearlyEqual(a, b *image.NRGBA) bool {
	w, h := a.Bounds().Dx(), a.Bounds().Dy()
	stepX := sampleStepX(w)
	stepY := 2
	if h > 900 {
		stepY = 3
	}
	var totalSamples, diffSamples int
	for y := 0; y < h; y += stepY {
		rowA := a.Pix[y*a.Stride:]
		rowB := b.Pix[y*b.Stride:]
		for x := 0; x < w; x += stepX {
			off := x * 4
			dr := absInt(int(rowA[off]) - int(rowB[off]))
			dg := absInt(int(rowA[off+1]) - int(rowB[off+1]))
			db := absInt(int(rowA[off+2]) - int(rowB[off+2]))
			totalSamples++
			if dr+dg+db > 14 {
				diffSamples++
			}
		}
	}
	if totalSamples == 0 {
		return true
	}
	if diffSamples < 10 {
		return true
	}
	return float64(diffSamples)/float64(totalSamples) <= 0.0008
}

func bgrasNearlyEqual(a, b []byte, w, h int) bool {
	if len(a) != len(b) || len(a) < w*h*4 {
		return false
	}
	stepX := sampleStepX(w)
	stepY := 3
	if h > 900 {
		stepY = 4
	}
	stride := w * 4
	var totalSamples, diffSamples int
	for y := 0; y < h; y += stepY {
		rowOff := y * stride
		for x := 0; x < w; x += stepX {
			off := rowOff + x*4
			dr := absInt(int(a[off+2]) - int(b[off+2]))
			dg := absInt(int(a[off+1]) - int(b[off+1]))
			db := absInt(int(a[off]) - int(b[off]))
			totalSamples++
			if dr+dg+db > 14 {
				diffSamples++
			}
		}
	}
	if totalSamples == 0 || diffSamples < 10 {
		return true
	}
	return float64(diffSamples)/float64(totalSamples) <= 0.0008
}

func rowTrimmedMeanAbsDiff(a *image.NRGBA, rowA int, b *image.NRGBA, rowB int, w, stepX int) float64 {
	pixA := a.Pix[rowA*a.Stride:]
	pixB := b.Pix[rowB*b.Stride:]

	if w < 160 {
		var sum, count int
		for x := 0; x < w; x += stepX {
			off := x * 4
			sum += absInt(int(pixA[off]) - int(pixB[off]))
			sum += absInt(int(pixA[off+1]) - int(pixB[off+1]))
			sum += absInt(int(pixA[off+2]) - int(pixB[off+2]))
			count += 3
		}
		if count == 0 {
			return 0
		}
		return float64(sum) / float64(count)
	}

	var chunkSum [matchChunks]int
	var chunkCnt [matchChunks]int
	for x := 0; x < w; x += stepX {
		ci := (x * matchChunks) / w
		if ci >= matchChunks {
			ci = matchChunks - 1
		}
		off := x * 4
		chunkSum[ci] += absInt(int(pixA[off]) - int(pixB[off]))
		chunkSum[ci] += absInt(int(pixA[off+1]) - int(pixB[off+1]))
		chunkSum[ci] += absInt(int(pixA[off+2]) - int(pixB[off+2]))
		chunkCnt[ci] += 3
	}

	var totalSum, totalCnt int
	maxChunkAvg := -1.0
	maxChunkIdx := -1
	for i := 0; i < matchChunks; i++ {
		if chunkCnt[i] == 0 {
			continue
		}
		avg := float64(chunkSum[i]) / float64(chunkCnt[i])
		if avg > maxChunkAvg {
			maxChunkAvg = avg
			maxChunkIdx = i
		}
		totalSum += chunkSum[i]
		totalCnt += chunkCnt[i]
	}

	if maxChunkIdx >= 0 && totalCnt > chunkCnt[maxChunkIdx] {
		totalSum -= chunkSum[maxChunkIdx]
		totalCnt -= chunkCnt[maxChunkIdx]
	}
	if totalCnt == 0 {
		return 0
	}
	return float64(totalSum) / float64(totalCnt)
}

func rowMaskedMeanAbsDiff(a *image.NRGBA, rowA int, b *image.NRGBA, rowB int, w, stepX int, mask uint8) float64 {
	pixA := a.Pix[rowA*a.Stride:]
	pixB := b.Pix[rowB*b.Stride:]
	var sum, count int
	for x := 0; x < w; x += stepX {
		ci := (x * matchChunks) / w
		if ci >= matchChunks {
			ci = matchChunks - 1
		}
		if mask&(1<<ci) == 0 {
			continue
		}
		off := x * 4
		sum += absInt(int(pixA[off]) - int(pixB[off]))
		sum += absInt(int(pixA[off+1]) - int(pixB[off+1]))
		sum += absInt(int(pixA[off+2]) - int(pixB[off+2]))
		count += 3
	}
	if count == 0 {
		return rowTrimmedMeanAbsDiff(a, rowA, b, rowB, w, stepX)
	}
	return float64(sum) / float64(count)
}

func rowPeakChunkEnergy(img *image.NRGBA, row, w, stepX int) float64 {
	pix := img.Pix[row*img.Stride:]
	var chunkSum [matchChunks]int
	var chunkCnt [matchChunks]int

	prevOff := 0
	for x := stepX; x < w; x += stepX {
		ci := (x * matchChunks) / w
		if ci >= matchChunks {
			ci = matchChunks - 1
		}
		off := x * 4
		chunkSum[ci] += absInt(int(pix[off]) - int(pix[prevOff]))
		chunkSum[ci] += absInt(int(pix[off+1]) - int(pix[prevOff+1]))
		chunkSum[ci] += absInt(int(pix[off+2]) - int(pix[prevOff+2]))
		chunkCnt[ci] += 3
		prevOff = off
	}

	var peak float64
	for i := 0; i < matchChunks; i++ {
		if chunkCnt[i] == 0 {
			continue
		}
		avg := float64(chunkSum[i]) / float64(chunkCnt[i])
		if avg > peak {
			peak = avg
		}
	}
	return peak
}

func matchScrollShift(prev, curr *image.NRGBA, knownTop, knownBot int) (bestSignedDy, stickyTop, stickyBot int, ok bool) {
	w, h := prev.Bounds().Dx(), prev.Bounds().Dy()
	stepX := sampleStepX(w)

	if h < 24 {
		return 0, 0, 0, false
	}

	stripH := h / 7
	if stripH < 18 {
		stripH = 18
	}
	if stripH > 56 {
		stripH = 56
	}
	if stripH > h/2 {
		stripH = h / 3
	}

	type rowInfo struct {
		energy  float64
		actMask uint8
		sig     [matchChunks * 3]uint8
	}
	rowsMeta := make([]rowInfo, h)
	rowEnergies := make([]float64, h)
	informativeTotal := 0
	for y := 0; y < h; y++ {
		pix := prev.Pix[y*prev.Stride:]
		var cSum [matchChunks * 3]int
		var cCnt [matchChunks]int
		var eSum [matchChunks]int
		prevOff := 0
		for x := 0; x < w; x += stepX {
			ci := (x * matchChunks) / w
			if ci >= matchChunks {
				ci = matchChunks - 1
			}
			off := x * 4
			cSum[ci*3+0] += int(pix[off])
			cSum[ci*3+1] += int(pix[off+1])
			cSum[ci*3+2] += int(pix[off+2])
			if x > 0 {
				eSum[ci] += absInt(int(pix[off]) - int(pix[prevOff]))
				eSum[ci] += absInt(int(pix[off+1]) - int(pix[prevOff+1]))
				eSum[ci] += absInt(int(pix[off+2]) - int(pix[prevOff+2]))
			}
			cCnt[ci]++
			prevOff = off
		}
		var peak float64
		var mask uint8
		for ci := 0; ci < matchChunks; ci++ {
			cnt := cCnt[ci]
			if cnt == 0 {
				continue
			}
			rowsMeta[y].sig[ci*3+0] = uint8(cSum[ci*3+0] / cnt)
			rowsMeta[y].sig[ci*3+1] = uint8(cSum[ci*3+1] / cnt)
			rowsMeta[y].sig[ci*3+2] = uint8(cSum[ci*3+2] / cnt)
			e := float64(eSum[ci]) / float64(cnt*3)
			if e >= 1.8 {
				mask |= 1 << ci
			}
			if e > peak {
				peak = e
			}
		}
		rowsMeta[y].energy = peak
		rowsMeta[y].actMask = mask
		rowEnergies[y] = peak
		if peak >= 2.0 {
			informativeTotal++
		}
	}

	currSig := make([][matchChunks * 3]uint8, h)
	for y := 0; y < h; y++ {
		pix := curr.Pix[y*curr.Stride:]
		var cSum [matchChunks * 3]int
		var cCnt [matchChunks]int
		for x := 0; x < w; x += stepX {
			ci := (x * matchChunks) / w
			if ci >= matchChunks {
				ci = matchChunks - 1
			}
			off := x * 4
			cSum[ci*3+0] += int(pix[off])
			cSum[ci*3+1] += int(pix[off+1])
			cSum[ci*3+2] += int(pix[off+2])
			cCnt[ci]++
		}
		for ci := 0; ci < matchChunks; ci++ {
			if cnt := cCnt[ci]; cnt > 0 {
				currSig[y][ci*3+0] = uint8(cSum[ci*3+0] / cnt)
				currSig[y][ci*3+1] = uint8(cSum[ci*3+1] / cnt)
				currSig[y][ci*3+2] = uint8(cSum[ci*3+2] / cnt)
			}
		}
	}

	sigRowDiff := func(py, cy int) int {
		a := &rowsMeta[py].sig
		b := &currSig[cy]
		mask := rowsMeta[py].actMask
		// 若该行只有部分分块存在真实气泡/文字，仅比对活跃分块，防止大片空白把错位气泡稀释进候选集
		if mask != 0 && mask != 0xFF {
			var sum, cnt int
			for ci := 0; ci < matchChunks; ci++ {
				if mask&(1<<ci) == 0 {
					continue
				}
				d := absInt(int(a[ci*3+0])-int(b[ci*3+0])) +
					absInt(int(a[ci*3+1])-int(b[ci*3+1])) +
					absInt(int(a[ci*3+2])-int(b[ci*3+2]))
				sum += d
				cnt += 3
			}
			if cnt > 0 {
				return sum / cnt
			}
		}
		var sum, max1, max2 int
		for ci := 0; ci < matchChunks; ci++ {
			d := absInt(int(a[ci*3+0])-int(b[ci*3+0])) +
				absInt(int(a[ci*3+1])-int(b[ci*3+1])) +
				absInt(int(a[ci*3+2])-int(b[ci*3+2]))
			sum += d
			if d >= max1 {
				max2 = max1
				max1 = d
			} else if d > max2 {
				max2 = d
			}
		}
		return (sum - max1 - max2) / ((matchChunks - 2) * 3)
	}

	searchLo := knownTop + 2
	searchHi := h - knownBot - stripH - 2
	if searchHi <= searchLo {
		searchLo = 2
		searchHi = h - stripH - 2
	}

	type anchor struct {
		y      int
		energy float64
	}
	var anchors []anchor
	stepYAnchor := maxInt(8, stripH/3)
	for y := searchHi; y >= searchLo; y -= stepYAnchor {
		var peakE float64
		var actRows int
		for r := 0; r < stripH; r += 2 {
			e := rowEnergies[y+r]
			if e > peakE {
				peakE = e
			}
			if e >= 2.0 {
				actRows++
			}
		}
		if actRows >= 3 || peakE >= 3.0 {
			anchors = append(anchors, anchor{y: y, energy: peakE})
		}
	}
	if len(anchors) > 10 {
		picked := make([]anchor, 0, 10)
		for i := 0; i < 10; i++ {
			idx := (i * (len(anchors) - 1)) / 9
			picked = append(picked, anchors[idx])
		}
		anchors = picked
	}
	if len(anchors) == 0 {
		for _, frac := range []float64{0.78, 0.62, 0.45, 0.28, 0.14} {
			ay := clampInt(int(float64(h)*frac)-stripH/2, 2, maxInt(2, h-stripH-2))
			anchors = append(anchors, anchor{y: ay, energy: 1})
		}
	}

	minOverlap := clampInt(h/10, 28, 64)
	if h < 160 {
		minOverlap = maxInt(16, h/4)
	}
	maxShift := h - minOverlap - knownTop - knownBot
	if maxShift < 4 {
		maxShift = h - 10
	}
	if maxShift < 2 {
		return 0, 0, 0, false
	}

	type candScore struct {
		dy    int
		score int
		hits  int
	}
	posTotSum := make([]int, maxShift+1)
	posTotCnt := make([]int, maxShift+1)
	posHits := make([]int, maxShift+1)
	negTotSum := make([]int, maxShift+1)
	negTotCnt := make([]int, maxShift+1)
	negHits := make([]int, maxShift+1)

	// 1px 全精度块指纹粗筛：累计同一位移在所有有效锚点下的总平均误差，防止单个弱锚点误入 Top-K
	for _, anc := range anchors {
		maxPosDy := minInt(maxShift, anc.y-2)
		for dy := 2; dy <= maxPosDy; dy++ {
			currY := anc.y - dy
			var sigSum, samples int
			for r := 0; r < stripH; r += 3 {
				sigSum += sigRowDiff(anc.y+r, currY+r)
				samples++
			}
			if samples > 0 {
				posTotSum[dy] += sigSum
				posTotCnt[dy] += samples
				if sigSum/samples <= 24 {
					posHits[dy]++
				}
			}
		}

		maxNegShift := minInt(maxShift, h-stripH-2-anc.y)
		for shift := 2; shift <= maxNegShift; shift++ {
			currY := anc.y + shift
			var sigSum, samples int
			for r := 0; r < stripH; r += 3 {
				sigSum += sigRowDiff(anc.y+r, currY+r)
				samples++
			}
			if samples > 0 {
				negTotSum[shift] += sigSum
				negTotCnt[shift] += samples
				if sigSum/samples <= 24 {
					negHits[shift]++
				}
			}
		}
	}

	pickTopK := func(sumArr, cntArr, hitsArr []int, sign, k int) []int {
		var list []candScore
		for s := 2; s <= maxShift; s++ {
			if hitsArr[s] > 0 && cntArr[s] > 0 {
				meanErr := sumArr[s] / cntArr[s]
				if meanErr <= 26 {
					list = append(list, candScore{dy: s * sign, score: meanErr, hits: hitsArr[s]})
				}
			}
		}
		if len(list) <= k {
			out := make([]int, len(list))
			for i, c := range list {
				out[i] = c.dy
			}
			return out
		}
		for i := 0; i < k; i++ {
			bestIdx := i
			for j := i + 1; j < len(list); j++ {
				if list[j].score < list[bestIdx].score ||
					(list[j].score == list[bestIdx].score && list[j].hits > list[bestIdx].hits) {
					bestIdx = j
				}
			}
			list[i], list[bestIdx] = list[bestIdx], list[i]
		}
		out := make([]int, k)
		for i := 0; i < k; i++ {
			out[i] = list[i].dy
		}
		return out
	}

	topPos := pickTopK(posTotSum, posTotCnt, posHits, 1, 16)
	topNeg := pickTopK(negTotSum, negTotCnt, negHits, -1, 16)

	bestScore := math.MaxFloat64
	bestSignedDy = 0

	evalCandidate := func(signedDy int) {
		var ovStart, ovEnd int
		if signedDy > 0 {
			ovStart = knownTop + signedDy
			ovEnd = h - knownBot
		} else {
			shift := -signedDy
			ovStart = knownTop
			ovEnd = h - knownBot - shift
		}
		if ovEnd-ovStart < minOverlap {
			return
		}

		var inlierAllSum, inlierActSum float64
		var allRows, inlierAllRows, activeRows, inlierActRows int
		stepY := 2
		if ovEnd-ovStart > 320 {
			stepY = 3
		}
		for py := ovStart; py < ovEnd; py += stepY {
			cy := py - signedDy
			d := rowTrimmedMeanAbsDiff(prev, py, curr, cy, w, stepX)
			allRows++
			if d <= 15.0 {
				inlierAllSum += d
				inlierAllRows++
			}
			if rowEnergies[py] >= 2.0 {
				dAct := d
				if rowsMeta[py].actMask != 0 && rowsMeta[py].actMask != 0xFF {
					dAct = rowMaskedMeanAbsDiff(prev, py, curr, cy, w, stepX, rowsMeta[py].actMask)
				}
				activeRows++
				if dAct <= 18.0 {
					inlierActSum += dAct
					inlierActRows++
				}
			}
		}
		inlierAllRatio := float64(inlierAllRows) / float64(maxInt(1, allRows))
		if allRows == 0 || inlierAllRatio < 0.50 {
			return
		}

		inlierAllMean := inlierAllSum / float64(maxInt(1, inlierAllRows))
		score := inlierAllMean + (1.0-inlierAllRatio)*8.0

		if informativeTotal >= 8 {
			minNeededActive := minInt(8, maxInt(3, informativeTotal/6))
			inlierActRatio := float64(inlierActRows) / float64(maxInt(1, activeRows))
			if activeRows < minNeededActive || inlierActRatio < 0.52 {
				return
			}
			inlierActMean := inlierActSum / float64(maxInt(1, inlierActRows))
			if inlierActMean > 13.5 || inlierAllMean > 11.0 {
				return
			}
			coverageBonus := float64(minInt(inlierActRows, 100)) * 0.005
			score = inlierActMean*0.75 + inlierAllMean*0.25 + (1.0-inlierActRatio)*12.0 + (1.0-inlierAllRatio)*6.0 - coverageBonus
		} else if inlierAllMean > 7.5 {
			return
		}

		if score < bestScore {
			bestScore = score
			bestSignedDy = signedDy
		}
	}

	for _, dy := range topPos {
		evalCandidate(dy)
	}
	for _, dy := range topNeg {
		evalCandidate(dy)
	}

	if bestSignedDy == 0 {
		return 0, 0, 0, false
	}
	stickyTop, stickyBot = estimateStickyForShift(prev, curr, bestSignedDy, w, stepX, knownTop, knownBot, rowEnergies)
	return bestSignedDy, stickyTop, stickyBot, true
}

func estimateStickyForShift(prev, curr *image.NRGBA, signedDy, w, stepX, knownTop, knownBot int, rowEnergies []float64) (top, bot int) {
	if knownTop > 0 || knownBot > 0 {
		return knownTop, knownBot
	}
	h := prev.Bounds().Dy()
	maxTop := minInt(120, h/5)
	maxBot := minInt(120, h/5)
	shift := absInt(signedDy)

	top = 0
	blankRun := 0
	for y := 0; y < maxTop && y+shift < h; y++ {
		staticErr := rowTrimmedMeanAbsDiff(prev, y, curr, y, w, stepX)
		if rowEnergies[y] < 4.0 {
			blankRun++
			if staticErr <= 1.5 && blankRun <= 14 {
				continue
			}
			break
		}
		blankRun = 0
		var shiftErr float64
		if signedDy > 0 {
			shiftErr = rowTrimmedMeanAbsDiff(prev, y+shift, curr, y, w, stepX)
		} else {
			shiftErr = rowTrimmedMeanAbsDiff(prev, y, curr, y+shift, w, stepX)
		}
		if staticErr <= 1.8 && staticErr+12.0 < shiftErr {
			top = y + 1
		} else {
			break
		}
	}

	bot = 0
	blankRun = 0
	for y := h - 1; y >= h-maxBot && y-shift >= 0; y-- {
		staticErr := rowTrimmedMeanAbsDiff(prev, y, curr, y, w, stepX)
		if rowEnergies[y] < 4.0 {
			blankRun++
			if staticErr <= 1.5 && blankRun <= 14 {
				continue
			}
			break
		}
		blankRun = 0
		var shiftErr float64
		if signedDy > 0 {
			shiftErr = rowTrimmedMeanAbsDiff(prev, y, curr, y-shift, w, stepX)
		} else {
			shiftErr = rowTrimmedMeanAbsDiff(prev, y-shift, curr, y, w, stepX)
		}
		if staticErr <= 1.8 && staticErr+12.0 < shiftErr {
			bot = h - y
		} else {
			break
		}
	}

	if top+bot >= h/2 {
		return 0, 0
	}
	return top, bot
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func clampInt(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
