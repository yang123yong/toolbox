package screenshot

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"sort"
	"strings"
	"time"
	"unicode"
)

// OCRResult 描述离线文字识别的返回结果。
type OCRResult struct {
	Text       string   `json:"text"`
	Lines      []string `json:"lines"`
	Engine     string   `json:"engine"`
	DurationMs int64    `json:"durationMs"`
}

// ocrTextLine 记录单条识别文本行及其外接矩形坐标，用于表格/多栏截屏按行归并排序。
type ocrTextLine struct {
	text   string
	x      float32
	y      float32
	width  float32
	height float32
}

const (
	// ocrMaxScaledSide 预处理放大后最长边上限：兼顾小字清晰度与 OCR 耗时/内存。
	ocrMaxScaledSide = 4800
	// ocrTileMaxSide 单个分块送入 OCR 引擎的最长边，避免超长截图超过引擎上限或精度骤降。
	ocrTileMaxSide = 3000
	// ocrTileOverlap 相邻分块重叠像素（缩放后坐标），配合去重避免截断文字行。
	ocrTileOverlap = 48
	// ocrPadding 图像四周白色留白，防止贴边文字被文字行检测器截断。
	ocrPadding = 16

	// ocrInvertLumThreshold 平均亮度低于该值视为暗色主题截图并自动反色。
	ocrInvertLumThreshold = 110

	ocrInvertAuto = 0
	ocrInvertOff  = 1
	ocrInvertOn   = 2
)

// ocrIconPrefixRunes 常被 OCR 误认为行首字符的图标残影（图标 + 空格 + 正文时剔除）。
const ocrIconPrefixRunes = "0Oo囗口冚艹A"

// ocrNoiseOnlyRunes 只可能是图标/偏旁残影的字符集合，用于丢弃整行纯噪声。
const ocrNoiseOnlyRunes = "囗冚艹丿丶丨亠冫讠宀忄扌氵灬纟阝卩厶廴辶艸冂匚匸凵勹夂夊〇○●◎◇◆□■△▲※"

// RecognizeImageOCR 对前端传入的截图 DataURL 执行离线文字识别（Windows 原生 WinRT OCR）。
// 识别前会自动进行暗色反色、ClearType 去边灰度化、低对比度拉伸与双三次自适应放大，
// 超长截图会自动分块识别；最后按纵坐标对齐合并同一水平行上的多列表格单元并清理图标残影。
func RecognizeImageOCR(dataURL string) (*OCRResult, error) {
	started := time.Now()
	img, err := decodeImageFromDataURL(dataURL)
	if err != nil {
		return nil, err
	}

	rawLines, engineName, err := recognizeImageOCR(img)
	if err != nil {
		return nil, err
	}

	mergedLines := mergeAndCleanOCRLines(rawLines)
	return &OCRResult{
		Text:       strings.Join(mergedLines, "\n"),
		Lines:      mergedLines,
		Engine:     engineName,
		DurationMs: time.Since(started).Milliseconds(),
	}, nil
}

func decodeImageFromDataURL(dataURL string) (image.Image, error) {
	trimmed := strings.TrimSpace(dataURL)
	if trimmed == "" {
		return nil, errors.New("截图图像数据不能为空")
	}
	rawB64 := trimmed
	if idx := strings.Index(trimmed, ","); idx >= 0 && strings.HasPrefix(trimmed, "data:") {
		rawB64 = trimmed[idx+1:]
	}
	rawBytes, err := base64.StdEncoding.DecodeString(rawB64)
	if err != nil {
		return nil, fmt.Errorf("解析截图 Base64 数据失败: %w", err)
	}
	img, _, err := image.Decode(bytes.NewReader(rawBytes))
	if err != nil {
		return nil, fmt.Errorf("解码截图图像失败: %w", err)
	}
	return img, nil
}

// recognizeImageOCR 执行识别，并在首轮未识别到文字时自动尝试相反极性（处理深浅混杂或亮度接近阈值的情况）。
func recognizeImageOCR(src image.Image) ([]ocrTextLine, string, error) {
	rawLines, engine, inverted, err := recognizeImageTiled(src, ocrInvertAuto)
	if err != nil {
		return nil, "", err
	}
	if countOCRTextLines(rawLines) > 0 {
		return rawLines, engine, nil
	}

	altMode := ocrInvertOn
	if inverted {
		altMode = ocrInvertOff
	}
	altLines, altEngine, _, altErr := recognizeImageTiled(src, altMode)
	if altErr == nil && countOCRTextLines(altLines) > 0 {
		return altLines, altEngine, nil
	}
	return rawLines, engine, nil
}

