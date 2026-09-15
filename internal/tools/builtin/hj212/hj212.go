// Package hj212 提供 HJ212 环保协议报文工具模块：
// 报文解析（支持 ASCII 报文与十六进制字符串互转）、报文组包、CRC16 计算与校验、批量报文对照。
//
// 通讯包结构（HJ 212-2017 6.3）：
//
//	包头(##) + 数据段长度(4 位) + 数据段 + CRC 校验码(4 位) + 包尾(CRLF)
//
// 长度字段口径：本工具按现场实际口径处理，长度字段是数据段字节数的十进制写法、固定 4 位、
// 不足左补 0（如数据段 132 字节写作 0132、86 字节写作 0086）；解析与组包均按该口径计算与比对，
// 严禁按十六进制解读或比较。历史报文中出现的十六进制写法仅作兼容识别，并在提示中说明。
//
// 数据段结构（6.4）：
//
//	QN=...;ST=...;CN=...;PW=...;MN=...;Flag=...;CP=&&数据区&&
package hj212

import (
	"context"
	"encoding/json"
	"fmt"

	"toolbox/internal/tools"
)

// 工具支持的操作类型。
const (
	ActionParse   = "parse"   // 报文解析
	ActionBuild   = "build"   // 报文组包
	ActionCRC     = "crc"     // CRC 计算与校验
	ActionCompare = "compare" // 批量报文对照
)

// ToolID 是该工具在注册中心中的唯一标识，前端映射表须保持一致。
const ToolID = "hj212"

// Payload 是前端传入的参数（整体为 JSON 字符串），不同操作按需取用其中字段。
type Payload struct {
	Action string `json:"action"` // parse | build | crc | compare

	Raw  string `json:"raw"`  // 原始报文（parse / compare 使用，compare 支持多行）
	Text string `json:"text"` // 任意文本（crc 使用）

	// Encoding 指定 parse 的输入形态：ascii（默认，ASCII 报文原文）/ hex（整帧十六进制字符串）。
	// ascii 时额外回填整帧十六进制字符串；hex 时先还原为 ASCII 报文再解析。
	Encoding string `json:"encoding"`

	QN         string `json:"qn"`
	ST         string `json:"st"`
	CN         string `json:"cn"`
	PW         string `json:"pw"`
	MN         string `json:"mn"`
	Flag       string `json:"flag"`
	CP         string `json:"cp"`
	LengthMode string `json:"lengthMode"` // dec（默认，长度字段为数据段字节数的十进制写法）/ hex（历史十六进制写法）
}

// Tool 实现 tools.Tool 接口。
type Tool struct{}

// New 创建一个 HJ212 报文工具。
func New() *Tool { return &Tool{} }

// Info 返回工具元信息。
// 分类取「协议调试」（tools.CatProtocol，桌面特有类），Order 10 表示该类内首位。
// 本工具是新增工具模块的元数据样板：新增工具照此填写各字段即可自动进入导航与搜索。
// DocPath 指向仓库内的使用说明文档（相对项目根目录），前端据此显示「使用说明」按钮。
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID, // "hj212"
		Name:        "HJ212 报文工具",
		Description: "报文解析（支持 ASCII / 十六进制互转）、组包、CRC16 计算校验与批量报文对照；长度字段按 4 位十进制口径生成与校验",
		Category:    tools.CatProtocol, // 注册过的分类 key
		Tags:        []string{"hj212", "环保", "协议", "报文", "crc16", "十六进制", "长度字段"},
		Keywords:    []string{"hj212", "环保协议", "报文解析", "报文编码", "十六进制", "ascii", "crc", "MODBUS", "长度字段", "十进制"},
		Icon:        "plug",
		Order:       10,
		Runtime:     tools.RuntimeBackend, // 解析/组包含字节级计算，统一后端
		Stage:       tools.StageStable,
		Version:     "1.2.0",
		DocPath:     "docs/HJ212报文工具使用说明.md",
		Degraded:    "", // 纯本地计算，无联网依赖，无需降级文案
	}
}

// Run 按 action 分发到具体操作。
func (t *Tool) Run(_ context.Context, payload string) (any, error) {
	var p Payload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	switch p.Action {
	case ActionParse:
		return parseFrameEncoded(p.Raw, p.Encoding, false)
	case ActionBuild:
		return BuildFrame(p)
	case ActionCRC:
		return CalcCRC(p.Text)
	case ActionCompare:
		return CompareFrames(p.Raw)
	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}
