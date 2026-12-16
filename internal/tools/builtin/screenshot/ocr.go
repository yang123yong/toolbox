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

// RecognizeImageOCR 对前端传入的截图 DataURL 执行离线文字识别（Windows 原生 WinRT OCR）。
// 识别前会自动进行暗色反色、小图双倍放大及白边留白预处理，并对中文识别结果执行字间空格清洗。
func RecognizeImageOCR(dataURL string) (*OCRResult, error) {
	started := time.Now()
	img, err := decodeImageFromDataURL(dataURL)
	if err != nil {
		return nil, err
	}

	pre := preprocessOCRImage(img)
	lines, engineName, err := recognizeNativeOCR(pre)
	if err != nil {
		return nil, err
	}

	cleanedLines := make([]string, 0, len(lines))
	for _, line := range lines {
		c := cleanOCRLineText(line)
		if c != "" {
			cleanedLines = append(cleanedLines, c)
		}
	}

	return &OCRResult{
		Text:       strings.Join(cleanedLines, "\n"),
		Lines:      cleanedLines,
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

// preprocessOCRImage 对截图进行识别前增强：
// 1. 若整体偏暗色主题（平均亮度 < 110），反转 RGB 为白底黑字以提升 WinRT OCR 召回率；
// 2. 若图片尺寸较小（短边 < 140 或宽 < 600），做 2x 双线性放大减少小字号英文混淆；
// 3. 四周补 16px 纯白留白，防止贴边文字被文字行检测器截断。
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

	if invert {
		for y := 0; y < h; y++ {
			row := nrgba.Pix[y*nrgba.Stride:]
			for x := 0; x < w; x++ {
				off := x * 4
				row[off] = 255 - row[off]
				row[off+1] = 255 - row[off+1]
				row[off+2] = 255 - row[off+2]
				row[off+3] = 255
			}
		}
	}

	// 小图 2x 双线性放大（受限于单边不超过 3600px，避免超长图触发 WinRT MaxImageDimension 上限）
	scaled := nrgba
	if (w < 600 || h < 140) && w*2 <= 3600 && h*2 <= 3600 {
		scaled = upscaleBilinearNRGBA(nrgba, w*2, h*2)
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

func isCJKRune(r rune) bool {
	return unicode.Is(unicode.Han, r) ||
		(r >= 0x3000 && r <= 0x303F) || // CJK 标点
		(r >= 0xFF00 && r <= 0xFFEF) // 全角字符与全角标点
}

func isCommonPunct(r rune) bool {
	return strings.ContainsRune(":;,.!?()[]{}<>\"'、。，：；！？（）【】《》“”‘’—·", r)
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
			// 跳过连续空白，找到下一个非空字符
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
			// 两侧只要都是汉字/全角符号，或一侧为汉字且另一侧为常见标点，则剔除空格
			if (isCJKRune(prev) && isCJKRune(next)) ||
				(isCJKRune(prev) && isCommonPunct(next)) ||
				(isCommonPunct(prev) && isCJKRune(next)) {
				continue
			}
			out = append(out, ' ')
			continue
		}
		out = append(out, r)
	}
	return strings.TrimSpace(string(out))
}
