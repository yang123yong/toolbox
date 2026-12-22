// modbusdebugger.go: Modbus 报文助手核心入口与 Action 路由调度器
package modbusdebugger

import (
	"context"
	"encoding/json"
	"fmt"
	"toolbox/internal/tools"
)

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "Modbus 报文助手",
		Description: "Modbus RTU / TCP 报文智能解析与 CRC16 校验，支持寄存器数值换算（int16/uint16/float32）及指令一键生成",
		Category:    tools.CatProtocol,
		Tags:        []string{"modbus", "rtu", "tcp", "crc16", "工控", "寄存器", "功能码", "485"},
		Keywords: []string{
			"modbus", "modbus-rtu", "modbus-tcp", "crc16", "保持寄存器",
			"输入寄存器", "线圈", "03", "04", "06", "10", "485", "工控",
		},
		Icon:     "cpu",
		Order:    20,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/Modbus报文工具使用说明.md",
		Degraded: "本工具纯本地离线计算，无需连接外网",
	}
}

func (t *Tool) Run(ctx context.Context, payloadJSON string) (any, error) {
	_ = ctx
	var payload Payload
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		return nil, fmt.Errorf("参数格式错误: %w", err)
	}

	switch payload.Action {
	case ActionParse:
		return parseFrame(payload)
	case ActionBuild:
		return buildFrame(payload)
	case ActionCRC:
		return calculateCRC(payload.RawHex)
	default:
		return nil, fmt.Errorf("未知操作: %s", payload.Action)
	}
}
