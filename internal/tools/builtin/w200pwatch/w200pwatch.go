// w200pwatch.go: 欧孚 W200P 腕表协议工具核心入口与 Action 路由调度器
package w200pwatch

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
		Name:        "欧孚 W200P 腕表协议",
		Description: "欧孚 W200P LoRaWAN 智能腕表协议解析与报文构建：支持电量、报警、SOS、GPS/蓝牙定位、健康体征、时间校准、文字下发与参数配置全指令编解码",
		Category:    tools.CatProtocol,
		Tags:        []string{"腕表", "w200p", "lorawan", "协议解析", "报文构建", "欧孚", "定位", "健康"},
		Keywords: []string{
			"欧孚", "w200p", "腕表", "手环", "lorawan", "协议", "报文解析", "报文构建",
			"sos", "定位", "gps", "蓝牙定位", "健康", "心率", "血压", "体温", "计步", "跌落报警",
		},
		Icon:     "plug",
		Order:    20,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/欧孚W200P手表调试使用说明.md",
		Degraded: "纯算法报文编解码，离线完全正常使用",
	}
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	_ = ctx
	var p Payload
	if payload != "" {
		if err := json.Unmarshal([]byte(payload), &p); err != nil {
			return nil, fmt.Errorf("参数解析失败: %w", err)
		}
	}

	if p.Action == ActionBuild {
		return buildPacket(&p.Build)
	}

	return parsePackets(p.Hex)
}
