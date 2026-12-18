package screenshot

import (
	"errors"
	"image"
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