func countOCRTextLines(lines []ocrTextLine) int {
	n := 0
	for _, item := range lines {
		if strings.TrimSpace(item.text) != "" {
			n++
		}
	}
	return n
}

// recognizeImageTiled 先归一化整张截图，再按需纵向分块（带重叠）逐块识别并还原全局坐标。
func recognizeImageTiled(src image.Image, invertMode int) ([]ocrTextLine, string, bool, error) {
	norm, inverted := normalizeOCRSource(src, invertMode)
	if norm == nil {
		return nil, "", false, errors.New("OCR 输入图像不能为空")
	}
	w, h := norm.Bounds().Dx(), norm.Bounds().Dy()
	if w <= 0 || h <= 0 {
		return nil, "", inverted, errors.New("OCR 输入图像尺寸无效")
	}

	scale := chooseOCRScale(w)
	tileSrcH := int(math.Floor(float64(ocrTileMaxSide) / scale))
	if tileSrcH < 200 {
		tileSrcH = 200
	}
	overlapSrc := int(math.Ceil(float64(ocrTileOverlap) / scale))
	if overlapSrc*2 >= tileSrcH {
		overlapSrc = tileSrcH / 4
	}

	// 常规截图（含 1080P 全屏与 2K/4K）单块识别
	if h <= tileSrcH {
		tile := prepareOCRTile(norm, 0, h, scale)
		lines, engine, err := recognizeNativeOCR(tile)
		return lines, engine, inverted, err
	}

	// 滚动长截图纵向分块识别，按重叠区域合并并去重
	var all []ocrTextLine
	engine := ""
	for start := 0; start < h; {
		end := start + tileSrcH
		if end >= h {
			end = h
		} else {
			end = chooseOCRTileCutRow(norm, start, end)
		}
		tile := prepareOCRTile(norm, start, end, scale)
		lines, eng, err := recognizeNativeOCR(tile)
		if err != nil {
			return nil, "", inverted, err
		}
		if engine == "" {
			engine = eng
		}
		yOffset := float32(start) * float32(scale)
		for i := range lines {
			lines[i].y += yOffset
		}
		all = append(all, lines...)
		if end >= h {
			break
		}
		next := end - overlapSrc
		if next <= start {
			next = end
		}
		start = next
	}
	return all, engine, inverted, nil
}

// chooseOCRScale 按截图宽度选择放大倍率：
// 宽 <=2400 用 2x、<=3200 用 1.5x，其余 1x；使 12-13px UI 小字放大到约 24-26px
// 的最佳识别字高（实测 3x 反而因插值模糊导致小字准确率下降），同时限制最长边不超过 4800px。
func chooseOCRScale(width int) float64 {
	if width <= 0 {
		return 1
	}
	scale := 1.0
	switch {
	case width <= 2400:
		scale = 2
	case width <= 3200:
		scale = 1.5
	}
	if float64(width)*scale > ocrMaxScaledSide {
		scale = float64(ocrMaxScaledSide) / float64(width)
	}
	if scale < 1 {
		scale = 1
	}
	return scale
}

// normalizeOCRSource 将源图转为纯亮度灰度图并做暗色反色、低对比度拉伸。
// invertMode 为 ocrInvertAuto 时按平均亮度自动判断，返回实际是否反色。
func normalizeOCRSource(src image.Image, invertMode int) (*image.NRGBA, bool) {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil, false
	}

	nrgba := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(nrgba, nrgba.Bounds(), src, b.Min, draw.Src)

	// 采样估算平均亮度，判断是否为暗色模式截图
	var lumSum int64
	var lumCnt int64
	stepX := maxInt(1, w/64)
	stepY := maxInt(1, h/64)
	for y := 0; y < h; y += stepY {
		row := nrgba.Pix[y*nrgba.Stride:]
		for x := 0; x < w; x += stepX {
			off := x * 4
			lum := (int64(row[off])*299 + int64(row[off+1])*587 + int64(row[off+2])*114) / 1000
			lumSum += lum
			lumCnt++
		}
	}
	invert := lumCnt > 0 && (lumSum/lumCnt) < ocrInvertLumThreshold
	if invertMode == ocrInvertOn {
		invert = true
	} else if invertMode == ocrInvertOff {
		invert = false
	}

	// 灰度化（消除 ClearType 彩边）+ 可选反色，同时统计直方图用于对比度拉伸
	var hist [256]int
	for y := 0; y < h; y++ {
		row := nrgba.Pix[y*nrgba.Stride:]
		for x := 0; x < w; x++ {
			off := x * 4
			lum := (int(row[off])*299 + int(row[off+1])*587 + int(row[off+2])*114) / 1000
			if invert {
				lum = 255 - lum
			}
			g := uint8(clampInt(lum, 0, 255))
			row[off] = g
			row[off+1] = g
			row[off+2] = g
			row[off+3] = 255
			hist[g]++
		}
	}
	applyOCRContrastStretch(nrgba, &hist, w*h)
	return nrgba, invert
}

