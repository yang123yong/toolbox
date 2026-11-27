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
		return 0, true, false, nil
	}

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
		energy float64
		sig    [matchChunks * 3]uint8 // 每行 8 个横向分块的 RGB 均值指纹，用于 1px 全精度 O(1) 粗筛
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
		for ci := 0; ci < matchChunks; ci++ {
			cnt := cCnt[ci]
			if cnt == 0 {
				continue
			}
			rowsMeta[y].sig[ci*3+0] = uint8(cSum[ci*3+0] / cnt)
			rowsMeta[y].sig[ci*3+1] = uint8(cSum[ci*3+1] / cnt)
			rowsMeta[y].sig[ci*3+2] = uint8(cSum[ci*3+2] / cnt)
			if e := float64(eSum[ci]) / float64(cnt*3); e > peak {
				peak = e
			}
		}
		rowsMeta[y].energy = peak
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
		var sum, maxC int
		for ci := 0; ci < matchChunks; ci++ {
			d := absInt(int(a[ci*3+0])-int(b[ci*3+0])) +
				absInt(int(a[ci*3+1])-int(b[ci*3+1])) +
				absInt(int(a[ci*3+2])-int(b[ci*3+2]))
			sum += d
			if d > maxC {
				maxC = d
			}
		}
		// 剔除差异最大的一块后换算为平均单通道差 (约 0~255)
		return (sum - maxC) / ((matchChunks - 1) * 3)
	}

	searchLo := maxInt(knownTop+4, h/8)
	searchHi := h - knownBot - stripH - 4
	if searchHi <= searchLo {
		searchLo = 4
		searchHi = h - stripH - 4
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
	if len(anchors) > 8 {
		picked := make([]anchor, 0, 8)
		for i := 0; i < 8; i++ {
			idx := (i * (len(anchors) - 1)) / 7
			picked = append(picked, anchors[idx])
		}
		anchors = picked
	}
	if len(anchors) == 0 {
		for _, frac := range []float64{0.72, 0.56, 0.40, 0.25} {
			ay := clampInt(int(float64(h)*frac)-stripH/2, 4, maxInt(4, h-stripH-4))
			anchors = append(anchors, anchor{y: ay, energy: 1})
		}
	}

	minOverlap := clampInt(h/6, 36, 96)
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

	// 1px 全精度块指纹粗筛：绝不跳过 1px 锐利字体或高纹理行，同时将粗筛耗时保持在 1ms 内
	for _, anc := range anchors {
		maxPosDy := minInt(maxShift, anc.y-2)
		for dy := 2; dy <= maxPosDy; dy++ {
			currY := anc.y - dy
			var sigSum, samples int
			for r := 0; r < stripH; r += 3 {
				sigSum += sigRowDiff(anc.y+r, currY+r)
				samples++
			}
			if samples > 0 && sigSum/samples <= 12 {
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
			if samples > 0 && sigSum/samples <= 12 {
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

		var allSum, activeSum float64
		var allRows, activeRows int
		stepY := 2
		if ovEnd-ovStart > 320 {
			stepY = 3
		}
		for py := ovStart; py < ovEnd; py += stepY {
			cy := py - signedDy
			d := rowTrimmedMeanAbsDiff(prev, py, curr, cy, w, stepX)
			allSum += d
			allRows++
			if rowEnergies[py] >= 2.0 {
				activeSum += d
				activeRows++
			}
		}
		if allRows == 0 {
			return
		}

		allMean := allSum / float64(allRows)
		score := allMean

		if informativeTotal >= 8 {
			minNeededActive := minInt(8, maxInt(3, informativeTotal/6))
			if activeRows < minNeededActive {
				return
			}
			activeMean := activeSum / float64(activeRows)
			if activeMean > 10.5 || allMean > 8.5 {
				return
			}
			// 兼顾匹配精度与大重叠覆盖度，防止小边缘巧合覆盖大面积真实对齐
			coverageBonus := float64(minInt(activeRows, 120)) * 0.015
			score = activeMean*0.75 + allMean*0.25 - coverageBonus
		} else if allMean > 6.5 {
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
	maxTop := h / 3
	maxBot := h / 3
	shift := absInt(signedDy)

	top = 0
	for y := 0; y < maxTop && y+shift < h; y++ {
		staticErr := rowTrimmedMeanAbsDiff(prev, y, curr, y, w, stepX)
		if rowEnergies[y] < 3.5 {
			if staticErr <= 1.5 {
				continue
			}
			break
		}
		var shiftErr float64
		if signedDy > 0 {
			shiftErr = rowTrimmedMeanAbsDiff(prev, y+shift, curr, y, w, stepX)
		} else {
			shiftErr = rowTrimmedMeanAbsDiff(prev, y, curr, y+shift, w, stepX)
		}
		if staticErr <= 2.0 && staticErr+10.0 < shiftErr {
			top = y + 1
		} else {
			break
		}
	}

	bot = 0
	for y := h - 1; y >= h-maxBot && y-shift >= 0; y-- {
		staticErr := rowTrimmedMeanAbsDiff(prev, y, curr, y, w, stepX)
		if rowEnergies[y] < 3.5 {
			if staticErr <= 1.5 {
				continue
			}
			break
		}
		var shiftErr float64
		if signedDy > 0 {
			shiftErr = rowTrimmedMeanAbsDiff(prev, y, curr, y-shift, w, stepX)
		} else {
			shiftErr = rowTrimmedMeanAbsDiff(prev, y-shift, curr, y, w, stepX)
		}
		if staticErr <= 2.0 && staticErr+10.0 < shiftErr {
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
