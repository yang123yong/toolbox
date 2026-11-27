package screenshot

import (
	"errors"
	"image"
	"math"
)

const (
	defaultMaxScrollFrames = 60
	defaultMaxScrollHeight = 18000
	matchChunks            = 8
)

// scrollStitcher 负责将连续滚动捕获的同宽桌面帧去重拼接为无缝长图。
// 采用分块局域梯度锚点与分段截尾均值匹配：无需界面存在滚动条，也能适配大面积纯白/纯灰背景的聊天窗口与文档。
type scrollStitcher struct {
	width         int
	frameHeight   int
	maxFrames     int
	maxHeight     int
	frameCount    int
	totalHeight   int
	stickyTop     int
	stickyBottom  int
	stickyChecked bool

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

// AddFrame 追加一帧并尝试垂直拼接，返回本次新增的像素高度、是否与上一帧几乎相同、以及是否达到拼接上限。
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
		return h, false, false, nil
	}

	if s.frameCount >= s.maxFrames || s.totalHeight >= s.maxHeight {
		return 0, false, true, nil
	}

	if framesNearlyEqual(s.prevFrame, norm) {
		return 0, true, false, nil
	}

	dy, stickyT, stickyB, ok := matchScrollShift(s.prevFrame, norm, s.stickyTop, s.stickyBottom)
	if !ok || dy <= 0 {
		return 0, true, false, nil
	}

	if !s.stickyChecked {
		s.stickyTop = stickyT
		s.stickyBottom = stickyB
		s.stickyChecked = true
	}

	bodyBottomInFrame := h - s.stickyBottom
	if bodyBottomInFrame <= s.stickyTop {
		s.stickyBottom = 0
		bodyBottomInFrame = h
	}

	newBodyStart := bodyBottomInFrame - dy
	if newBodyStart < s.stickyTop {
		newBodyStart = s.stickyTop
		dy = bodyBottomInFrame - newBodyStart
	}
	if dy <= 0 {
		return 0, true, false, nil
	}

	if s.totalHeight+dy > s.maxHeight {
		dy = s.maxHeight - s.totalHeight
		if dy <= 0 {
			return 0, false, true, nil
		}
		limitReached = true
	}

	bodyPrefixHeight := s.totalHeight - s.stickyBottom
	if bodyPrefixHeight < 0 {
		bodyPrefixHeight = s.totalHeight
	}
	appendSliceHeight := dy + s.stickyBottom
	nextTotalHeight := bodyPrefixHeight + appendSliceHeight

	nextCanvas := image.NewNRGBA(image.Rect(0, 0, w, nextTotalHeight))
	rowBytes := w * 4
	for y := 0; y < bodyPrefixHeight; y++ {
		copy(
			nextCanvas.Pix[y*nextCanvas.Stride:y*nextCanvas.Stride+rowBytes],
			s.canvas.Pix[y*s.canvas.Stride:y*s.canvas.Stride+rowBytes],
		)
	}
	srcStartY := bodyBottomInFrame - dy
	for i := 0; i < appendSliceHeight; i++ {
		dstY := bodyPrefixHeight + i
		srcY := srcStartY + i
		copy(
			nextCanvas.Pix[dstY*nextCanvas.Stride:dstY*nextCanvas.Stride+rowBytes],
			norm.Pix[srcY*norm.Stride:srcY*norm.Stride+rowBytes],
		)
	}

	s.canvas = nextCanvas
	s.prevFrame = norm
	s.frameCount++
	s.totalHeight = nextTotalHeight
	if s.frameCount >= s.maxFrames || s.totalHeight >= s.maxHeight {
		limitReached = true
	}
	return dy, false, limitReached, nil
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

// framesNearlyEqual 兼容大留白稀疏文字界面（如聊天窗/文档）：
// 仅当整体采样变化不足 10 个点或占比 <= 0.08% 时才视为静止帧，避免因空白背景过宽漏掉正常滚动。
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

// rowTrimmedMeanAbsDiff 分 8 段计算两行平均单通道差异，并在较宽区域自动剔除差异最大的 1 段：
// 既不盲裁右侧内容，又能天然抵抗左右滚动条滑块移动、闪烁角标或动图头像干扰。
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

// rowPeakChunkEnergy 按水平分块计算一行中最活跃分块的水平梯度能量。
// 即使整行 85% 是纯白/纯灰背景、只有角落有一条短聊天气泡，也能准确识别出有效内容行。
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

