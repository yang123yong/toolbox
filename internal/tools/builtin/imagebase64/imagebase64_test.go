package imagebase64

import (
	"context"
	"testing"
)

func TestImageBase64Tool(t *testing.T) {
	tool := New()
	info := tool.Info()

	if info.ID != "image-base64" {
		t.Fatalf("Tool ID 应为 image-base64，实际为 %s", info.ID)
	}

	// 1 像素红色 PNG 图片的 Base64 字符串
	redDotB64 := "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="

	res, err := tool.Run(context.Background(), `{"action":"parse-base64","base64":"`+redDotB64+`"}`)
	if err != nil {
		t.Fatalf("Run() 执行失败: %v", err)
	}

	data, ok := res.(*ParseResult)
	if !ok {
		t.Fatalf("返回结果类型不匹配")
	}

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
