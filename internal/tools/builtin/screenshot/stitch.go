package screenshot

import (
	"errors"
	"image"
	"math"
)

const (
	defaultMaxScrollFrames = 60
	defaultMaxScrollHeight = 18000
	scrollbarTrimRightPx   = 18
)

// scrollStitcher 负责将连续滚动捕获的同宽桌面帧去重拼接为无缝长图。
// 内部自动处理浏览器/IM 常见吸顶导航栏与吸底悬浮栏，避免固定区域在长图中重复出现。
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

	// 规范化为 (0,0)-(w,h) 紧密视图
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
		// 未找到可靠向上位移（可能反向滚动、大幅跳跃或整屏纯动态干扰）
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

	// 新内容位于当前帧的 [bodyBottomInFrame - dy .. bodyBottomInFrame)，以及需要保留在最底端的吸底栏 [bodyBottomInFrame .. h)
	newBodyStart := bodyBottomInFrame - dy
	if newBodyStart < s.stickyTop {
		// 滚动步长超过可滚动视口高度时的保守回退
		newBodyStart = s.stickyTop
		dy = bodyBottomInFrame - newBodyStart
	}
	if dy <= 0 {
		return 0, true, false, nil
	}

	// 允许上限截断
	if s.totalHeight+dy > s.maxHeight {
		dy = s.maxHeight - s.totalHeight
		if dy <= 0 {
			return 0, false, true, nil
		}
		limitReached = true
	}

	// 从已拼接图底部回退 stickyBottom 行（覆盖上一帧遗留的悬浮底栏），追加当前帧 [bodyBottomInFrame-dy .. h)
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

func effectiveMatchWidth(w int) int {
	if w > 120 {
		return w - scrollbarTrimRightPx
	}
	return w
}

func sampleStepX(effW int) int {
	step := effW / 96
	if step < 1 {
		return 1
	}
	return step
}

func framesNearlyEqual(a, b *image.NRGBA) bool {
	w, h := a.Bounds().Dx(), a.Bounds().Dy()
	effW := effectiveMatchWidth(w)
	stepX := sampleStepX(effW)
	stepY := 2
	if h > 600 {
		stepY = 3
	}
	var totalSamples, diffSamples int
	for y := 0; y < h; y += stepY {
		rowA := a.Pix[y*a.Stride:]
		rowB := b.Pix[y*b.Stride:]
		for x := 0; x < effW; x += stepX {
			off := x * 4
			dr := absInt(int(rowA[off]) - int(rowB[off]))
			dg := absInt(int(rowA[off+1]) - int(rowB[off+1]))
			db := absInt(int(rowA[off+2]) - int(rowB[off+2]))
			totalSamples++
			if dr+dg+db > 18 {
				diffSamples++
			}
		}
	}
	if totalSamples == 0 {
		return true
	}
	return float64(diffSamples)/float64(totalSamples) <= 0.006
}