// applyOCRContrastStretch 按 0.1%/99.9% 分位拉伸灰度动态范围，改善浅灰字/低对比度截图。
func applyOCRContrastStretch(img *image.NRGBA, hist *[256]int, total int) {
	if total <= 0 {
		return
	}
	lowTarget := total / 1000
	if lowTarget < 1 {
		lowTarget = 1
	}
	highTarget := total - lowTarget
	if highTarget < 1 {
		highTarget = 1
	}
	lo, hi := 0, 255
	acc := 0
	for i := 0; i < 256; i++ {
		acc += hist[i]
		if acc >= lowTarget {
			lo = i
			break
		}
	}
	acc = 0
	for i := 0; i < 256; i++ {
		acc += hist[i]
		if acc >= highTarget {
			hi = i
			break
		}
	}
	// 动态范围过窄或已占满全量程时不处理，避免放大噪声
	if hi-lo < 32 || (lo == 0 && hi == 255) {
		return
	}
	var lut [256]uint8
	span := hi - lo
	for i := 0; i < 256; i++ {
		lut[i] = uint8(clampInt((i-lo)*255/span, 0, 255))
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	for y := 0; y < h; y++ {
		row := img.Pix[y*img.Stride:]
		for x := 0; x < w; x++ {
			off := x * 4
			g := lut[row[off]]
			row[off] = g
			row[off+1] = g
			row[off+2] = g
		}
	}
}

// chooseOCRTileCutRow 在分块边界附近寻找墨迹最少的一行作为切点，避免从文字行中间截断。
func chooseOCRTileCutRow(img *image.NRGBA, start, end int) int {
	window := 48
	if max := (end - start) / 4; window > max {
		window = max
	}
	if window < 1 {
		return end
	}
	bestRow := end
	bestInk := -1
	for y := end - window; y < end; y++ {
		ink := countOCRRowInk(img, y)
		if bestInk < 0 || ink < bestInk {
			bestInk = ink
			bestRow = y
		}
		if ink == 0 {
			return y
		}
	}
	if bestRow <= start {
		return end
	}
	return bestRow
}

// countOCRRowInk 统计某一行中深色文字像素数量（归一化后文字为深色）。
func countOCRRowInk(img *image.NRGBA, y int) int {
	if y < img.Rect.Min.Y || y >= img.Rect.Max.Y {
		return 0
	}
	row := img.Pix[(y-img.Rect.Min.Y)*img.Stride:]
	w := img.Rect.Dx()
	count := 0
	for x := 0; x < w; x++ {
		if row[x*4] < 128 {
			count++
		}
	}
	return count
}

// prepareOCRTile 裁剪归一化图像中的 [top,bottom) 行并放大、补白，供单次 OCR 调用。
func prepareOCRTile(norm *image.NRGBA, top, bottom int, scale float64) *image.NRGBA {
	w := norm.Bounds().Dx()
	th := bottom - top
	if w <= 0 || th <= 0 {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1))
	}

	tile := image.NewNRGBA(image.Rect(0, 0, w, th))
	for y := 0; y < th; y++ {
		copy(tile.Pix[y*tile.Stride:(y+1)*tile.Stride], norm.Pix[(top+y)*norm.Stride:(top+y+1)*norm.Stride])
	}

	scaled := tile
	if scale > 1 {
		dstW := int(math.Round(float64(w) * scale))
		dstH := int(math.Round(float64(th) * scale))
		if dstW < 1 {
			dstW = 1
		}
		if dstH < 1 {
			dstH = 1
		}
		scaled = upscaleBicubicNRGBA(tile, dstW, dstH)
	}

	sw, sh := scaled.Bounds().Dx(), scaled.Bounds().Dy()
	out := image.NewNRGBA(image.Rect(0, 0, sw+ocrPadding*2, sh+ocrPadding*2))
	for i := range out.Pix {
		out.Pix[i] = 255
	}
	draw.Draw(out, image.Rect(ocrPadding, ocrPadding, ocrPadding+sw, ocrPadding+sh), scaled, image.Point{}, draw.Src)
	return out
}

