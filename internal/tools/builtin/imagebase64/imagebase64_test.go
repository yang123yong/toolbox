package imagebase64

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func runParse(t *testing.T, raw string) *ParseResult {
	t.Helper()
	tool := New()
	payloadBytes, err := json.Marshal(Payload{Action: ActionParseBase64, Base64: raw})
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	res, err := tool.Run(context.Background(), string(payloadBytes))
	if err != nil {
		t.Fatalf("Run() 执行失败: %v", err)
	}
	data, ok := res.(*ParseResult)
	if !ok {
		t.Fatalf("返回结果类型不匹配")
	}
	return data
}

func TestImageBase64Tool(t *testing.T) {
	tool := New()
	info := tool.Info()

	if info.ID != "image-base64" {
		t.Fatalf("Tool ID 应为 image-base64，实际为 %s", info.ID)
	}

	// 1 像素红色 PNG 图片的 Base64 字符串
	redDotB64 := "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="
	data := runParse(t, redDotB64)

	if !data.IsValid {
		t.Fatalf("解析 1 像素图片应为有效: %s", data.ErrText)
	}
	if data.MimeType != "image/png" {
		t.Errorf("MIME 类型不匹配，期望 image/png，实际 %s", data.MimeType)
	}
	if data.SizeBytes <= 0 {
		t.Errorf("解码字节大小应大于 0")
	}

	t.Logf("MIME: %s, 大小: %s, DataURL 长度: %d", data.MimeType, data.SizeText, len(data.DataURL))
}

func TestParseUrlSafeAndUnpaddedBase64(t *testing.T) {
	// URL-safe 无填充 PNG（包含 - / _ 与去掉 =）
	pngBytes, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==")
	if err != nil {
		t.Fatalf("decode sample failed: %v", err)
	}
	urlSafeNoPad := base64.RawURLEncoding.EncodeToString(pngBytes)
	data := runParse(t, urlSafeNoPad)

	if !data.IsValid {
		t.Fatalf("应支持 URL-safe 无填充 Base64: %s", data.ErrText)
	}
	if data.MimeType != "image/png" {
		t.Fatalf("期望 image/png，实际 %s", data.MimeType)
	}
	if !strings.HasPrefix(data.DataURL, "data:image/png;base64,") {
		t.Fatalf("DataURL 前缀异常: %s", data.DataURL)
	}
}

func TestParseCssUrlWrapperAndMagicBytes(t *testing.T) {
	// WebP magic header (RIFF + 4 bytes size + WEBP)
	webpHeader := []byte{'R', 'I', 'F', 'F', 0x10, 0x00, 0x00, 0x00, 'W', 'E', 'B', 'P', 'V', 'P', '8', ' '}
	wrapped := `background-image: url("` + base64.StdEncoding.EncodeToString(webpHeader) + `");`
	data := runParse(t, wrapped)

	if !data.IsValid {
		t.Fatalf("应支持剥离 CSS url(...) 包装: %s", data.ErrText)
	}
	if data.MimeType != "image/webp" {
		t.Fatalf("期望识别为 image/webp，实际 %s", data.MimeType)
	}

	// ICO magic header + SVG detection
	icoB64 := base64.StdEncoding.EncodeToString([]byte{0x00, 0x00, 0x01, 0x00, 0x01, 0x00})
	if res := runParse(t, icoB64); !res.IsValid || res.MimeType != "image/x-icon" {
		t.Fatalf("期望识别为 image/x-icon，实际 isValid=%v mime=%s err=%s", res.IsValid, res.MimeType, res.ErrText)
	}

	svgB64 := base64.StdEncoding.EncodeToString([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"></svg>`))
	if res := runParse(t, svgB64); !res.IsValid || res.MimeType != "image/svg+xml" {
		t.Fatalf("期望识别为 image/svg+xml，实际 isValid=%v mime=%s err=%s", res.IsValid, res.MimeType, res.ErrText)
	}
}

func TestParseNonImageBase64ReturnsInvalid(t *testing.T) {
	plainTextB64 := base64.StdEncoding.EncodeToString([]byte("hello world not an image"))
	data := runParse(t, plainTextB64)

	if data.IsValid {
		t.Fatalf("非图片 Base64 不应返回 IsValid=true (mime=%s)", data.MimeType)
	}
	if data.ErrText == "" {
		t.Fatalf("非图片 Base64 应返回明确错误说明")
	}
}
