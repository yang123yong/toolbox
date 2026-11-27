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

// scrollStitcher 负责将连续滚动捕获的同宽桌面帧去重拼接为无缝长图。
// 支持双向滚屏（向下滚动追加到底部 / 向上逆向滚动历史消息追加到顶部），
// 并在来回微调滚动时通过视口坐标追踪自动去重，同时处理吸顶与吸底固定栏。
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

	prevFrame *image.NRGBA
	canvas    *image.NRGBA
}

func newScrollStitcher(width, frameHeight int) *scrollStitcher {
	return &scrollStitcher{
		width:       width,
		frameHeight: frameHeight,
		maxFrames:   defaultMaxScrollFrames,
		maxHeight:   defaultMaxScrollHeight,
	}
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
		s.canvas = image.NewNRGBA(image.Rect(0, 0, w, h))
		copy(s.canvas.Pix, norm.Pix)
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

	// signedDy > 0: 向下滚动（内容上移）；signedDy < 0: 向上逆向滚动（内容下移）
	signedDy, stickyT, stickyB, ok := matchScrollShift(s.prevFrame, norm, s.stickyTop, s.stickyBottom)
	if !ok || signedDy == 0 {
		s.unmatchedStreak++
		// 若连续多帧（如瞬间拖动滚动条跨过整屏、完全丧失物理重合）都无法对上旧帧，自动重同步新视口，防止后续计数永久卡死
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
		s.stickyTop = stickyT
		s.stickyBottom = stickyB
		s.stickyChecked = true
		// 首次检测到吸顶栏后，prevFrame 主体首行位于 stickyTop
		s.prevBodyStartInDoc = s.stickyTop
	}

	bodyLen := h - s.stickyTop - s.stickyBottom
	if bodyLen <= 8 {
		s.stickyTop = 0
		s.stickyBottom = 0
		s.prevBodyStartInDoc = 0
		bodyLen = h
	}

	rowBytes := w * 4

	if signedDy > 0 {
		// 向下滚动：内容上移 signedDy，视口主体在长图中的新起点下移
		s.lastDirection = 1
		newBodyStart := s.prevBodyStartInDoc + signedDy
		curBodyEnd := s.totalHeight - s.stickyBottom
		newBodyEnd := newBodyStart + bodyLen

		if newBodyEnd <= curBodyEnd {
			// 仍在已拼接区域内部来回微调滚动，仅更新视口位置不重复追加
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

		nextTotalHeight := s.totalHeight + extra
		nextCanvas := image.NewNRGBA(image.Rect(0, 0, w, nextTotalHeight))
		// 复制已有主体部分 [0 .. curBodyEnd)
		for y := 0; y < curBodyEnd; y++ {
			copy(
				nextCanvas.Pix[y*nextCanvas.Stride:y*nextCanvas.Stride+rowBytes],
				s.canvas.Pix[y*s.canvas.Stride:y*s.canvas.Stride+rowBytes],
			)
		}
		// 追加新增底部主体 [h-stickyBottom-extra .. h)（含最新的底栏）
		srcStartY := h - s.stickyBottom - extra
		appendLen := extra + s.stickyBottom
		for i := 0; i < appendLen; i++ {
			dstY := curBodyEnd + i
			srcY := srcStartY + i
			copy(
				nextCanvas.Pix[dstY*nextCanvas.Stride:dstY*nextCanvas.Stride+rowBytes],
				norm.Pix[srcY*norm.Stride:srcY*norm.Stride+rowBytes],
			)
		}

		s.canvas = nextCanvas
		s.prevBodyStartInDoc = newBodyStart
		s.prevFrame = norm
		s.frameCount++
		s.totalHeight = nextTotalHeight
		if s.frameCount >= s.maxFrames || s.totalHeight >= s.maxHeight {
			limitReached = true
		}
		return extra, false, limitReached, nil
	}

	// signedDy < 0：向上逆向滚动，新历史内容从顶部进入
	shift := -signedDy
	s.lastDirection = -1
	newBodyStart := s.prevBodyStartInDoc - shift

	if newBodyStart >= s.stickyTop {
		// 仍在已拼接区域内部回滚，不重复前置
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

	nextTotalHeight := s.totalHeight + extra
	nextCanvas := image.NewNRGBA(image.Rect(0, 0, w, nextTotalHeight))

	// 1. 写入当前帧的吸顶栏 + 新增顶部历史主体 [0 .. stickyTop + extra)
	topCopyLen := s.stickyTop + extra
	for y := 0; y < topCopyLen; y++ {
		copy(
			nextCanvas.Pix[y*nextCanvas.Stride:y*nextCanvas.Stride+rowBytes],
			norm.Pix[y*norm.Stride:y*norm.Stride+rowBytes],
		)
	}
	// 2. 紧接原拼接图主体及底栏 [stickyTop .. s.totalHeight)
	remainLen := s.totalHeight - s.stickyTop
	for i := 0; i < remainLen; i++ {
		dstY := topCopyLen + i
		srcY := s.stickyTop + i
		copy(
			nextCanvas.Pix[dstY*nextCanvas.Stride:dstY*nextCanvas.Stride+rowBytes],
			s.canvas.Pix[srcY*s.canvas.Stride:srcY*s.canvas.Stride+rowBytes],
		)
	}

	s.canvas = nextCanvas
	s.prevBodyStartInDoc = s.stickyTop
	s.prevFrame = norm
	s.frameCount++
	s.totalHeight = nextTotalHeight
	if s.frameCount >= s.maxFrames || s.totalHeight >= s.maxHeight {
		limitReached = true
	}
	return extra, false, limitReached, nil
}

func (s *scrollStitcher) Result() *image.NRGBA {
	return s.canvas
}

// resyncFrame 在发生整屏瞬移导致 0% 重合时，将新帧按最近滚动方向平滑接入长图并推进 prevFrame 游标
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

	rowBytes := w * 4
	nextTotalHeight := s.totalHeight + bodyLen
	nextCanvas := image.NewNRGBA(image.Rect(0, 0, w, nextTotalHeight))

	if s.lastDirection < 0 {
		topCopyLen := s.stickyTop + bodyLen
		for y := 0; y < topCopyLen; y++ {
			copy(
				nextCanvas.Pix[y*nextCanvas.Stride:y*nextCanvas.Stride+rowBytes],
				norm.Pix[y*norm.Stride:y*norm.Stride+rowBytes],
			)
		}
		remainLen := s.totalHeight - s.stickyTop
		for i := 0; i < remainLen; i++ {
			dstY := topCopyLen + i
			srcY := s.stickyTop + i
			copy(
				nextCanvas.Pix[dstY*nextCanvas.Stride:dstY*nextCanvas.Stride+rowBytes],
				s.canvas.Pix[srcY*s.canvas.Stride:srcY*s.canvas.Stride+rowBytes],
			)
		}
		s.prevBodyStartInDoc = s.stickyTop
	} else {
		curBodyEnd := s.totalHeight - s.stickyBottom
		for y := 0; y < curBodyEnd; y++ {
			copy(
				nextCanvas.Pix[y*nextCanvas.Stride:y*nextCanvas.Stride+rowBytes],
				s.canvas.Pix[y*s.canvas.Stride:y*s.canvas.Stride+rowBytes],
			)
		}
		srcStart := s.stickyTop
		appendLen := bodyLen + s.stickyBottom
		for i := 0; i < appendLen && curBodyEnd+i < nextTotalHeight; i++ {
			dstY := curBodyEnd + i
			srcY := srcStart + i
			if srcY >= h {
				break
			}
			copy(
				nextCanvas.Pix[dstY*nextCanvas.Stride:dstY*nextCanvas.Stride+rowBytes],
				norm.Pix[srcY*norm.Stride:srcY*norm.Stride+rowBytes],
			)
		}
		s.prevBodyStartInDoc = curBodyEnd
	}

	s.canvas = nextCanvas
	s.prevFrame = norm
	s.frameCount++
	s.totalHeight = nextTotalHeight
	return bodyLen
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

// bgrasNearlyEqual 在不分配/不转换 NRGBA 的情况下直接对两帧 raw BGRA 做轻量采样快筛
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

// matchScrollShift 双向搜索最佳垂直滚动位移：
// 返回 signedDy > 0 表示向下滚动（内容上移）；signedDy < 0 表示向上逆向滚动（内容下移）。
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
		energy   float64
		actMask  uint8                  // 标记哪些横向分块存在真实气泡/文字边缘（避免空白分块稀释误差）
		sig      [matchChunks * 3]uint8 // 每行 8 个横向分块的 RGB 均值指纹，用于 1px 全精度 O(1) 粗筛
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
		// 剔除差异最大的 2 块（容忍 25% 宽度的滚动条/动图表情）后换算为平均单通道差 (0~255)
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

	candPos := make([]bool, maxShift+1) // 向下滚动 (+dy)
	candNeg := make([]bool, maxShift+1) // 向上逆向滚动 (-shift)

	// 1px 全精度块指纹粗筛：绝不跳过 1px 锐利字体或高纹理行，并容忍局部动图表情波动
	for _, anc := range anchors {
		maxPosDy := minInt(maxShift, anc.y-2)
		for dy := 2; dy <= maxPosDy; dy++ {
			currY := anc.y - dy
			var sigSum, samples int
			for r := 0; r < stripH; r += 3 {
				sigSum += sigRowDiff(anc.y+r, currY+r)
				samples++
			}
			if samples > 0 && sigSum/samples <= 22 {
				candPos[dy] = true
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
			if samples > 0 && sigSum/samples <= 22 {
				candNeg[shift] = true
			}
		}
	}

	bestScore := math.MaxFloat64
	bestSignedDy = 0

	evalCandidate := func(signedDy int) {
		topProbe, botProbe := estimateStickyForShift(prev, curr, signedDy, w, stepX, knownTop, knownBot, rowEnergies)

		var ovStart, ovEnd int
		if signedDy > 0 {
			ovStart = topProbe + signedDy
			ovEnd = h - botProbe
		} else {
			shift := -signedDy
			ovStart = topProbe
			ovEnd = h - botProbe - shift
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
			if d <= 12.0 {
				inlierAllSum += d
				inlierAllRows++
			}
			if rowEnergies[py] >= 2.0 {
				// 仅在稀疏非空白分块上核验气泡/文字本身是否真对齐，避免大量空白分块把错位气泡稀释到及格线以下
				dAct := d
				if rowsMeta[py].actMask != 0 && rowsMeta[py].actMask != 0xFF {
					dAct = rowMaskedMeanAbsDiff(prev, py, curr, cy, w, stepX, rowsMeta[py].actMask)
				}
				activeRows++
				if dAct <= 13.5 {
					inlierActSum += dAct
					inlierActRows++
				}
			}
		}
		inlierAllRatio := float64(inlierAllRows) / float64(allRows)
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
			if inlierActMean > 9.5 || inlierAllMean > 8.5 {
				return
			}
			// 误差精度 + 活跃行匹配率主导，轻微偏爱大重合打破平局
			coverageBonus := float64(minInt(inlierActRows, 100)) * 0.005
			score = inlierActMean*0.75 + inlierAllMean*0.25 + (1.0-inlierActRatio)*12.0 + (1.0-inlierAllRatio)*6.0 - coverageBonus
		} else if inlierAllMean > 6.5 {
			return
		}

		if score < bestScore {
			bestScore = score
			bestSignedDy = signedDy
			stickyTop = topProbe
			stickyBot = botProbe
		}
	}

	for s := 2; s <= maxShift; s++ {
		if candPos[s] {
			evalCandidate(s)
		}
		if candNeg[s] {
			evalCandidate(-s)
		}
	}

	if bestSignedDy == 0 {
		return 0, 0, 0, false
	}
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