// preprocessOCRImage 对整张截图执行归一化与自适应放大（单块预处理，供测试与常规截图使用）。
func preprocessOCRImage(src image.Image) *image.NRGBA {
	norm, _ := normalizeOCRSource(src, ocrInvertAuto)
	if norm == nil {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1))
	}
	w, h := norm.Bounds().Dx(), norm.Bounds().Dy()
	return prepareOCRTile(norm, 0, h, chooseOCRScale(w))
}

// cubicKernel Catmull-Rom 三次插值核（a=-0.5），用于放大时保持文字边缘锐度。
func cubicKernel(s float64) float64 {
	const a = -0.5
	s = math.Abs(s)
	if s <= 1 {
		return (a+2)*s*s*s - (a+3)*s*s + 1
	}
	if s < 2 {
		return a*s*s*s - 5*a*s*s + 8*a*s - 4*a
	}
	return 0
}

// upscaleBicubicNRGBA 使用 Catmull-Rom 双三次插值放大灰度图。
// 相比双线性插值能更好保留小字笔画边缘（2x 放大下 13px 中文表格仍可准确识别），
// 源图已是纯灰度，故只处理亮度通道并分离式（先横向后纵向）计算以降低耗时与内存。
func upscaleBicubicNRGBA(src *image.NRGBA, dstW, dstH int) *image.NRGBA {
	srcW, srcH := src.Bounds().Dx(), src.Bounds().Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	if srcW <= 1 || srcH <= 1 || dstW <= 0 || dstH <= 0 {
		draw.Draw(dst, dst.Bounds(), src, image.Point{}, draw.Src)
		return dst
	}

	horiz := make([]uint8, dstW*srcH)
	for x := 0; x < dstW; x++ {
		sx := (float64(x)+0.5)*float64(srcW)/float64(dstW) - 0.5
		x0 := int(math.Floor(sx))
		fx := sx - float64(x0)
		w0 := cubicKernel(fx + 1)
		w1 := cubicKernel(fx)
		w2 := cubicKernel(1 - fx)
		w3 := cubicKernel(2 - fx)
		i0 := clampInt(x0-1, 0, srcW-1)
		i1 := clampInt(x0, 0, srcW-1)
		i2 := clampInt(x0+1, 0, srcW-1)
		i3 := clampInt(x0+2, 0, srcW-1)
		for y := 0; y < srcH; y++ {
			row := src.Pix[y*src.Stride:]
			v := float64(row[i0*4])*w0 + float64(row[i1*4])*w1 +
				float64(row[i2*4])*w2 + float64(row[i3*4])*w3
			horiz[y*dstW+x] = uint8(clampInt(int(v+0.5), 0, 255))
		}
	}

	for y := 0; y < dstH; y++ {
		sy := (float64(y)+0.5)*float64(srcH)/float64(dstH) - 0.5
		y0 := int(math.Floor(sy))
		fy := sy - float64(y0)
		w0 := cubicKernel(fy + 1)
		w1 := cubicKernel(fy)
		w2 := cubicKernel(1 - fy)
		w3 := cubicKernel(2 - fy)
		j0 := clampInt(y0-1, 0, srcH-1)
		j1 := clampInt(y0, 0, srcH-1)
		j2 := clampInt(y0+1, 0, srcH-1)
		j3 := clampInt(y0+2, 0, srcH-1)
		r0 := horiz[j0*dstW:]
		r1 := horiz[j1*dstW:]
		r2 := horiz[j2*dstW:]
		r3 := horiz[j3*dstW:]
		rowDst := dst.Pix[y*dst.Stride:]
		for x := 0; x < dstW; x++ {
			v := float64(r0[x])*w0 + float64(r1[x])*w1 +
				float64(r2[x])*w2 + float64(r3[x])*w3
			g := uint8(clampInt(int(v+0.5), 0, 255))
			off := x * 4
			rowDst[off] = g
			rowDst[off+1] = g
			rowDst[off+2] = g
			rowDst[off+3] = 255
		}
	}
	return dst
}

