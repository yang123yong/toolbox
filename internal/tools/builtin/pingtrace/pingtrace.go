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
	"net"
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
		Order:    60,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/Ping与路由追踪使用说明.md",
		Degraded: "需要网络连接探测目标主机与中间路由",
	}
}

func sanitizeHostAndPort(rawHost string, existingPort int) (string, int, error) {
	clean := strings.TrimSpace(rawHost)
	if clean == "" {
		return "", existingPort, fmt.Errorf("请输入有效的目标主机名或 IP 地址")
	}

	if idx := strings.Index(clean, "://"); idx != -1 {
		clean = clean[idx+3:]
	}
	if cut := strings.IndexAny(clean, "/?#"); cut != -1 {
		clean = clean[:cut]
	}
	clean = strings.TrimSpace(clean)
	if clean == "" {
		return "", existingPort, fmt.Errorf("请输入有效的目标主机名或 IP 地址")
	}

	if strings.ContainsAny(clean, " \t\r\n\\;&|`$<>\"'") {
		return "", existingPort, fmt.Errorf("目标主机包含非法字符：%q", rawHost)
	}
	// 防止以 '-' 开头的主机被系统 ping / traceroute 当作命令行选项（如 -t 会持续 ping 不退出）
	if strings.HasPrefix(clean, "-") {
		return "", existingPort, fmt.Errorf("目标主机不能以 '-' 开头：%q", rawHost)
	}

	port := existingPort
	// 若不是裸 IP（如 IPv6 字面量 2001:db8::1），尝试按 host:port 或 [ipv6]:port 拆出端口
	if net.ParseIP(clean) == nil {
		if strings.HasPrefix(clean, "[") && strings.HasSuffix(clean, "]") {
			clean = strings.TrimSuffix(strings.TrimPrefix(clean, "["), "]")
		} else if h, pStr, splitErr := net.SplitHostPort(clean); splitErr == nil {
			p, convErr := strconv.Atoi(pStr)
			if convErr != nil || p < 1 || p > 65535 {
				return "", existingPort, fmt.Errorf("目标端口号无效：%q（须为 1-65535）", pStr)
			}
			clean = h
			if port == 0 {
				port = p
			}
		}
	}

	if clean == "" || strings.ContainsAny(clean, "[] \t\r\n") {
		return "", existingPort, fmt.Errorf("请输入有效的目标主机名或 IP 地址")
	}
	if port < 0 || port > 65535 {
		return "", existingPort, fmt.Errorf("TCP 端口必须在 1-65535 之间")
	}
	return clean, port, nil
}

// Run 执行具体的 Ping / Traceroute 命令分发
func (t *Tool) Run(ctx context.Context, payloadJSON string) (any, error) {
	_ = ctx
	var req Payload
	if err := json.Unmarshal([]byte(payloadJSON), &req); err != nil {
		return nil, fmt.Errorf("解析请求参数失败: %w", err)
	}

	cleanHost, port, err := sanitizeHostAndPort(req.Host, req.Port)
	if err != nil {
		return nil, err
	}
	req.Host = cleanHost
	req.Port = port

	if req.TimeoutMs <= 0 {
		req.TimeoutMs = 1200
	} else if req.TimeoutMs < 100 {
		req.TimeoutMs = 100
	} else if req.TimeoutMs > 30000 {
		req.TimeoutMs = 30000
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
