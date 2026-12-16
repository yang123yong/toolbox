package screenshot

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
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

// RecognizeImageOCR 对前端传入的截图 DataURL 执行离线文字识别（Windows 原生 WinRT OCR）。
// 识别前会自动进行暗色反色、ClearType 去彩边灰度化、常规截图 2x 放大与对比度增强，
// 并按纵坐标对齐合并同一水平行上的多列表格单元。
func RecognizeImageOCR(dataURL string) (*OCRResult, error) {
	started := time.Now()
	img, err := decodeImageFromDataURL(dataURL)
	if err != nil {
		return nil, err
	}

	pre := preprocessOCRImage(img)
	rawLines, engineName, err := recognizeNativeOCR(pre)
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

// preprocessOCRImage 对截图进行离线识别前增强：
// 1. 转为纯亮度灰度图（消除 Windows ClearType 亚像素红蓝彩边对细笔画的干扰）；
// 2. 若整体偏暗色主题（平均亮度 < 110），反转为白底黑字并轻度拉伸字迹对比度；
// 3. 对常规桌面截图（宽高 <= 1800px）默认 2x 双线性放大（极小图 3x），将 12px UI 小字提升至 OCR 最佳字高；
// 4. 四周补 16px 纯白留白，防止贴边文字被文字行检测器截断。
func preprocessOCRImage(src image.Image) *image.NRGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1))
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
	invert := lumCnt > 0 && (lumSum/lumCnt) < 110

	// 灰度化 + 反色 + 轻度对比度增强，消除 ClearType 彩边并加实 1px 细字体笔画
	for y := 0; y < h; y++ {
		row := nrgba.Pix[y*nrgba.Stride:]
		for x := 0; x < w; x++ {
			off := x * 4
			lum := (int(row[off])*299 + int(row[off+1])*587 + int(row[off+2])*114) / 1000
			if invert {
				lum = 255 - lum
			}
			if lum >= 232 {
				lum = 255
			} else if lum < 165 {
				lum = (lum * 72) / 100
			}
			g := uint8(clampInt(lum, 0, 255))
			row[off] = g
			row[off+1] = g
			row[off+2] = g
			row[off+3] = 255
		}
	}

	// 常规 UI 截图（如 892x486 资源管理器列表）默认 2x 放大，极小截图 3x 放大
	scaleFactor := 1
	if w < 300 && h < 120 && w*3 <= 3600 && h*3 <= 3600 {
		scaleFactor = 3
	} else if maxInt(w, h) <= 1800 && w*2 <= 3600 && h*2 <= 3600 {
		scaleFactor = 2
	}

	scaled := nrgba
	if scaleFactor > 1 {
		scaled = upscaleBilinearNRGBA(nrgba, w*scaleFactor, h*scaleFactor)
	}

	const pad = 16
	sw, sh := scaled.Bounds().Dx(), scaled.Bounds().Dy()
	out := image.NewNRGBA(image.Rect(0, 0, sw+pad*2, sh+pad*2))
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	for y := 0; y < out.Bounds().Dy(); y++ {
		row := out.Pix[y*out.Stride:]
		for x := 0; x < out.Bounds().Dx(); x++ {
			off := x * 4
			row[off] = white.R
			row[off+1] = white.G
			row[off+2] = white.B
			row[off+3] = white.A
		}
	}
	draw.Draw(out, image.Rect(pad, pad, pad+sw, pad+sh), scaled, image.Point{}, draw.Src)
	return out
}

func upscaleBilinearNRGBA(src *image.NRGBA, dstW, dstH int) *image.NRGBA {
	srcW, srcH := src.Bounds().Dx(), src.Bounds().Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	if srcW <= 1 || srcH <= 1 {
		draw.Draw(dst, dst.Bounds(), src, image.Point{}, draw.Src)
		return dst
	}

	for dy := 0; dy < dstH; dy++ {
		sy := float64(dy) * float64(srcH-1) / float64(dstH-1)
		y0 := int(sy)
		y1 := minInt(srcH-1, y0+1)
		fy := sy - float64(y0)
		rowDst := dst.Pix[dy*dst.Stride:]
		row0 := src.Pix[y0*src.Stride:]
		row1 := src.Pix[y1*src.Stride:]

		for dx := 0; dx < dstW; dx++ {
			sx := float64(dx) * float64(srcW-1) / float64(dstW-1)
			x0 := int(sx)
			x1 := minInt(srcW-1, x0+1)
			fx := sx - float64(x0)

			o00 := x0 * 4
			o10 := x1 * 4
			w00 := (1 - fx) * (1 - fy)
			w10 := fx * (1 - fy)
			w01 := (1 - fx) * fy
			w11 := fx * fy

			do := dx * 4
			for c := 0; c < 3; c++ {
				v := float64(row0[o00+c])*w00 +
					float64(row0[o10+c])*w10 +
					float64(row1[o00+c])*w01 +
					float64(row1[o10+c])*w11
				rowDst[do+c] = uint8(clampInt(int(v+0.5), 0, 255))
			}
			rowDst[do+3] = 255
		}
	}
	return dst
}

// mergeAndCleanOCRLines 将带边界框信息的片段按垂直中心坐标聚类为水平表格行，
// 同一行内按 X 坐标从左到右排列并以空格/制表间距拼接，避免多列表格被竖向拆散。
func mergeAndCleanOCRLines(raw []ocrTextLine) []string {
	cleaned := make([]ocrTextLine, 0, len(raw))
	hasCoords := false
	for _, item := range raw {
		t := cleanOCRLineText(item.text)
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
		if math.Abs(float64(ci-cj)) <= 6 {
			return cleaned[i].x < cleaned[j].x
		}
		return ci < cj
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
			if float32(math.Abs(float64(cy-last.centerY))) <= tol {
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
		var b strings.Builder
		for i, it := range g.items {
			if i > 0 {
				prev := g.items[i-1]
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

func isCJKRune(r rune) bool {
	return unicode.Is(unicode.Han, r) ||
		(r >= 0x3000 && r <= 0x303F) || // CJK 标点
		(r >= 0xFF00 && r <= 0xFFEF) // 全角字符与全角标点
}

func isCommonPunct(r rune) bool {
	return strings.ContainsRune(":;,.!?()[]{}<>\"'、。，：；！？（）【】《》“”‘’—·", r)
}

func isNumericSep(r rune) bool {
	return strings.ContainsRune("/,:：.", r)
}

// cleanOCRLineText 清洗 Windows.Media.Ocr 输出的多余字间空格：
// 去除汉字与汉字之间、汉字与标点之间的空格，同时完整保留英文单词和数字之间的空格。
func cleanOCRLineText(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	runes := []rune(trimmed)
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
			if (isCJKRune(prev) && isCJKRune(next)) ||
				(isCJKRune(prev) && isCommonPunct(next)) ||
				(isCommonPunct(prev) && isCJKRune(next)) ||
				(unicode.IsDigit(prev) && isNumericSep(next)) ||
				(isNumericSep(prev) && unicode.IsDigit(next)) {
				continue
			}
			out = append(out, ' ')
			continue
		}
		out = append(out, r)
	}
	return strings.TrimSpace(string(out))
}