// mergeAndCleanOCRLines 将带边界框信息的片段按垂直重叠聚类为水平表格行，
// 同一行内按 X 坐标从左到右排列并以空格/制表间距拼接，避免多列表格被竖向拆散；
// 同时去重分块重叠区域产生的重复片段。
func mergeAndCleanOCRLines(raw []ocrTextLine) []string {
	cleaned := make([]ocrTextLine, 0, len(raw))
	hasCoords := false
	for _, item := range raw {
		t := cleanOCRIconNoise(cleanOCRLineText(item.text))
		if t == "" {
			continue
		}
		item.text = t
		if item.height > 0 && item.width > 0 {
			hasCoords = true
		}
		cleaned = append(cleaned, item)
	}
	if len(cleaned) == 0 {
		return nil
	}
	if !hasCoords {
		out := make([]string, len(cleaned))
		for i, c := range cleaned {
			out[i] = c.text
		}
		return out
	}

	sort.SliceStable(cleaned, func(i, j int) bool {
		ci := cleaned[i].y + cleaned[i].height*0.5
		cj := cleaned[j].y + cleaned[j].height*0.5
		if ci != cj {
			return ci < cj
		}
		return cleaned[i].x < cleaned[j].x
	})

	type rowGroup struct {
		centerY float32
		avgH    float32
		items   []ocrTextLine
	}
	var groups []rowGroup
	for _, item := range cleaned {
		cy := item.y + item.height*0.5
		h := item.height
		if h <= 0 {
			h = 16
		}
		if len(groups) > 0 {
			last := &groups[len(groups)-1]
			tol := float32(math.Min(float64(last.avgH), float64(h))) * 0.6
			if tol < 8 {
				tol = 8
			}
			sameRow := float32(math.Abs(float64(cy-last.centerY))) <= tol
			if !sameRow && item.height > 0 && last.avgH > 0 {
				sameRow = verticalOverlapRatio(item.y, item.height, last.centerY-last.avgH*0.5, last.avgH) >= 0.45
			}
			if sameRow {
				n := float32(len(last.items))
				last.centerY = (last.centerY*n + cy) / (n + 1)
				last.avgH = (last.avgH*n + h) / (n + 1)
				last.items = append(last.items, item)
				continue
			}
		}
		groups = append(groups, rowGroup{
			centerY: cy,
			avgH:    h,
			items:   []ocrTextLine{item},
		})
	}

	out := make([]string, 0, len(groups))
	for _, g := range groups {
		sort.SliceStable(g.items, func(i, j int) bool {
			return g.items[i].x < g.items[j].x
		})
		// 去重：分块重叠区域会重复识别同一片段，保留首个
		kept := make([]ocrTextLine, 0, len(g.items))
		for _, it := range g.items {
			if len(kept) > 0 {
				prev := kept[len(kept)-1]
				if it.text == prev.text && horizontalOverlapRatio(it, prev) >= 0.5 {
					continue
				}
			}
			kept = append(kept, it)
		}
		var b strings.Builder
		for i, it := range kept {
			if i > 0 {
				prev := kept[i-1]
				gap := it.x - (prev.x + prev.width)
				if gap > g.avgH*1.8 {
					b.WriteString("    ")
				} else {
					b.WriteString(" ")
				}
			}
			b.WriteString(it.text)
		}
		if lineStr := strings.TrimSpace(b.String()); lineStr != "" {
			out = append(out, lineStr)
		}
	}
	return out
}

func verticalOverlapRatio(y1, h1, y2, h2 float32) float32 {
	if h1 <= 0 || h2 <= 0 {
		return 0
	}
	top := y1
	if y2 > top {
		top = y2
	}
	bottom := y1 + h1
	if y2+h2 < bottom {
		bottom = y2 + h2
	}
	if bottom <= top {
		return 0
	}
	minH := h1
	if h2 < minH {
		minH = h2
	}
	return (bottom - top) / minH
}

