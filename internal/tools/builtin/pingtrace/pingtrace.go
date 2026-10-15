// Package pingtrace 提供「Ping 与路由追踪 (MTR)」工具模块：
//
//   - 实时连续图形化 Ping，记录时延、抖动、丢包率并绘制动态 RTT 曲线；
//   - 支持 ICMP Ping（原生 Win32 IcmpSendEcho 免管理员权限）与 TCP Ping（指定端口探测，防禁 ping）；
//   - WinMTR 风格路由链路跳点排查（Traceroute），逐跳分析丢包率与往返时延。
package pingtrace

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"toolbox/internal/tools"
)

const ToolID = "ping-trace"

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "Ping 与路由追踪",
		Description: "图形化实时连续 Ping 延迟波动监测，支持 ICMP/TCP 探测与 WinMTR 风格路由逐跳链路诊断",
		Category:    tools.CatNetwork,
		Tags:        []string{"ping", "traceroute", "mtr", "网络诊断", "延时", "丢包", "路由"},
		Keywords: []string{
			"ping", "traceroute", "mtr", "tracert", "网络延时", "路由追踪", "网络测试", "丢包率", "icmp", "tcp-ping",
		},
		Icon:     "activity",
		Order:    25,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/Ping与路由追踪使用说明.md",
		Degraded: "需要网络连接探测目标主机与中间路由",
	}
}

// Run 执行具体的 Ping / Traceroute 命令分发
func (t *Tool) Run(ctx context.Context, payloadJSON string) (any, error) {
	_ = ctx
	var req Payload
	if err := json.Unmarshal([]byte(payloadJSON), &req); err != nil {
		return nil, fmt.Errorf("解析请求参数失败: %w", err)
	}

	req.Host = strings.TrimSpace(req.Host)
	if req.Host == "" {
		return nil, fmt.Errorf("请输入有效的目标主机名或 IP 地址")
	}

	// 统一去除非法前缀如 http://, https://
	cleanHost := req.Host
	if strings.Contains(cleanHost, "://") {
		parts := strings.SplitN(cleanHost, "://", 2)
		if len(parts) > 1 {
			cleanHost = parts[1]
		}
	}
	if slashIdx := strings.Index(cleanHost, "/"); slashIdx != -1 {
		cleanHost = cleanHost[:slashIdx]
	}
	// 如果带有端口且不是纯 IPv6，分离主机名
	if colonIdx := strings.LastIndex(cleanHost, ":"); colonIdx != -1 && !strings.Contains(cleanHost, "]") {
		if p, err := strconv.Atoi(cleanHost[colonIdx+1:]); err == nil && req.Port == 0 {
			req.Port = p
		}
		cleanHost = cleanHost[:colonIdx]
	}
	req.Host = cleanHost

	if req.TimeoutMs <= 0 {
		req.TimeoutMs = 1200
	}
	if req.PacketSize <= 0 {
		req.PacketSize = 32
	}
	if req.PacketSize > 1472 {
		req.PacketSize = 1472
	}

	switch req.Action {
	case ActionPingOnce:
		return t.handlePingOnce(req)
	case ActionTraceHop:
		return t.handleTraceHop(req)
	case ActionTraceFull:
		return t.handleTraceFull(req)
	default:
		return nil, fmt.Errorf("不支持的 action: %s", req.Action)
	}
}
