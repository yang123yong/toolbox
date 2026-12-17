// Package lanipscan 提供局域网 IP 扫描与端口快速探测工具模块：
//
//   - 基于 Windows 原生 SendARP 极速硬件连通性探测，全网段 254 主机毫秒级并发扫描与实时网格渲染；
//   - 支持本地网络接口识别、网段智能提取、CSV 数据导出与系统诊断命令调起；
//   - 支持单 IP 范围、单 IP 列表、网段列表与 CIDR 多模式高并发端口探测。
package lanipscan

import (
	"context"
	"encoding/json"
	"fmt"
	"toolbox/internal/tools"
)

const ToolID = "lan-ip-scan"

// Tool 实现 tools.Tool 接口
type Tool struct{}

func New() *Tool {
	return &Tool{}
}

// Close 在应用退出时停止后台局域网 IP 扫描与端口探测任务。
func (t *Tool) Close() error {
	globalScanner.StopScan()
	globalPortScanner.StopPortScan()
	return nil
}

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "局域网 IP 扫描",
		Description: "采用 SendARP 极速硬件连通性探测，全网段 254 主机毫秒级并发扫描与实时网格渲染",
		Category:    tools.CatNetwork,
		Tags:        []string{"网络", "ip", "扫描", "局域网", "ping", "arp", "网卡"},
		Keywords: []string{
			"lan", "ipscan", "局域网", "ip扫描", "网段", "主机扫描", "ping", "arp", "网卡",
		},
		Icon:     "globe",
		Order:    15,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.2.0",
		DocPath:  "docs/局域网设备扫描使用说明.md",
		Degraded: "",
	}
}

// Run 执行具体操作分发
func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	_ = ctx
	var p Payload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	switch p.Action {
	case ActionGetInterfaces:
		return GetLocalInterfaces()
	case ActionStartScan:
		return globalScanner.StartScan(p.Prefix, p.TimeoutMs, p.IntervalMs, p.Continuous)
	case ActionGetProgress:
		return globalScanner.GetProgress()
	case ActionStopScan:
		globalScanner.StopScan()
		return map[string]string{"status": "stopped"}, nil
	case ActionExport:
		return ExportCSV(p.Prefix, p.Items)
	case ActionExecCmd:
		return ExecuteToolCommand(p.CmdType, p.TargetIP)
	case ActionPortScan:
		return globalPortScanner.StartPortScan(p)
	case ActionGetPortProgress:
		return globalPortScanner.GetPortProgress()
	case ActionStopPortScan:
		globalPortScanner.StopPortScan()
		return map[string]string{"status": "stopped"}, nil
	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}