func horizontalOverlapRatio(a, b ocrTextLine) float32 {
	if a.width <= 0 || b.width <= 0 {
		return 0
	}
	left := a.x
	if b.x > left {
		left = b.x
	}
	right := a.x + a.width
	if b.x+b.width < right {
		right = b.x + b.width
	}
	if right <= left {
		return 0
	}
	minW := a.width
	if b.width < minW {
		minW = b.width
	}
	return (right - left) / minW
}

// cleanOCRIconNoise 清理被误识别成字符的图标残影：
// 丢弃整行仅由偏旁/几何符号组成的纯图标噪声行，并剔除行首「图标字符 + 空格」前缀
// （如 "0 开始(Alt+Q)" → "开始(Alt+Q)"），保留正文与表格数值。
func cleanOCRIconNoise(line string) string {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return ""
	}
	runes := []rune(trimmed)
	if len(runes) <= 3 {
		allNoise := true
		for _, r := range runes {
			if r == ' ' {
				continue
			}
			if !strings.ContainsRune(ocrNoiseOnlyRunes, r) {
				allNoise = false
				break
			}
		}
		if allNoise {
			return ""
		}
	}
	if len(runes) >= 2 && strings.ContainsRune(ocrIconPrefixRunes, runes[0]) && unicode.IsSpace(runes[1]) {
		if rest := strings.TrimSpace(string(runes[1:])); rest != "" {
			return rest
		}
	}
	return trimmed
}

func isCJKRune(r rune) bool {
	return unicode.Is(unicode.Han, r) ||
		(r >= 0x3000 && r <= 0x303F) || // CJK 标点
		(r >= 0xFF00 && r <= 0xFFEF) // 全角字符与全角标点
}

func isCommonPunct(r rune) bool {
	return strings.ContainsRune(":;,.!?()[]{}<>\"'、。，：；！？（）【】《》“”‘’—·", r)
}

func isNumericSep(r rune) bool {
	return strings.ContainsRune("/,:：.，%‰", r)
}

// cleanOCRLineText 清洗 Windows.Media.Ocr 输出的多余字间空格与全角数字/标点：
// 去除零宽字符、数字间全角逗号/冒号归一化为半角、去除汉字与标点周围的空格，
// 同时完整保留英文单词和数字之间的空格。
func cleanOCRLineText(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}

	runes := make([]rune, 0, len(trimmed))
	for _, r := range trimmed {
		switch r {
		case '\u200B', '\u200C', '\u200D', '\uFEFF', '\u2060':
			continue
		}
		// 全角数字/字母归一化为半角
		switch {
		case r >= 0xFF10 && r <= 0xFF19:
			r = r - 0xFF10 + '0'
		case r >= 0xFF21 && r <= 0xFF3A:
			r = r - 0xFF21 + 'A'
		case r >= 0xFF41 && r <= 0xFF5A:
			r = r - 0xFF41 + 'a'
		}
		runes = append(runes, r)
	}

	// 数字之间的全角逗号/冒号/分号（如 11，150 / 9：43）归一化为半角
	for i, r := range runes {
		if r != '，' && r != '：' && r != '；' {
			continue
		}
		p := i - 1
		for p >= 0 && unicode.IsSpace(runes[p]) {
			p--
		}
		n := i + 1
		for n < len(runes) && unicode.IsSpace(runes[n]) {
			n++
		}
		if p < 0 || n >= len(runes) || !unicode.IsDigit(runes[p]) || !unicode.IsDigit(runes[n]) {
			continue
		}
		switch r {
		case '，':
			runes[i] = ','
		case '：':
			runes[i] = ':'
		case '；':
			runes[i] = ';'
		}
	}

	var out []rune
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if unicode.IsSpace(r) {
			if len(out) == 0 {
				continue
			}
			j := i + 1
			for j < len(runes) && unicode.IsSpace(runes[j]) {
				j++
			}
			if j >= len(runes) {
				break
			}
			prev := out[len(out)-1]
			next := runes[j]
			i = j - 1
			if isCommonPunct(next) ||
				(isCJKRune(prev) && isCJKRune(next)) ||
				(isCommonPunct(prev) && (isCJKRune(next) || unicode.IsDigit(next))) ||
				(unicode.IsDigit(prev) && isNumericSep(next)) ||
				(isNumericSep(prev) && (unicode.IsDigit(next) || isNumericSep(next))) {
				continue
			}
			out = append(out, ' ')
			continue
		}
		out = append(out, r)
	}
	return strings.TrimSpace(string(out))
}