func matchScrollShift(prev, curr *image.NRGBA, knownTop, knownBot int) (bestDy, stickyTop, stickyBot int, ok bool) {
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

	// 预先计算每行局域纹理能量，便于锚点挑选与有效行加权验证
	rowEnergies := make([]float64, h)
	informativeTotal := 0
	for y := 0; y < h; y++ {
		e := rowPeakChunkEnergy(prev, y, w, stepX)
		rowEnergies[y] = e
		if e >= 2.0 {
			informativeTotal++
		}
	}

	searchLo := maxInt(knownTop+4, h/6)
	searchHi := h - knownBot - stripH - 4
	if searchHi <= searchLo {
		searchLo = 4
		searchHi = h - stripH - 4
	}

	type anchor struct {
		y      int
		energy float64
	}
	// 在全可滚动区按高->中->低分段挑选分布均匀的高纹理锚点带，避免大幅滚动或大留白丢失锚点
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
	// 下采样保留最多 8 条分布均匀的锚点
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

	minOverlap := minInt(32, maxInt(12, h/6))
	maxDy := h - minOverlap - knownTop - knownBot
	if maxDy < 4 {
		maxDy = h - 10
	}
	if maxDy < 2 {
		return 0, 0, 0, false
	}

	// 使用确定性布尔数组收集候选 dy（允许 >= 2px 慢速滚轮，避免 Go map 遍历随机性）
	candidates := make([]bool, maxDy+1)
	for _, anc := range anchors {
		maxAncDy := minInt(maxDy, anc.y-2)
		for dy := 2; dy <= maxAncDy; dy++ {
			currY := anc.y - dy
			var stripDiff float64
			var samples int
			for r := 0; r < stripH; r += 3 {
				stripDiff += rowTrimmedMeanAbsDiff(prev, anc.y+r, curr, currY+r, w, stepX)
				samples++
			}
			if samples > 0 && stripDiff/float64(samples) <= 9.5 {
				candidates[dy] = true
			}
		}
	}

	bestScore := math.MaxFloat64
	bestDy = 0

	for dy := 2; dy <= maxDy; dy++ {
		if !candidates[dy] {
			continue
		}
		topProbe, botProbe := estimateStickyForShift(prev, curr, dy, w, stepX, knownTop, knownBot, rowEnergies)
		ovStart := topProbe + dy
		ovEnd := h - botProbe
		if ovEnd-ovStart < minOverlap {
			continue
		}

		var allSum, activeSum float64
		var allRows, activeRows int
		stepY := 2
		if ovEnd-ovStart > 320 {
			stepY = 3
		}
		for py := ovStart; py < ovEnd; py += stepY {
			d := rowTrimmedMeanAbsDiff(prev, py, curr, py-dy, w, stepX)
			allSum += d
			allRows++
			if rowEnergies[py] >= 2.0 {
				activeSum += d
				activeRows++
			}
		}
		if allRows == 0 {
			continue
		}

		allMean := allSum / float64(allRows)
		score := allMean

		// 若原图本身存在有效文字/气泡纹理，则严厉校验活跃行对齐误差，杜绝纯空白带误对齐
		if informativeTotal >= 8 {
			if activeRows < 2 {
				continue
			}
			activeMean := activeSum / float64(activeRows)
			if activeMean > 10.5 || allMean > 8.5 {
				continue
			}
			score = activeMean*0.75 + allMean*0.25
		} else if allMean > 6.5 {
			continue
		}

		if score < bestScore {
			bestScore = score
			bestDy = dy
			stickyTop = topProbe
			stickyBot = botProbe
		}
	}

	if bestDy <= 0 {
		return 0, 0, 0, false
	}
	return bestDy, stickyTop, stickyBot, true
}

func estimateStickyForShift(prev, curr *image.NRGBA, dy, w, stepX, knownTop, knownBot int, rowEnergies []float64) (top, bot int) {
	if knownTop > 0 || knownBot > 0 {
		return knownTop, knownBot
	}
	h := prev.Bounds().Dy()
	maxTop := h / 3
	maxBot := h / 3

	top = 0
	for y := 0; y < maxTop && y+dy < h; y++ {
		staticErr := rowTrimmedMeanAbsDiff(prev, y, curr, y, w, stepX)
		if rowEnergies[y] < 1.5 {
			if staticErr <= 1.5 {
				continue
			}
			break
		}
		shiftErr := rowTrimmedMeanAbsDiff(prev, y+dy, curr, y, w, stepX)
		if staticErr <= 2.5 && staticErr+3.0 < shiftErr {
			top = y + 1
		} else {
			break
		}
	}

	bot = 0
	for y := h - 1; y >= h-maxBot && y-dy >= 0; y-- {
		staticErr := rowTrimmedMeanAbsDiff(prev, y, curr, y, w, stepX)
		if rowEnergies[y] < 1.5 {
			if staticErr <= 1.5 {
				continue
			}
			break
		}
		shiftErr := rowTrimmedMeanAbsDiff(prev, y, curr, y-dy, w, stepX)
		if staticErr <= 2.5 && staticErr+3.0 < shiftErr {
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
