package screenshot

import (
	"errors"
	"image"
	"math"
	"math/bits"
)

const (
	defaultMaxScrollFrames = 400
	defaultMaxScrollHeight = 22000
	// 使用 16 等宽列分片（每片占 6.25% 宽度），以兼容暗色细边框 UI 与局部滚动侧栏/子容器匹配。
	matchChunks = 16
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

	// seenMovingMask 记录会话内曾经发生过滚动的列分片（16 位），防止后续帧误把已滚动面板中的空白块当静止区填充。
	seenMovingMask uint16
	prevFrame      *image.NRGBA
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

	matchRes := matchScrollShiftDetailed(s.prevFrame, norm, s.stickyTop, s.stickyBottom, s.seenMovingMask)
	if !matchRes.ok || matchRes.signedDy == 0 {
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
	s.seenMovingMask |= matchRes.movedMask

	if !s.stickyChecked {
		s.applyStickyBoundsFirstTime(matchRes.stickyTop, matchRes.stickyBot)
	}

	bodyLen := h - s.stickyTop - s.stickyBottom
	if bodyLen <= 8 {
		s.stickyTop = 0
		s.stickyBottom = 0
		s.prevBodyStartInDoc = 0
		bodyLen = h
	}

	if matchRes.signedDy > 0 {
		s.lastDirection = 1
		newBodyStart := s.prevBodyStartInDoc + matchRes.signedDy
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
		strip := makeStripCopy(norm, srcStartY, extra, w)
		// 若仅局部面板/子列在滚动而其余有内容列完全静止，使用洁净低能量背景/边框延展行填充静止列，
		// 避免在长图底部重复切片复制静止图表、横线或卡片底框。
		if matchRes.partialCols && len(matchRes.staticBand) > 0 {
			fillStaticColumnsInStrip(&strip, norm, matchRes.staticBand, s.stickyTop, s.stickyBottom, true)
		}
		s.tailStrips = append(s.tailStrips, strip)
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
	shift := -matchRes.signedDy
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

	strip := makeStripCopy(norm, s.stickyTop, extra, w)
	if matchRes.partialCols && len(matchRes.staticBand) > 0 {
		fillStaticColumnsInStrip(&strip, norm, matchRes.staticBand, s.stickyTop, s.stickyBottom, false)
	}
	s.headStrips = append(s.headStrips, strip)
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

const fillSliceWidth = 16

type scrollMatchResult struct {
	signedDy    int
	stickyTop   int
	stickyBot   int
	activeMask  uint16
	movedMask   uint16
	partialCols bool
	staticBand  []bool
	ok          bool
}

func sampleStepX(w int) int {
	// 提高横向采样密度（上限 5px 步长），确保暗色主题下 1-2px 细字体笔画与细边框不会被跳过。
	step := w / 240
	if step < 1 {
		return 1
	}
	if step > 5 {
		return 5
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

// rowColMaskMeanAbsDiff 计算指定 16 分片位掩码 colsMask 范围内的行均值绝对像素差。
// 当 trimWorst 为 true 且参与分片数 >= 4 时剔除 1 个最大离群分片，以容忍动态贴纸或局部悬停闪烁。
func rowColMaskMeanAbsDiff(a *image.NRGBA, rowA int, b *image.NRGBA, rowB int, w, stepX int, colsMask uint16, trimWorst bool) float64 {
	pixA := a.Pix[rowA*a.Stride:]
	pixB := b.Pix[rowB*b.Stride:]

	if colsMask == 0 {
		colsMask = 0xFFFF
	}
	chunkCount := bits.OnesCount16(colsMask)
	if w < 160 || chunkCount < 4 || !trimWorst {
		var sum, count int
		for x := 0; x < w; x += stepX {
			ci := (x * matchChunks) / w
			if ci >= matchChunks {
				ci = matchChunks - 1
			}
			if colsMask&(1<<ci) == 0 {
				continue
			}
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
		if colsMask&(1<<ci) == 0 {
			continue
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

	// 当可用分片数 >= 6 时可安全裁剪最差两片（约 12.5% 宽度，与原 8 分片去 1 相当），4-5 片裁剪 1 片。
	if maxChunkIdx >= 0 && totalCnt > chunkCnt[maxChunkIdx] {
		totalSum -= chunkSum[maxChunkIdx]
		totalCnt -= chunkCnt[maxChunkIdx]
	}
	if totalCnt == 0 {
		return 0
	}
	return float64(totalSum) / float64(totalCnt)
}

func rowTrimmedMeanAbsDiff(a *image.NRGBA, rowA int, b *image.NRGBA, rowB int, w, stepX int) float64 {
	return rowColMaskMeanAbsDiff(a, rowA, b, rowB, w, stepX, 0xFFFF, true)
}

// fillStaticColumnsInStrip 当仅局部列容器在滚动时，对新增条带中静止的列片采用低梯度纯净行或外边距纯色填充，
// 防止静止图表/卡片底框被多次切条重复出现在长图尾部。
func fillStaticColumnsInStrip(strip *stitchStrip, curr *image.NRGBA, staticBand []bool, stickyTop, stickyBot int, downward bool) {
	if strip == nil || curr == nil || strip.rows <= 0 || len(staticBand) == 0 {
		return
	}
	w, h := curr.Bounds().Dx(), curr.Bounds().Dy()
	rowBytes := w * 4
	stepX := maxInt(1, sampleStepX(w))

	// 搜索候选背景行的安全纵坐标窗口：尽量贴近拼接边界但避开横边框与文字行
	var yMin, yMax int
	if downward {
		yMax = h - stickyBot
		if yMax > h {
			yMax = h
		}
		winH := 40
		if stickyBot == 0 {
			winH = 24
		}
		yMin = maxInt(stickyTop, yMax-winH)
	} else {
		yMin = stickyTop
		yMax = minInt(h-stickyBot, yMin+40)
	}
	if yMax <= yMin {
		return
	}

	sliceCount := len(staticBand)
	for si := 0; si < sliceCount; {
		if !staticBand[si] {
			si++
			continue
		}
		endSi := si + 1
		for endSi < sliceCount && staticBand[endSi] {
			endSi++
		}
		xStart := si * fillSliceWidth
		xEnd := endSi * fillSliceWidth
		if xEnd > w {
			xEnd = w
		}
		if xStart >= xEnd {
			si = endSi
			continue
		}

		// 在 [yMin, yMax) 中寻找水平梯度与垂直梯度均最低的一行，确保既无横边框也无文字曲线。
		bestY := yMin
		bestScore := math.MaxFloat64
		for y := yMin; y < yMax; y++ {
			pix := curr.Pix[y*curr.Stride:]
			var prevRow []byte
			if y > 0 {
				prevRow = curr.Pix[(y-1)*curr.Stride:]
			}
			var nextRow []byte
			if y+1 < h {
				nextRow = curr.Pix[(y+1)*curr.Stride:]
			}

			var gradSum, cnt int
			prevX := xStart
			for x := xStart + stepX; x < xEnd; x += stepX {
				off := x * 4
				poff := prevX * 4
				gradSum += absInt(int(pix[off]) - int(pix[poff]))
				gradSum += absInt(int(pix[off+1]) - int(pix[poff+1]))
				gradSum += absInt(int(pix[off+2]) - int(pix[poff+2]))
				if prevRow != nil {
					gradSum += absInt(int(pix[off]) - int(prevRow[off]))
					gradSum += absInt(int(pix[off+1]) - int(prevRow[off+1]))
					gradSum += absInt(int(pix[off+2]) - int(prevRow[off+2]))
				}
				if nextRow != nil {
					gradSum += absInt(int(pix[off]) - int(nextRow[off]))
					gradSum += absInt(int(pix[off+1]) - int(nextRow[off+1]))
					gradSum += absInt(int(pix[off+2]) - int(nextRow[off+2]))
				}
				cnt += 3
				if prevRow != nil {
					cnt += 3
				}
				if nextRow != nil {
					cnt += 3
				}
				prevX = x
			}
			score := 0.0
			if cnt > 0 {
				score = float64(gradSum) / float64(cnt)
			}
			if score < bestScore {
				bestScore = score
				bestY = y
			}
		}

		offStart := xStart * 4
		offEnd := xEnd * 4
		if bestScore <= 1.8 {
			srcSeg := curr.Pix[bestY*curr.Stride+offStart : bestY*curr.Stride+offEnd]
			for r := 0; r < strip.rows; r++ {
				dstSeg := strip.pix[r*rowBytes+offStart : r*rowBytes+offEnd]
				copy(dstSeg, srcSeg)
			}
		} else {
			// 若靠近切割边全是密集图表或文字（无洁净空行），回退使用最外缘纯背景色填充，避免纵向拉丝条纹。
			edgeY := clampInt(h-2, 0, h-1)
			if !downward {
				edgeY = clampInt(1, 0, h-1)
			}
			edgeX := xStart
			if edgeX >= w {
				edgeX = 0
			}
			bgOff := edgeY*curr.Stride + edgeX*4
			r0, g0, b0 := curr.Pix[bgOff], curr.Pix[bgOff+1], curr.Pix[bgOff+2]
			for r := 0; r < strip.rows; r++ {
				rowPix := strip.pix[r*rowBytes:]
				for x := offStart; x < offEnd; x += 4 {
					rowPix[x] = r0
					rowPix[x+1] = g0
					rowPix[x+2] = b0
					rowPix[x+3] = 255
				}
			}
		}

		si = endSi
	}
}

type regionDetectResult struct {
	activeMask  uint16
	movedMask   uint16
	partialCols bool
	staticBand  []bool
	evalLo      int
	evalHi      int
}

// detectMovingRegion 分析 prev 与 curr 在各列及纵坐标范围上的真实变化分布：
// - 在正常整页/聊天滚屏时返回全宽掩码 activeMask=0xFFFF；
// - 当仅局部栏位（如右侧报警列表、主体内容栏）滚动而另一侧有内容图表/侧栏静止时，隔离活跃滚动列与纵向视口区间。
func detectMovingRegion(prev, curr *image.NRGBA, knownTop, knownBot, stepX int, priorMovingMask uint16) regionDetectResult {
	w, h := prev.Bounds().Dx(), prev.Bounds().Dy()
	yLo := clampInt(knownTop, 0, h-1)
	yHi := clampInt(h-knownBot, yLo+1, h)
	res := regionDetectResult{
		activeMask: 0xFFFF,
		evalLo:     yLo,
		evalHi:     yHi,
	}

	var diffSum [matchChunks]int
	var diffCnt [matchChunks]int
	var changedRows [matchChunks]int
	var contentRows [matchChunks]int
	sampledRows := 0

	for y := yLo; y < yHi; y += 2 {
		sampledRows++
		pixA := prev.Pix[y*prev.Stride:]
		pixB := curr.Pix[y*curr.Stride:]
		var prevRowA []byte
		if y >= 2 {
			prevRowA = prev.Pix[(y-2)*prev.Stride:]
		}

		var rDiff [matchChunks]int
		var rMaxDiff [matchChunks]int
		var rCnt [matchChunks]int
		var rHGrad [matchChunks]int
		var rVGrad [matchChunks]int
		prevOff := 0
		for x := 0; x < w; x += stepX {
			ci := (x * matchChunks) / w
			if ci >= matchChunks {
				ci = matchChunks - 1
			}
			off := x * 4
			d := absInt(int(pixA[off])-int(pixB[off])) +
				absInt(int(pixA[off+1])-int(pixB[off+1])) +
				absInt(int(pixA[off+2])-int(pixB[off+2]))
			rDiff[ci] += d
			if d > rMaxDiff[ci] {
				rMaxDiff[ci] = d
			}
			diffSum[ci] += d
			diffCnt[ci] += 3
			rCnt[ci]++

			if x > 0 {
				hg := absInt(int(pixA[off])-int(pixA[prevOff])) +
					absInt(int(pixA[off+1])-int(pixA[prevOff+1])) +
					absInt(int(pixA[off+2])-int(pixA[prevOff+2]))
				rHGrad[ci] += hg
			}
			if prevRowA != nil {
				vg := absInt(int(pixA[off])-int(prevRowA[off])) +
					absInt(int(pixA[off+1])-int(prevRowA[off+1])) +
					absInt(int(pixA[off+2])-int(prevRowA[off+2]))
				rVGrad[ci] += vg
			}
			prevOff = off
		}

		for ci := 0; ci < matchChunks; ci++ {
			cnt := rCnt[ci]
			if cnt == 0 {
				continue
			}
			meanRowD := float64(rDiff[ci]) / float64(cnt*3)
			if meanRowD >= 2.2 || rMaxDiff[ci] >= 24 {
				changedRows[ci]++
			}
			hE := float64(rHGrad[ci]) / float64(cnt*3)
			vE := float64(rVGrad[ci]) / float64(cnt*3)
			if hE >= 1.6 || vE >= 1.8 {
				contentRows[ci]++
			}
		}
	}

	if sampledRows == 0 {
		return res
	}

	var movedMask, staticContentMask uint16
	for ci := 0; ci < matchChunks; ci++ {
		if diffCnt[ci] == 0 {
			continue
		}
		staticMean := float64(diffSum[ci]) / float64(diffCnt[ci])
		changedRatio := float64(changedRows[ci]) / float64(sampledRows)
		if changedRows[ci] >= 5 && (changedRatio >= 0.06 || staticMean >= 1.2) {
			movedMask |= 1 << ci
		} else if (priorMovingMask&(1<<ci)) == 0 && changedRatio <= 0.04 && staticMean <= 1.2 && contentRows[ci] >= 5 {
			// 仅将有真实静止图形/边框/文字且完全未动的列标记为静态列；纯空白背景通道（如聊天中间留白）保持自由。
			staticContentMask |= 1 << ci
		}
	}
	res.movedMask = movedMask

	movedCnt := bits.OnesCount16(movedMask)
	staticCnt := bits.OnesCount16(staticContentMask)
	if movedCnt >= 2 && staticCnt >= 3 && movedCnt <= 13 {
		// 存在显式静止有内容侧栏且仅局部列区滚动：构筑连续活跃列区（屏蔽静止有内容列，适当桥接 1 个空白分片）。
		act := movedMask | (priorMovingMask &^ staticContentMask)
		expanded := act
		for ci := 0; ci < matchChunks; ci++ {
			if act&(1<<ci) != 0 {
				if ci > 0 && staticContentMask&(1<<(ci-1)) == 0 {
					expanded |= 1 << (ci - 1)
				}
				if ci+1 < matchChunks && staticContentMask&(1<<(ci+1)) == 0 {
					expanded |= 1 << (ci + 1)
				}
			}
		}
		act = expanded &^ staticContentMask
		if act != 0 {
			res.activeMask = act
			res.partialCols = true
		}
	}

	// 计算 16px 细粒度静态列掩码用于拼接防重，紧邻活跃滚动像素保留 1 片（16px）安全护栏，防止切伤卡片边线。
	if res.partialCols && w >= fillSliceWidth*4 {
		nSlices := (w + fillSliceWidth - 1) / fillSliceWidth
		sliceChanged := make([]int, nSlices)
		for y := yLo; y < yHi; y += 3 {
			pixA := prev.Pix[y*prev.Stride:]
			pixB := curr.Pix[y*curr.Stride:]
			for si := 0; si < nSlices; si++ {
				x0 := si * fillSliceWidth
				x1 := minInt(w, x0+fillSliceWidth)
				var sDiff, sCnt, sMax int
				for x := x0; x < x1; x += stepX {
					off := x * 4
					d := absInt(int(pixA[off])-int(pixB[off])) +
						absInt(int(pixA[off+1])-int(pixB[off+1])) +
						absInt(int(pixA[off+2])-int(pixB[off+2]))
					sDiff += d
					if d > sMax {
						sMax = d
					}
					sCnt++
				}
				if sCnt > 0 && (float64(sDiff)/float64(sCnt*3) >= 2.0 || sMax >= 22) {
					sliceChanged[si]++
				}
			}
		}
		movedSlice := make([]bool, nSlices)
		for si := 0; si < nSlices; si++ {
			if sliceChanged[si] >= 4 {
				movedSlice[si] = true
			}
		}
		staticBand := make([]bool, nSlices)
		for si := 0; si < nSlices; si++ {
			xCenter := minInt(w-1, si*fillSliceWidth+fillSliceWidth/2)
			ci := (xCenter * matchChunks) / w
			if ci >= matchChunks {
				ci = matchChunks - 1
			}
			if staticContentMask&(1<<ci) == 0 {
				continue
			}
			if movedSlice[si] || (si > 0 && movedSlice[si-1]) || (si+1 < nSlices && movedSlice[si+1]) {
				continue
			}
			staticBand[si] = true
		}
		res.staticBand = staticBand
	}

	// 检查在 activeMask 列内纵向是否存在明显内嵌滚动窗口 [firstCluster .. lastCluster]
	// （例如固定上半屏 KPI + 下半屏独立滚动容器）。
	rowHasDiff := make([]bool, h)
	rowStaticErr := make([]float64, h)
	rowContentCnt := make([]int, h)
	for y := yLo; y < yHi; y++ {
		pixA := prev.Pix[y*prev.Stride:]
		pixB := curr.Pix[y*curr.Stride:]
		var prevRowA []byte
		if y >= 1 {
			prevRowA = prev.Pix[(y-1)*prev.Stride:]
		}
		var dSum, dMax, cnt, hgSum, vgSum int
		prevXOff := -1
		for x := 0; x < w; x += stepX {
			ci := (x * matchChunks) / w
			if ci >= matchChunks {
				ci = matchChunks - 1
			}
			if res.activeMask&(1<<ci) == 0 {
				continue
			}
			off := x * 4
			d := absInt(int(pixA[off])-int(pixB[off])) +
				absInt(int(pixA[off+1])-int(pixB[off+1])) +
				absInt(int(pixA[off+2])-int(pixB[off+2]))
			dSum += d
			if d > dMax {
				dMax = d
			}
			if prevXOff >= 0 {
				hgSum += absInt(int(pixA[off])-int(pixA[prevXOff])) +
					absInt(int(pixA[off+1])-int(pixA[prevXOff+1])) +
					absInt(int(pixA[off+2])-int(pixA[prevXOff+2]))
			}
			if prevRowA != nil {
				vgSum += absInt(int(pixA[off])-int(prevRowA[off])) +
					absInt(int(pixA[off+1])-int(prevRowA[off+1])) +
					absInt(int(pixA[off+2])-int(prevRowA[off+2]))
			}
			prevXOff = off
			cnt++
		}
		if cnt > 0 {
			meanD := float64(dSum) / float64(cnt*3)
			rowStaticErr[y] = meanD
			if meanD >= 1.8 || dMax >= 24 {
				rowHasDiff[y] = true
			}
			if float64(hgSum)/float64(cnt*3) >= 1.6 || float64(vgSum)/float64(cnt*3) >= 1.8 {
				rowContentCnt[y] = 1
			}
		}
	}

	firstCluster := -1
	for y := yLo; y <= yHi-10; y++ {
		hits := 0
		for r := 0; r < 10; r++ {
			if rowHasDiff[y+r] {
				hits++
			}
		}
		if hits >= 3 {
			firstCluster = y
			break
		}
	}
	lastCluster := -1
	for y := yHi - 1; y >= yLo+9; y-- {
		hits := 0
		for r := 0; r < 10; r++ {
			if rowHasDiff[y-r] {
				hits++
			}
		}
		if hits >= 3 {
			lastCluster = y
			break
		}
	}

	if firstCluster >= yLo && lastCluster > firstCluster {
		// 仅在局部列滚动模式或已知存在高位静止大块头区时收窄评估区间，避免影响全屏含顶部大片留白页。
		span := lastCluster - firstCluster + 1
		if (res.partialCols && span >= maxInt(56, h/8)) ||
			(!res.partialCols && knownTop == 0 && knownBot == 0 && firstCluster >= maxInt(124, h/5) && h-firstCluster >= maxInt(90, h/5) && span >= maxInt(72, h/6)) {
			var topSum float64
			var topCnt, topContent int
			for y := yLo; y < firstCluster; y++ {
				topSum += rowStaticErr[y]
				topCnt++
				topContent += rowContentCnt[y]
			}
			if topCnt == 0 || (topSum/float64(topCnt) <= 1.2 && (res.partialCols || topContent >= 8)) {
				res.evalLo = clampInt(firstCluster-2, yLo, yHi-1)
				res.evalHi = clampInt(lastCluster+3, res.evalLo+1, yHi)
			}
		}
	}

	return res
}

func matchScrollShift(prev, curr *image.NRGBA, knownTop, knownBot int) (bestSignedDy, stickyTop, stickyBot int, ok bool) {
	res := matchScrollShiftDetailed(prev, curr, knownTop, knownBot, 0)
	return res.signedDy, res.stickyTop, res.stickyBot, res.ok
}

func matchScrollShiftDetailed(prev, curr *image.NRGBA, knownTop, knownBot int, priorMovingMask uint16) scrollMatchResult {
	var zeroRes scrollMatchResult
	w, h := prev.Bounds().Dx(), prev.Bounds().Dy()
	stepX := sampleStepX(w)

	if h < 24 {
		return zeroRes
	}

	region := detectMovingRegion(prev, curr, knownTop, knownBot, stepX, priorMovingMask)
	evalLo, evalHi := region.evalLo, region.evalHi
	evalH := evalHi - evalLo
	if evalH < 24 {
		evalLo = knownTop
		evalHi = h - knownBot
		evalH = evalHi - evalLo
		if evalH < 24 {
			evalLo = 0
			evalHi = h
			evalH = h
		}
	}

	stripH := evalH / 6
	if stripH < 16 {
		stripH = 16
	}
	if stripH > 52 {
		stripH = 52
	}
	if stripH > evalH/2 {
		stripH = maxInt(8, evalH/3)
	}

	type rowInfo struct {
		energy  float64
		actMask uint16
		sig     [matchChunks * 3]uint8
	}
	rowsMeta := make([]rowInfo, h)
	rowEnergies := make([]float64, h)
	informativeTotal := 0
	// 使用 y-1 与 y-4 的纵向差分过滤连续竖向边框/滚动条轨迹，同时保留文字笔画、横分隔线与图标；
	// 当识别出局部滚动列区时，活跃能量优先聚焦真正变化过的列分片 movedMask。
	energyColMask := region.activeMask
	if region.partialCols && region.movedMask != 0 {
		energyColMask = region.movedMask
	}
	for y := 0; y < h; y++ {
		pix := prev.Pix[y*prev.Stride:]
		var prevRow1, prevRow4 []byte
		if y >= 1 {
			prevRow1 = prev.Pix[(y-1)*prev.Stride:]
		}
		if y >= 4 {
			prevRow4 = prev.Pix[(y-4)*prev.Stride:]
		}
		var cSum [matchChunks * 3]int
		var cCnt [matchChunks]int
		var hSum [matchChunks]int
		var vSum1 [matchChunks]int
		var vSum4 [matchChunks]int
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
				hSum[ci] += absInt(int(pix[off]) - int(pix[prevOff]))
				hSum[ci] += absInt(int(pix[off+1]) - int(pix[prevOff+1]))
				hSum[ci] += absInt(int(pix[off+2]) - int(pix[prevOff+2]))
			}
			if prevRow1 != nil {
				vSum1[ci] += absInt(int(pix[off]) - int(prevRow1[off]))
				vSum1[ci] += absInt(int(pix[off+1]) - int(prevRow1[off+1]))
				vSum1[ci] += absInt(int(pix[off+2]) - int(prevRow1[off+2]))
			}
			if prevRow4 != nil {
				vSum4[ci] += absInt(int(pix[off]) - int(prevRow4[off]))
				vSum4[ci] += absInt(int(pix[off+1]) - int(prevRow4[off+1]))
				vSum4[ci] += absInt(int(pix[off+2]) - int(prevRow4[off+2]))
			}
			cCnt[ci]++
			prevOff = off
		}
		var peakActive float64
		var mask uint16
		for ci := 0; ci < matchChunks; ci++ {
			cnt := cCnt[ci]
			if cnt == 0 {
				continue
			}
			rowsMeta[y].sig[ci*3+0] = uint8(cSum[ci*3+0] / cnt)
			rowsMeta[y].sig[ci*3+1] = uint8(cSum[ci*3+1] / cnt)
			rowsMeta[y].sig[ci*3+2] = uint8(cSum[ci*3+2] / cnt)
			he := float64(hSum[ci]) / float64(cnt*3)
			ve1 := float64(vSum1[ci]) / float64(cnt*3)
			ve4 := float64(vSum4[ci]) / float64(cnt*3)
			ve := ve1
			if ve4*0.85 > ve {
				ve = ve4 * 0.85
			}
			// 若该分片仅有恒定竖线特征而几乎无纵向变化（ve < 0.6），不计入有效信息行，防止空卡内竖边框伪装高信息行。
			e := ve
			if ve >= 0.6 && he > e {
				e = he
			} else if ve1*0.9 > e {
				e = ve1 * 0.9
			}
			if e >= 1.8 {
				mask |= 1 << ci
			}
			if energyColMask&(1<<ci) != 0 && e > peakActive {
				peakActive = e
			}
		}
		rowsMeta[y].energy = peakActive
		rowsMeta[y].actMask = mask
		rowEnergies[y] = peakActive
		if y >= evalLo && y < evalHi && peakActive >= 2.0 {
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
		// 仅比对当前允许的滚动列内具有实际文字/线框纹理的分片，彻底隔离静止侧栏或大面积同色底噪
		effMask := rowsMeta[py].actMask & region.activeMask
		if effMask != 0 && effMask != region.activeMask {
			var sum, cnt int
			for ci := 0; ci < matchChunks; ci++ {
				if effMask&(1<<ci) == 0 {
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
		var sum, cnt, max1, max2 int
		for ci := 0; ci < matchChunks; ci++ {
			if region.activeMask&(1<<ci) == 0 {
				continue
			}
			d := absInt(int(a[ci*3+0])-int(b[ci*3+0])) +
				absInt(int(a[ci*3+1])-int(b[ci*3+1])) +
				absInt(int(a[ci*3+2])-int(b[ci*3+2]))
			sum += d
			cnt++
			if d >= max1 {
				max2 = max1
				max1 = d
			} else if d > max2 {
				max2 = d
			}
		}
		if cnt == 0 {
			return 0
		}
		if cnt >= 6 {
			return (sum - max1 - max2) / ((cnt - 2) * 3)
		}
		if cnt >= 4 {
			return (sum - max1) / ((cnt - 1) * 3)
		}
		return sum / (cnt * 3)
	}

	searchLo := evalLo + 2
	searchHi := evalHi - stripH - 2
	if searchHi <= searchLo {
		searchLo = maxInt(2, evalLo)
		searchHi = maxInt(searchLo, evalHi-stripH-2)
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
			ay := clampInt(evalLo+int(float64(evalH)*frac)-stripH/2, maxInt(2, evalLo), maxInt(2, evalHi-stripH-2))
			anchors = append(anchors, anchor{y: ay, energy: 1})
		}
	}

	minOverlap := clampInt(evalH/8, 28, 64)
	if evalH < 160 {
		minOverlap = maxInt(16, evalH/4)
	}
	maxShift := evalH - minOverlap
	if maxShift < 4 {
		maxShift = evalH - 10
	}
	if maxShift < 2 {
		return zeroRes
	}

	type candScore struct {
		dy       int
		score    int
		hits     int
		localMin bool
	}
	posTotSum := make([]int, maxShift+1)
	posTotCnt := make([]int, maxShift+1)
	posHits := make([]int, maxShift+1)
	negTotSum := make([]int, maxShift+1)
	negTotCnt := make([]int, maxShift+1)
	negHits := make([]int, maxShift+1)

	// 1px 全精度块指纹粗筛：累计同一位移在所有有效锚点下的总平均误差
	for _, anc := range anchors {
		maxPosDy := minInt(maxShift, anc.y-evalLo)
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
				if sigSum/samples <= 26 {
					posHits[dy]++
				}
			}
		}

		maxNegShift := minInt(maxShift, evalHi-stripH-anc.y)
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
				if sigSum/samples <= 26 {
					negHits[shift]++
				}
			}
		}
	}

	// 非极大抑制 + 局部极小值优先选取候选位移：
	// 防止暗色空背景高原（如 dy=2..17 全部 low score）塞满 Top-K 挤掉真实的大幅位移谷底。
	pickTopK := func(sumArr, cntArr, hitsArr []int, sign, maxKeep int) []int {
		meanAt := make([]int, maxShift+1)
		valid := make([]bool, maxShift+1)
		for s := 2; s <= maxShift; s++ {
			if hitsArr[s] > 0 && cntArr[s] > 0 {
				m := sumArr[s] / cntArr[s]
				if m <= 28 {
					meanAt[s] = m
					valid[s] = true
				}
			}
		}
		var list []candScore
		for s := 2; s <= maxShift; s++ {
			if !valid[s] {
				continue
			}
			isMin := true
			if s > 2 && valid[s-1] && meanAt[s-1] < meanAt[s] {
				isMin = false
			}
			if s < maxShift && valid[s+1] && meanAt[s+1] < meanAt[s] {
				isMin = false
			}
			// 若相邻若干整数位移处于同误差平坦谷底（如周期性网格/斑马纹导致均值指纹打平），将谷底中心点排序提前，
			// 以便后续 +-4px 邻域细搜能稳定覆盖真实亚行位移而不卡在平台边缘。
			midBonus := 0
			if isMin {
				left := s
				for left > 2 && valid[left-1] && meanAt[left-1] == meanAt[s] {
					left--
				}
				right := s
				for right < maxShift && valid[right+1] && meanAt[right+1] == meanAt[s] {
					right++
				}
				center := (left + right) / 2
				midBonus = absInt(s - center)
			}
			list = append(list, candScore{
				dy:       s * sign,
				score:    meanAt[s]*100 + midBonus,
				hits:     hitsArr[s],
				localMin: isMin,
			})
		}
		if len(list) == 0 {
			return nil
		}
		for i := 0; i < len(list); i++ {
			bestIdx := i
			for j := i + 1; j < len(list); j++ {
				if list[j].localMin != list[bestIdx].localMin {
					if list[j].localMin {
						bestIdx = j
					}
					continue
				}
				if list[j].score < list[bestIdx].score ||
					(list[j].score == list[bestIdx].score && list[j].hits > list[bestIdx].hits) {
					bestIdx = j
				}
			}
			list[i], list[bestIdx] = list[bestIdx], list[i]
		}

		out := make([]int, 0, maxKeep)
		used := make(map[int]bool, maxKeep)
		// 先取彼此间隔 >= 6px 的独立谷底，确保覆盖所有大跨度可能位移
		var seeds []int
		for _, c := range list {
			if len(seeds) >= maxKeep/2 {
				break
			}
			tooClose := false
			for _, ex := range seeds {
				if absInt(c.dy-ex) < 6 {
					tooClose = true
					break
				}
			}
			if !tooClose {
				seeds = append(seeds, c.dy)
				out = append(out, c.dy)
				used[c.dy] = true
			}
		}
		// 对排名前 4 的独立谷底中心补齐 +-4px 细像素邻域，消除行平均指纹在重复纹理/暗色卡片内的偏移盲区。
		topSeedCount := minInt(4, len(seeds))
		for i := 0; i < topSeedCount && len(out) < maxKeep; i++ {
			base := seeds[i]
			for dist := 1; dist <= 4; dist++ {
				for _, delta := range []int{-dist, dist} {
					cand := base + delta
					if absInt(cand) >= 2 && absInt(cand) <= maxShift && !used[cand] && len(out) < maxKeep {
						out = append(out, cand)
						used[cand] = true
					}
				}
			}
		}
		for _, c := range list {
			if len(out) >= maxKeep {
				break
			}
			if !used[c.dy] {
				out = append(out, c.dy)
				used[c.dy] = true
			}
		}
		return out
	}

	topPos := pickTopK(posTotSum, posTotCnt, posHits, 1, 36)
	topNeg := pickTopK(negTotSum, negTotCnt, negHits, -1, 36)

	// 计算 dy=0 静止基准误差：防止帧间仅有微弱动画/时间跳字/局部抖动时误切出 2..15px 假薄条纹。
	evalStaticBaseline := func(ovStart, ovEnd int) (allRatio, allMean, actRatio, actMean float64, actRows int) {
		var allSum, actSum float64
		var allRows, inlierAll, inlierAct int
		stepY := 2
		if ovEnd-ovStart > 320 {
			stepY = 3
		}
		for py := ovStart; py < ovEnd; py += stepY {
			d := rowColMaskMeanAbsDiff(prev, py, curr, py, w, stepX, region.activeMask, !region.partialCols)
			allRows++
			if d <= 15.0 {
				allSum += d
				inlierAll++
			}
			if rowEnergies[py] >= 2.0 {
				effMask := region.activeMask
				if am := rowsMeta[py].actMask & region.activeMask; am != 0 {
					effMask = am
				}
				dAct := rowColMaskMeanAbsDiff(prev, py, curr, py, w, stepX, effMask, false)
				actRows++
				if dAct <= 18.0 {
					actSum += dAct
					inlierAct++
				}
			}
		}
		allRatio = float64(inlierAll) / float64(maxInt(1, allRows))
		if inlierAll > 0 {
			allMean = allSum / float64(inlierAll)
		} else {
			allMean = 255
		}
		actRatio = float64(inlierAct) / float64(maxInt(1, actRows))
		if inlierAct > 0 {
			actMean = actSum / float64(inlierAct)
		} else {
			actMean = 255
		}
		return
	}

	baseAllRatio, baseAllMean, baseActRatio, baseActMean, baseActRows := evalStaticBaseline(evalLo, evalHi)

	bestScore := math.MaxFloat64
	bestSignedDy := 0

	evalCandidate := func(signedDy int) {
		var ovStart, ovEnd int
		if signedDy > 0 {
			ovStart = evalLo + signedDy
			ovEnd = evalHi
		} else {
			shift := -signedDy
			ovStart = evalLo
			ovEnd = evalHi - shift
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
			d := rowColMaskMeanAbsDiff(prev, py, curr, cy, w, stepX, region.activeMask, !region.partialCols)
			allRows++
			if d <= 15.0 {
				inlierAllSum += d
				inlierAllRows++
			}
			if rowEnergies[py] >= 2.0 {
				effMask := region.activeMask
				if am := rowsMeta[py].actMask & region.activeMask; am != 0 {
					effMask = am
				}
				dAct := rowColMaskMeanAbsDiff(prev, py, curr, cy, w, stepX, effMask, false)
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

			// 若静止基准已能高比例精准对齐绝大多数有效行且候选位移并未显著超越它，拒绝静止微颤假匹配。
			if baseActRows >= minNeededActive && baseActRatio >= 0.85 && baseActMean <= 2.5 {
				if inlierActRatio <= baseActRatio+0.05 && inlierActMean >= baseActMean*0.75 {
					return
				}
			}
			// 极小位移（< 10px）在暗色大卡片内极易陷入假匹配，要求更严格的内点比例与相对静止基线的显著误差改善。
			if absInt(signedDy) < 10 {
				if inlierAllRatio < 0.62 || inlierAllMean > 7.5 || inlierActRatio < 0.68 || inlierActMean > 8.5 {
					return
				}
				if baseActRows >= minNeededActive && baseActMean <= inlierActMean+3.5 {
					return
				}
			}

			coverageBonus := float64(minInt(inlierActRows, 100)) * 0.005
			score = inlierActMean*0.75 + inlierAllMean*0.25 + (1.0-inlierActRatio)*12.0 + (1.0-inlierAllRatio)*6.0 - coverageBonus
		} else {
			if inlierAllMean > 7.5 {
				return
			}
			if baseAllRatio >= 0.92 && baseAllMean <= 1.2 {
				return
			}
			if absInt(signedDy) < 8 && baseAllMean <= inlierAllMean+3.0 {
				return
			}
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
		return zeroRes
	}

	stickyTop, stickyBot := estimateStickyForRegion(prev, curr, bestSignedDy, w, stepX, knownTop, knownBot, rowEnergies, region)
	return scrollMatchResult{
		signedDy:    bestSignedDy,
		stickyTop:   stickyTop,
		stickyBot:   stickyBot,
		activeMask:  region.activeMask,
		movedMask:   region.movedMask,
		partialCols: region.partialCols,
		staticBand:  region.staticBand,
		ok:          true,
	}
}

func estimateStickyForRegion(prev, curr *image.NRGBA, signedDy, w, stepX, knownTop, knownBot int, rowEnergies []float64, region regionDetectResult) (top, bot int) {
	if knownTop > 0 || knownBot > 0 {
		return knownTop, knownBot
	}
	h := prev.Bounds().Dy()
	shift := absInt(signedDy)

	minBody := maxInt(64, h/6)
	maxTop := minInt(160, h/4)
	maxBot := minInt(140, h/5)
	maxBlankRun := 24
	if region.partialCols || region.evalLo >= maxInt(124, h/5) {
		maxTop = minInt(h-minBody, maxInt(160, region.evalLo+32))
		maxBot = minInt(h-minBody, maxInt(120, h-region.evalHi+32))
		maxBlankRun = 48
	}

	top = 0
	blankRun := 0
	for y := 0; y < maxTop && y+shift < h; y++ {
		staticErr := rowColMaskMeanAbsDiff(prev, y, curr, y, w, stepX, region.activeMask, !region.partialCols)
		if rowEnergies[y] < 3.0 {
			blankRun++
			if staticErr <= 1.5 && blankRun <= maxBlankRun {
				continue
			}
			break
		}
		blankRun = 0
		var shiftErr float64
		if signedDy > 0 {
			shiftErr = rowColMaskMeanAbsDiff(prev, y+shift, curr, y, w, stepX, region.activeMask, !region.partialCols)
		} else {
			shiftErr = rowColMaskMeanAbsDiff(prev, y, curr, y+shift, w, stepX, region.activeMask, !region.partialCols)
		}
		if staticErr <= 1.8 && staticErr+10.0 < shiftErr {
			top = y + 1
		} else {
			break
		}
	}

	bot = 0
	blankRun = 0
	for y := h - 1; y >= h-maxBot && y-shift >= 0; y-- {
		staticErr := rowColMaskMeanAbsDiff(prev, y, curr, y, w, stepX, region.activeMask, !region.partialCols)
		if rowEnergies[y] < 3.0 {
			blankRun++
			if staticErr <= 1.5 && blankRun <= maxBlankRun {
				continue
			}
			break
		}
		blankRun = 0
		var shiftErr float64
		if signedDy > 0 {
			shiftErr = rowColMaskMeanAbsDiff(prev, y, curr, y-shift, w, stepX, region.activeMask, !region.partialCols)
		} else {
			shiftErr = rowColMaskMeanAbsDiff(prev, y-shift, curr, y, w, stepX, region.activeMask, !region.partialCols)
		}
		if staticErr <= 1.8 && staticErr+10.0 < shiftErr {
			bot = h - y
		} else {
			break
		}
	}

	if top+bot >= h-minBody {
		// 若仅部分列滚动且识别到明确的嵌套容器起点/终点，优先保留合理的纵向边界；否则安全归零。
		if region.partialCols && region.evalHi-region.evalLo >= minBody {
			return region.evalLo, h - region.evalHi
		}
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
