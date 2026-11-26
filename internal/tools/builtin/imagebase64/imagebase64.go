// Package imagebase64 提供「图片 Base64 编码」工具模块：
//   - 本地图片文件或字节转 Base64 编码字符串（DataURL 格式、HTML <img> 格式、CSS 格式）
//   - Base64 字符串还原图片、检测 MIME 类型、提取尺寸与文件大小
package imagebase64

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"toolbox/internal/tools"
)

const ToolID = "image-base64"

const (
	ActionParseBase64 = "parse-base64"
)

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "图片 Base64 编码",
		Description: "图片与 Base64 字符串双向转换工具：支持图片生成 DataURL/HTML/CSS 代码，以及 Base64 还原预览图片与下载",
		Category:    tools.CatConvert, // 归入「转换与格式化」分类
		Tags:        []string{"图片", "base64", "img", "dataurl", "图片编码", "图片转base64", "base64转图片"},
		Keywords: []string{
			"图片base64", "图片转base64", "base64转图片", "dataurl", "img", "css背景",
			"base64", "图片编码", "图片解码", "png转base64", "jpg转base64",
		},
		Icon:     "image",
		Order:    40,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/图片Base64互转使用说明.md",
		Degraded: "纯内存编码与字符串解析，离线完全正常使用",
	}
}

type Payload struct {
	Action string `json:"action"`
	Base64 string `json:"base64"` // 传入的 Base64 字符串
}

type ParseResult struct {
	MimeType   string `json:"mimeType"`   // image/png, image/jpeg, etc.
	PureBase64 string `json:"pureBase64"` // 纯 Base64
	DataURL    string `json:"dataUrl"`    // data:image/png;base64,...
	SizeBytes  int    `json:"sizeBytes"`  // 解码后的字节大小
	SizeText   string `json:"sizeText"`   // 文件大小描述 (如 12.5 KB)
	IsValid    bool   `json:"isValid"`
	ErrText    string `json:"errText"`
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if strings.TrimSpace(payload) != "" {
		if err := json.Unmarshal([]byte(payload), &p); err != nil {
			return nil, fmt.Errorf("参数解析失败: %w", err)
		}
	}

	switch p.Action {
	case "", ActionParseBase64:
		return parseBase64Data(p.Base64), nil
	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}

func parseBase64Data(rawInput string) *ParseResult {
	cleanedInput := stripWrapper(rawInput)
	if cleanedInput == "" {
		return &ParseResult{IsValid: false, ErrText: "请输入 Base64 字符串"}
	}

	var mimeType string
	var payloadB64 string

	// 1. 判断是否包含 data:...;base64, 前缀（不区分大小写），剔除附带参数如 ;charset=utf-8
	if len(cleanedInput) >= 5 && strings.EqualFold(cleanedInput[:5], "data:") {
		lower := strings.ToLower(cleanedInput)
		idx := strings.Index(lower, ";base64,")
		if idx != -1 {
			rawMime := strings.ToLower(strings.TrimSpace(cleanedInput[5:idx]))
			if semi := strings.IndexByte(rawMime, ';'); semi != -1 {
				rawMime = strings.TrimSpace(rawMime[:semi])
			}
			mimeType = rawMime
			payloadB64 = cleanedInput[idx+8:]
		} else {
			payloadB64 = cleanedInput
		}
	} else {
		payloadB64 = cleanedInput
	}

	// 2. 尝试兼容标准 / 无填充 / URL-safe Base64 解码
	decoded, err := decodeFlexibleBase64(payloadB64)
	if err != nil {
		return &ParseResult{
			IsValid: false,
			ErrText: fmt.Sprintf("Base64 解码失败: %v", err),
		}
	}
	if len(decoded) == 0 {
		return &ParseResult{
			IsValid: false,
			ErrText: "解码结果为空，请检查输入的 Base64 字符串",
		}
	}

	// 3. 校验或自动探测图片 MIME 类型
	if mimeType != "" {
		if !strings.HasPrefix(mimeType, "image/") {
			return &ParseResult{
				IsValid: false,
				ErrText: fmt.Sprintf("非图片 MIME 类型 (%s)，请确认输入是否为图片 Base64", mimeType),
			}
		}
	} else {
		mimeType = detectImageMime(decoded)
		if mimeType == "" {
			return &ParseResult{
				IsValid: false,
				ErrText: "未识别为有效图片格式，请确认输入是否为图片的 Base64",
			}
		}
	}

	canonicalB64 := base64.StdEncoding.EncodeToString(decoded)
	dataURL := fmt.Sprintf("data:%s;base64,%s", mimeType, canonicalB64)
	sizeBytes := len(decoded)

	return &ParseResult{
		MimeType:   mimeType,
		PureBase64: canonicalB64,
		DataURL:    dataURL,
		SizeBytes:  sizeBytes,
		SizeText:   formatFileSize(sizeBytes),
		IsValid:    true,
	}
}

func stripWrapper(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "background-image:") || strings.HasPrefix(lower, "background:") {
		if colonIdx := strings.IndexByte(s, ':'); colonIdx != -1 {
			s = strings.TrimSpace(s[colonIdx+1:])
			s = strings.TrimSpace(strings.TrimSuffix(s, ";"))
			lower = strings.ToLower(s)
		}
	}
	if strings.HasPrefix(lower, "url(") {
		trimmed := strings.TrimSpace(strings.TrimSuffix(s, ";"))
		if strings.HasSuffix(trimmed, ")") {
			s = strings.TrimSpace(trimmed[4 : len(trimmed)-1])
		}
	}
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	return s
}

