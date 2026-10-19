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
	if payload != "" {
		if err := json.Unmarshal([]byte(payload), &p); err != nil {
			return nil, fmt.Errorf("参数解析失败: %w", err)
		}
	}

	if p.Action == ActionParseBase64 {
		return parseBase64Data(p.Base64), nil
	}

	return parseBase64Data(p.Base64), nil
}

func parseBase64Data(rawInput string) *ParseResult {
	rawInput = strings.TrimSpace(rawInput)
	if rawInput == "" {
		return &ParseResult{IsValid: false, ErrText: "请输入 Base64 字符串"}
	}

	var mimeType string
	var pureB64 string

	// 1. 判断是否包含 data:image/...;base64, 前缀
	if strings.HasPrefix(rawInput, "data:") {
		idx := strings.Index(rawInput, ";base64,")
		if idx != -1 {
			mimeType = rawInput[5:idx]
			pureB64 = rawInput[idx+8:]
		} else {
			pureB64 = rawInput
		}
	} else {
		pureB64 = rawInput
	}

	// 清理多余空格/换行
	pureB64 = strings.ReplaceAll(pureB64, " ", "")
	pureB64 = strings.ReplaceAll(pureB64, "\n", "")
	pureB64 = strings.ReplaceAll(pureB64, "\r", "")

	// 2. 尝试解码
	decoded, err := base64.StdEncoding.DecodeString(pureB64)
	if err != nil {
		return &ParseResult{
			IsValid: false,
			ErrText: fmt.Sprintf("Base64 解码失败: %v", err),
		}
	}

	// 3. 自动探测 MIME 类型
	if mimeType == "" {
		detected := http.DetectContentType(decoded)
		if strings.HasPrefix(detected, "image/") {
			mimeType = detected
		} else if strings.Contains(string(decoded[:min(len(decoded), 100)]), "<svg") {
			mimeType = "image/svg+xml"
		} else {
			mimeType = "image/png" // 默认回落
		}
	}

	dataURL := fmt.Sprintf("data:%s;base64,%s", mimeType, pureB64)
	sizeBytes := len(decoded)

	return &ParseResult{
		MimeType:   mimeType,
		PureBase64: pureB64,
		DataURL:    dataURL,
		SizeBytes:  sizeBytes,
		SizeText:   formatFileSize(sizeBytes),
		IsValid:    true,
	}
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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
