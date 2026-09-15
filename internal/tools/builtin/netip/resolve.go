package netip

import (
	"context"
	"fmt"
	"net"
	"regexp"
	"sort"
	"strings"
	"time"
)

// hostPattern 限定域名 / 主机名的合法字符：字母、数字、连字符与点，
// 且每段不以连字符开头或结尾（用于拒绝含空格、换行等字符的非法输入）。
var hostPattern = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?)*\.?$`)

// resolveTimeout 域名解析的总超时。
const resolveTimeout = 8 * time.Second

// ResolveResult 是「通过域名获取 IP」的结果。
type ResolveResult struct {
	Domain  string   `json:"domain"`  // 查询的域名
	CNAME   string   `json:"cname"`   // 别名记录（无则为空）
	IPv4    []string `json:"ipv4"`    // A 记录
	IPv6    []string `json:"ipv6"`    // AAAA 记录
	Primary string   `json:"primary"` // 首选地址（IPv4 优先），供前端回填 IP 输入框
	Text    string   `json:"text"`    // 预排版文本
	Elapsed int64    `json:"elapsedMs"`
}

// ResolveDomain 通过系统解析器把域名解析为 IP 地址；直接填 IP 时原样返回并标注协议族。
func ResolveDomain(ctx context.Context, input string) (ResolveResult, error) {
	text := strings.TrimSpace(input)
	if text == "" {
		return ResolveResult{}, fmt.Errorf("请先填写域名")
	}

	// 直接填 IP：无需解析，原样回显（方便用它核对 IP 与 Long 互转）
	if ip := net.ParseIP(strings.Trim(text, "[]")); ip != nil {
		return buildIPResult(text, ip), nil
	}

	if !isValidHost(text) {
		return ResolveResult{}, fmt.Errorf("%q 不是合法的域名（仅支持字母、数字、连字符与点）", text)
	}

	lookupCtx, cancel := context.WithTimeout(ctx, resolveTimeout)
	defer cancel()

	startedAt := time.Now()
	resolver := net.DefaultResolver

	ips, err := resolver.LookupIP(lookupCtx, "ip", text)
	if err != nil {
		return ResolveResult{}, fmt.Errorf("解析 %s 失败：%v（请检查网络连通性与 DNS 设置）", text, err)
	}
	elapsed := time.Since(startedAt).Milliseconds()

	result := ResolveResult{Domain: text, IPv4: make([]string, 0, len(ips)), IPv6: make([]string, 0, 4), Elapsed: elapsed}
	if cname, err := resolver.LookupCNAME(lookupCtx, text); err == nil {
		cname = strings.TrimSuffix(cname, ".")
		if !strings.EqualFold(cname, strings.TrimSuffix(text, ".")) {
			result.CNAME = cname
		}
	}

	seen := make(map[string]bool, len(ips))
	for _, ip := range ips {
		key := ip.String()
		if seen[key] {
			continue
		}
		seen[key] = true
		if v4 := ip.To4(); v4 != nil {
			result.IPv4 = append(result.IPv4, v4.String())
		} else {
			result.IPv6 = append(result.IPv6, ip.String())
		}
	}
	sort.Strings(result.IPv4)
	sort.Strings(result.IPv6)

	if len(result.IPv4) > 0 {
		result.Primary = result.IPv4[0]
	} else if len(result.IPv6) > 0 {
		result.Primary = result.IPv6[0]
	} else {
		return ResolveResult{}, fmt.Errorf("域名 %s 未解析到任何 IP 地址", text)
	}

	result.Text = formatResolveResult(result)
	return result, nil
}

// buildIPResult 处理「输入本身就是 IP」的情况。
func buildIPResult(text string, ip net.IP) ResolveResult {
	result := ResolveResult{Domain: text, Primary: ip.String()}
	if v4 := ip.To4(); v4 != nil {
		result.IPv4 = []string{v4.String()}
		scope, _ := ipv4Scope(v4)
		result.Text = fmt.Sprintf("输入已是 IPv4 地址：%s（%s）\n无需域名解析。", v4.String(), scope)
	} else {
		result.IPv6 = []string{ip.String()}
		result.Text = fmt.Sprintf("输入已是 IPv6 地址：%s（%s）\n无需域名解析。", ip.String(), ipv6Scope(ip))
	}
	return result
}

// formatResolveResult 把解析结果排版成多行文本。
func formatResolveResult(result ResolveResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "域名：%s", result.Domain)
	if result.CNAME != "" {
		fmt.Fprintf(&b, "\nCNAME：%s", result.CNAME)
	}
	fmt.Fprintf(&b, "\nIPv4（%d 条）：%s", len(result.IPv4), joinOrDash(result.IPv4))
	fmt.Fprintf(&b, "\nIPv6（%d 条）：%s", len(result.IPv6), joinOrDash(result.IPv6))
	fmt.Fprintf(&b, "\n解析耗时：%d ms（系统默认 DNS 解析器）", result.Elapsed)
	return b.String()
}

// joinOrDash 把地址列表拼成一行；空列表显示为「无记录」。
func joinOrDash(items []string) string {
	if len(items) == 0 {
		return "无记录"
	}
	return strings.Join(items, ", ")
}

// isValidHost 校验域名 / 主机名是否合法（长度不超过 253 字符，且只含合法字符）。
func isValidHost(host string) bool {
	if host == "" || len(host) > 253 {
		return false
	}
	return hostPattern.MatchString(host)
}

// normalizeHost 校验并规范化 ping 使用的目标主机（域名或 IP）。
func normalizeHost(input string) (string, error) {
	text := strings.TrimSpace(input)
	if text == "" {
		return "", fmt.Errorf("请先填写主机（域名或 IP）")
	}

	bare := strings.Trim(text, "[]")
	if ip := net.ParseIP(bare); ip != nil {
		return bare, nil
	}
	// IPv6 链路本地地址可带作用域（如 fe80::1%以太网）
	if idx := strings.Index(text, "%"); idx > 0 {
		if ip := net.ParseIP(text[:idx]); ip != nil {
			return text, nil
		}
	}
	if !isValidHost(text) {
		return "", fmt.Errorf("%q 不是合法的主机名或 IP 地址", input)
	}
	return text, nil
}