func decodeFlexibleBase64(b64 string) ([]byte, error) {
	cleaned := strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\n', '\r', '\t':
			return -1
		default:
			return r
		}
	}, b64)
	if cleaned == "" {
		return nil, fmt.Errorf("Base64 内容为空")
	}

	if decoded, err := base64.StdEncoding.DecodeString(cleaned); err == nil {
		return decoded, nil
	}
	unpadded := strings.TrimRight(cleaned, "=")
	if decoded, err := base64.RawStdEncoding.DecodeString(unpadded); err == nil {
		return decoded, nil
	}
	urlNorm := strings.NewReplacer("-", "+", "_", "/").Replace(unpadded)
	if decoded, err := base64.RawStdEncoding.DecodeString(urlNorm); err == nil {
		return decoded, nil
	}
	return base64.StdEncoding.DecodeString(cleaned)
}

func detectImageMime(decoded []byte) string {
	if len(decoded) == 0 {
		return ""
	}
	if len(decoded) >= 12 && string(decoded[:4]) == "RIFF" && string(decoded[8:12]) == "WEBP" {
		return "image/webp"
	}
	if len(decoded) >= 4 && decoded[0] == 0x00 && decoded[1] == 0x00 && decoded[2] == 0x01 && decoded[3] == 0x00 {
		return "image/x-icon"
	}
	if len(decoded) >= 6 && (string(decoded[:6]) == "GIF87a" || string(decoded[:6]) == "GIF89a") {
		return "image/gif"
	}
	if len(decoded) >= 12 && string(decoded[4:8]) == "ftyp" {
		brand := string(decoded[8:12])
		if brand == "avif" || brand == "avis" {
			return "image/avif"
		}
	}
	if len(decoded) >= 4 && ((decoded[0] == 'I' && decoded[1] == 'I' && decoded[2] == 0x2a && decoded[3] == 0x00) ||
		(decoded[0] == 'M' && decoded[1] == 'M' && decoded[2] == 0x00 && decoded[3] == 0x2a)) {
		return "image/tiff"
	}

	detected := http.DetectContentType(decoded)
	if strings.HasPrefix(detected, "image/") {
		return detected
	}

	head := strings.ToLower(string(decoded[:min(len(decoded), 512)]))
	if strings.Contains(head, "<svg") {
		return "image/svg+xml"
	}
	return ""
}

func formatFileSize(bytes int) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	}
	if bytes < 1024*1024 {
		return fmt.Sprintf("%.2f KB", float64(bytes)/1024.0)
	}
	return fmt.Sprintf("%.2f MB", float64(bytes)/(1024.0*1024.0))
}
