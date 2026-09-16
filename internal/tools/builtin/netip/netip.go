// Package netip 提供「网络 / IP」工具模块，覆盖本机网络诊断与 IP 地址处理：
//
//   - ipconfig 刷新（基础 / all，只读读取本机网络配置）
//   - IPv4 与 Long（32 位无符号整数）互转
//   - Ping 连通性测试
//   - 刷新 DNS 解析缓存（ipconfig /flushdns）
//   - 获取本机 IPv4 / IPv6 地址列表
//   - 通过域名获取 IP（系统解析器）
//   - WHOIS 查询（TCP 43，自动跟随 IANA 指向的权威服务器）
//
// 安全约定（本包内所有系统命令与网络请求一律遵守）：
//  1. 只执行写死在代码里的命令与固定参数（ipconfig / ping），用户输入仅作为独立参数传入，
//     绝不拼接 shell 命令行，从根上杜绝命令注入与通配符展开；
//  2. 不使用管道、重定向，也不做任何文件删除 / 覆盖动作；
//  3. 所有外部命令与网络请求都带超时，避免界面长时间无响应；
//  4. 全流程唯一的写操作是「刷新 DNS 解析缓存」（ipconfig /flushdns），由用户点击按钮显式触发，
//     仅清空本机缓存且系统会自动重建，不改动任何网络配置；
//  5. WHOIS 服务器只来自内置表或 IANA 的 refer 指向、端口固定 43，不接受用户自定义服务器与端口。
package netip

import (
	"context"
	"encoding/json"
	"fmt"

	"toolbox/internal/tools"
)

// 工具支持的操作类型（与前端 payload.action 一一对应）。
const (
	ActionIPConfig  = "ipconfig"     // 读取本机网络配置（basic / all）
	ActionMyIP      = "my-ip"        // 查询我的公网 IP
	ActionPublicIP  = "public-ip"    // 别名兼容：查询公网 IP
	ActionIPToLong  = "ipv4-to-long" // IPv4 -> Long
	ActionLongToIP  = "long-to-ipv4" // Long -> IPv4
	ActionPing      = "ping"         // Ping 连通性测试
	ActionFlushDNS  = "flushdns"     // 刷新 DNS 解析缓存
	ActionLocalIPv4 = "local-ipv4"   // 获取本机 IPv4 列表
	ActionLocalIPv6 = "local-ipv6"   // 获取本机 IPv6 列表
	ActionResolve   = "resolve"      // 通过域名获取 IP
	ActionWhois     = "whois"        // WHOIS 查询
)

// ToolID 是该工具在注册中心中的唯一标识，前端映射表须保持一致。
const ToolID = "net-ip"

// Payload 是前端传入的参数（整体为 JSON 字符串），不同操作按需取用其中字段。
type Payload struct {
	Action string `json:"action"` // 见上方 ActionXxx 常量

	Mode   string `json:"mode"`   // ipconfig 使用：basic（默认）/ all
	IPv4   string `json:"ipv4"`   // ipv4-to-long 使用：点分十进制 IPv4
	Long   string `json:"long"`   // long-to-ipv4 使用：十进制或 0x 前缀十六进制
	Host   string `json:"host"`   // ping 使用：域名或 IP
	Count  int    `json:"count"`  // ping 使用：发包数量，默认 4，上限 10
	Domain string `json:"domain"` // resolve 使用：域名（也兼容直接填 IP）
	Target string `json:"target"` // whois 使用：域名或 IP
}

// Tool 实现 tools.Tool 接口。
type Tool struct{}

// New 创建一个「网络 / IP」工具。
func New() *Tool { return &Tool{} }

// Info 返回工具元信息。
// 分类取「网络工具」（tools.CatNetwork），Order 10 表示该类内首位；本工具不附带使用说明文档。
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID, // "net-ip"
		Name:        "网络 / IP",
		Description: "本机网络诊断与 IP 工具：ipconfig 刷新、查询我的公网 IP、IPv4 与 Long 互转、Ping、刷新 DNS 缓存、本机 IPv4/IPv6 列表、域名解析、WHOIS 查询",
		Category:    tools.CatNetwork, // 注册过的分类 key
		Tags:        []string{"网络", "ip", "ipconfig", "公网ip", "我的ip", "ping", "dns", "whois", "ipv4", "ipv6"},
		Keywords: []string{
			"ipconfig", "ip", "ipv4", "ipv6", "long", "ip转long", "long转ip", "整数转ip",
			"ping", "连通性", "dns", "刷新dns缓存", "flushdns", "域名解析", "nslookup",
			"whois", "本机ip", "本机地址", "公网ip", "外网ip", "我的ip", "网卡", "网络诊断", "子网掩码", "适配器",
		},
		Icon:     "globe",
		Order:    10,
		Runtime:  tools.RuntimeBackend, // 需要执行系统命令与网络请求，统一后端
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "", // 本工具不附带使用说明文档，工具页自动隐藏「使用说明」按钮
		Degraded: "查询公网 IP、域名解析与 WHOIS 需要联网；离线时仅 ipconfig、IP 互转、本机 IP 列表可用",
	}
}

// Run 按 action 分发到具体操作。
func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	switch p.Action {
	case ActionIPConfig:
		return runIPConfig(ctx, p.Mode)
	case ActionMyIP, ActionPublicIP:
		return GetPublicIP(ctx)
	case ActionIPToLong:
		return IPv4ToLong(p.IPv4)
	case ActionLongToIP:
		return LongToIPv4(p.Long)
	case ActionPing:
		return runPing(ctx, p.Host, p.Count)
	case ActionFlushDNS:
		return runFlushDNS(ctx), nil
	case ActionLocalIPv4:
		return ListLocalAddrs(familyIPv4)
	case ActionLocalIPv6:
		return ListLocalAddrs(familyIPv6)
	case ActionResolve:
		return ResolveDomain(ctx, p.Domain)
	case ActionWhois:
		return LookupWhois(ctx, p.Target)
	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}