// rowMeanAbsDiff 计算两帧指定行（忽略最右侧滚动条区）平均单通道像素误差 (0~255)
func rowMeanAbsDiff(a *image.NRGBA, rowA int, b *image.NRGBA, rowB int, effW, stepX int) float64 {
	pixA := a.Pix[rowA*a.Stride:]
	pixB := b.Pix[rowB*b.Stride:]
	var sum, count int
	for x := 0; x < effW; x += stepX {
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

// rowHorizontalEnergy 计算一行的水平渐变能量，用于避开纯白/纯色空白条带作为锚点
func rowHorizontalEnergy(img *image.NRGBA, row, effW, stepX int) float64 {
	pix := img.Pix[row*img.Stride:]
	var sum, count int
	prevOff := 0
	for x := stepX; x < effW; x += stepX {
		off := x * 4
		sum += absInt(int(pix[off]) - int(pix[prevOff]))
		sum += absInt(int(pix[off+1]) - int(pix[prevOff+1]))
		sum += absInt(int(pix[off+2]) - int(pix[prevOff+2]))
		prevOff = off
		count += 3
	}
	if count == 0 {
		return 0
	}
	return float64(sum) / float64(count)
}

// matchScrollShift 搜索 prev 下移（内容上移）dy 像素后与 curr 对齐的最佳偏移量。
// 同时自动探测吸顶/吸底固定边栏像素高度 stickyTop / stickyBottom。
func matchScrollShift(prev, curr *image.NRGBA, knownTop, knownBot int) (bestDy, stickyTop, stickyBot int, ok bool) {
	w, h := prev.Bounds().Dx(), prev.Bounds().Dy()
	effW := effectiveMatchWidth(w)
	stepX := sampleStepX(effW)

	if h < 24 {
		return 0, 0, 0, false
	}

	minSafeTop := knownTop
	minSafeBot := knownBot
	if minSafeTop == 0 && minSafeBot == 0 {
		// 允许首次搜索从中间安全区挑选高信息量锚点带
		minSafeTop = 0
		minSafeBot = 0
	}

	stripH := h / 7
	if stripH < 20 {
		stripH = 20
	}
	if stripH > 64 {
		stripH = 64
	}
	if stripH > h/2 {
		stripH = h / 3
	}

	// 在中下部优先选取有视觉纹理的特征条作为锚点（避开吸底栏与纯白空白区）
	searchLo := h/4
	searchHi := h - minSafeBot - stripH - 4
	if searchHi <= searchLo {
		searchLo = 8
		searchHi = h - stripH - 4
	}

	type anchor struct {
		y      int
		energy float64
	}
	var anchors []anchor
	for y := searchHi; y >= searchLo; y -= maxInt(6, stripH/3) {
		var eSum float64
		var cnt int
		for r := 0; r < stripH; r += 3 {
			eSum += rowHorizontalEnergy(prev, y+r, effW, stepX)
			cnt++
		}
		avgE := eSum / float64(maxInt(1, cnt))
		if avgE > 1.2 {
			anchors = append(anchors, anchor{y: y, energy: avgE})
		}
		if len(anchors) >= 5 {
			break
		}
	}
	if len(anchors) == 0 {
		// 退化兜底：若页面极度稀疏，取中部 3 条等距锚点
		for _, frac := range []float64{0.68, 0.52, 0.36} {
			ay := clampInt(int(float64(h)*frac)-stripH/2, 4, maxInt(4, h-stripH-4))
			anchors = append(anchors, anchor{y: ay, energy: 1})
		}
	}

	bestScore := math.MaxFloat64
	bestDy = 0

	minOverlap := minInt(32, maxInt(12, h/5))
	maxDy := h - minOverlap - minSafeTop - minSafeBot
	if maxDy < 6 {
		maxDy = h - 12
	}

	// 收集候选 dy（先按每个锚点搜索局部最优 dy）
	candidateDys := make(map[int]struct{})
	for _, anc := range anchors {
		maxAncDy := minInt(maxDy, anc.y-4)
		for dy := 4; dy <= maxAncDy; dy++ {
			currY := anc.y - dy
			var stripDiff float64
			var samples int
			for r := 0; r < stripH; r += 3 {
				stripDiff += rowMeanAbsDiff(prev, anc.y+r, curr, currY+r, effW, stepX)
				samples++
			}
			avg := stripDiff / float64(maxInt(1, samples))
			if avg < 7.5 {
				candidateDys[dy] = struct{}{}
			}
		}
	}

	// 对候选 dy 进行跨完整重叠带的精验证
	for dy := range candidateDys {
		topProbe, botProbe := estimateStickyForShift(prev, curr, dy, effW, stepX, knownTop, knownBot)
		ovStart := topProbe + dy
		ovEnd := h - botProbe
		if ovEnd-ovStart < minOverlap {
			continue
		}
		var sumDiff float64
		var rows int
		stepY := 2
		if ovEnd-ovStart > 280 {
			stepY = 3
		}
		for py := ovStart; py < ovEnd; py += stepY {
			sumDiff += rowMeanAbsDiff(prev, py, curr, py-dy, effW, stepX)
			rows++
		}
		if rows == 0 {
			continue
		}
		meanErr := sumDiff / float64(rows)
		// 对极大重叠与过小偏移略微平衡（避免 4px 伪高频周期重复匹配）
		if meanErr < bestScore && meanErr <= 7.0 {
			bestScore = meanErr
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

func estimateStickyForShift(prev, curr *image.NRGBA, dy, effW, stepX, knownTop, knownBot int) (top, bot int) {
	if knownTop > 0 || knownBot > 0 {
		return knownTop, knownBot
	}
	h := prev.Bounds().Dy()
	maxTop := h / 3
	maxBot := h / 3

	// 从顶部向下扫描：固定栏特点是原位差异极小（<=2.5）且明显小于按 dy 位移后的差异
	top = 0
	for y := 0; y < maxTop && y+dy < h; y++ {
		staticErr := rowMeanAbsDiff(prev, y, curr, y, effW, stepX)
		energy := rowHorizontalEnergy(prev, y, effW, stepX)
		if energy < 0.8 {
			// 纯色间隔带，若处于已确认的固定顶部紧邻范围内则暂且计入，避免截断固定栏边框
			if staticErr <= 1.5 {
				continue
			}
			break
		}
		shiftErr := rowMeanAbsDiff(prev, y+dy, curr, y, effW, stepX)
		if staticErr <= 2.5 && staticErr+3.0 < shiftErr {
			top = y + 1
		} else {
			break
		}
	}

	// 从底部向上扫描：固定底栏原位差异极小且明显小于位移匹配差异
	bot = 0
	for y := h - 1; y >= h-maxBot && y-dy >= 0; y-- {
		staticErr := rowMeanAbsDiff(prev, y, curr, y, effW, stepX)
		energy := rowHorizontalEnergy(prev, y, effW, stepX)
		if energy < 0.8 {
			if staticErr <= 1.5 {
				continue
			}
			break
		}
		shiftErr := rowMeanAbsDiff(prev, y, curr, y-dy, effW, stepX)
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
