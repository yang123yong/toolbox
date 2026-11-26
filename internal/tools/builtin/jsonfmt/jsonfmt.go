// Package jsonfmt 是示例工具模块：JSON 格式化 / 压缩。
//
// 它演示了一个工具模块的三要素：
//  1. 元信息（Info）—— 前端据此渲染导航入口；
//  2. 参数约定（Payload）—— 前端传入的 JSON 字符串；
//  3. 业务逻辑（Run）—— 纯 Go 实现，前端无需关心细节。
package jsonfmt

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"toolbox/internal/tools"
)

const (
	// ModeFormat 格式化（美化输出）
	ModeFormat = "format"
	// ModeCompact 压缩（去掉多余空白）
	ModeCompact = "compact"
	// ModeRepair 宽松修复后格式化
	ModeRepair = "repair"
)

// Payload 是前端传入的参数，整体为 JSON 字符串。
type Payload struct {
	Input    string `json:"input"`    // 待处理的 JSON 文本
	Indent   int    `json:"indent"`   // 缩进空格数，范围 1-8，非法值回落为 2
	Mode     string `json:"mode"`     // format（默认）| compact | repair
	SortKeys bool   `json:"sortKeys"` // 是否按对象 Key 字典序递归排序
}

// Result 是回传给前端的结果。
type Result struct {
	Output string `json:"output"` // 处理后的 JSON 文本
	Bytes  int    `json:"bytes"`  // 输出字节数
}

// Tool 实现 tools.Tool 接口。
type Tool struct{}

// New 创建一个 JSON 格式化工具。
func New() *Tool {
	return &Tool{}
}

// Info 返回工具元信息。
// 分类取「转换与格式化」（tools.CatConvert）。
// DocPath 留空：待使用说明文档产出后再填，前端在为空时自动隐藏「使用说明」按钮。
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          "json-formatter",
		Name:        "JSON 格式化",
		Description: "格式化或压缩 JSON 文本，并统计输出字节数",
		Category:    tools.CatConvert, // 归入「转换与格式化」
		Tags:        []string{"json", "format", "pretty"},
		Keywords:    []string{"json", "格式化", "压缩", "美化", "format"},
		Icon:        "braces",
		Order:       20,
		Runtime:     tools.RuntimeBackend, // 大输入下沉后端，避免阻塞 WebView
		Stage:       tools.StageStable,
		DocPath:     "docs/JSON格式化使用说明.md",
		Version:     "1.0.0",
		Degraded:    "", // 纯本地计算，无联网依赖
	}
}

// Run 执行格式化、压缩、宽松修复或 Key 排序。
func (t *Tool) Run(_ context.Context, payload string) (any, error) {
	if strings.TrimSpace(payload) == "" {
		return nil, errors.New("参数不能为空")
	}
	var p Payload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}
	if strings.TrimSpace(p.Input) == "" {
		return nil, errors.New("请输入待处理的 JSON 文本")
	}
	switch p.Mode {
	case "", ModeFormat, ModeCompact, ModeRepair:
	default:
		return nil, fmt.Errorf("不支持的格式化模式: %q", p.Mode)
	}

	indent := p.Indent
	if indent < 1 || indent > 8 {
		indent = 2
	}
	indentStr := strings.Repeat(" ", indent)

	src := p.Input
	if p.Mode == ModeRepair {
		src = repairLooseJSON(src)
	}

	var buf bytes.Buffer
	if p.SortKeys {
		dec := json.NewDecoder(strings.NewReader(src))
		dec.UseNumber()
		var v any
		if err := dec.Decode(&v); err != nil {
			return nil, fmt.Errorf("JSON 解析失败: %w", err)
		}
		var trailing any
		if err := dec.Decode(&trailing); err != io.EOF {
			return nil, errors.New("JSON 末尾存在多余内容")
		}
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if p.Mode != ModeCompact {
			enc.SetIndent("", indentStr)
		}
		if err := enc.Encode(v); err != nil {
			return nil, fmt.Errorf("JSON 排序编码失败: %w", err)
		}
		out := strings.TrimSuffix(buf.String(), "\n")
		return &Result{Output: out, Bytes: len(out)}, nil
	}

	switch p.Mode {
	case ModeCompact:
		if err := json.Compact(&buf, []byte(src)); err != nil {
			return nil, fmt.Errorf("JSON 压缩失败: %w", err)
		}
	default:
		if err := json.Indent(&buf, []byte(src), "", indentStr); err != nil {
			return nil, fmt.Errorf("JSON 格式化失败: %w", err)
		}
	}

	out := buf.String()
	return &Result{Output: out, Bytes: len(out)}, nil
}
