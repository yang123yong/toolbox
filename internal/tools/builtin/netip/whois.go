package netip

import (
	"context"
	"fmt"
	"io"
	"net"
	"regexp"
	"strings"
	"time"
)

// WHOIS 协议固定使用 TCP 43；服务器地址只来自内置表或 IANA 的 refer 指向，
// 不接受用户自定义服务器与端口，因此本工具不会被当作任意端口探测工具使用。
const whoisServerPort = "43"

const (
	// ianaWhoisServer 是 IANA 的 WHOIS 服务器，可按域名 / IP 指向对应的权威 WHOIS。
	ianaWhoisServer = "whois.iana.org"
	// maxWhoisHops 限制 refer 跟随层数，避免异常数据导致反复跳转。
	maxWhoisHops = 3
	// maxWhoisBytes 单次查询最多读取的响应字节数。
	maxWhoisBytes = 256 * 1024
	// maxWhoisDisplay 单次展示的字符上限，超出部分截断并提示。
	maxWhoisDisplay = 40000
	// whoisTimeout 整个 WHOIS 查询（含跳转）的总超时。
	whoisTimeout = 25 * time.Second
	// whoisDialTimeout 单次连接 WHOIS 服务器的超时。
	whoisDialTimeout = 8 * time.Second
)

// 查询目标类型。
const (
	kindDomain = "域名"
	kindIP     = "IP"
)

// whoisReferPattern 匹配响应中的服务器指向字段（IANA 用 refer，RIR 用 ReferralServer）。
var whoisReferPattern = regexp.MustCompile(`(?im)^\s*(refer|referralserver|whois)\s*:\s*(\S+)`)

// knownWhoisServers 是常用顶级域的内置 WHOIS 服务器，命中后直接查询、省去一次 IANA 跳转；
// 未命中时统一回落到 IANA 的 refer 链路。
// 注意：Verisign 的 .com / .net 要求查询串带 "domain " 前缀，见 whoisQuery。
var knownWhoisServers = map[string]string{
	"com":    "whois.verisign-grs.com",
	"net":    "whois.verisign-grs.com",
	"org":    "whois.pir.org",
	"cn":     "whois.cnnic.cn",
	"com.cn": "whois.cnnic.cn",
	"net.cn": "whois.cnnic.cn",
	"io":     "whois.nic.io",
	"ai":     "whois.nic.ai",
	"me":     "whois.nic.me",
	"cc":     "ccwhois.verisign-grs.com",
	"tv":     "tvwhois.verisign-grs.com",
	"us":     "whois.nic.us",
	"eu":     "whois.eu",
	"dev":    "whois.nic.google",
	"app":    "whois.nic.google",
	"xyz":    "whois.nic.xyz",
}

// WhoisHop 记录一次 WHOIS 跳转（服务器 + 实际查询串）。
type WhoisHop struct {
	Server string `json:"server"`
	Query  string `json:"query"`
}

// WhoisResult 是 WHOIS 查询结果。
type WhoisResult struct {
	Target  string     `json:"target"`  // 规范化后的查询目标
	Kind    string     `json:"kind"`    // 域名 / IP
	Servers []WhoisHop `json:"servers"` // 跳转链路
	Output  string     `json:"output"`  // 各服务器返回内容（按跳转顺序拼接）
	OK      bool       `json:"ok"`      // 是否取得有效返回
	Message string     `json:"message"` // 结论性提示
}

// LookupWhois 查询域名或 IP 的 WHOIS 信息，自动跟随 IANA 指向的权威服务器。
func LookupWhois(ctx context.Context, input string) (WhoisResult, error) {
	target, kind, err := parseWhoisTarget(input)
	if err != nil {
		return WhoisResult{}, err
	}

	queryCtx, cancel := context.WithTimeout(ctx, whoisTimeout)
	defer cancel()

	result := WhoisResult{Target: target, Kind: kind}

	queue := make([]string, 0, 2)
	if kind == kindDomain {
		if server, ok := whoisServerForDomain(target); ok {
			queue = append(queue, server)
		}
	}
	if len(queue) == 0 {
		queue = append(queue, ianaWhoisServer)
	}

	visited := make(map[string]bool, maxWhoisHops+1)
	for len(queue) > 0 && len(result.Servers) < maxWhoisHops+1 {
		server := queue[0]
		queue = queue[1:]
		if server == "" || visited[server] {
			continue
		}
		visited[server] = true

		query := whoisQuery(server, target)
		response, err := queryWhoisServer(queryCtx, server, query)
		result.Servers = append(result.Servers, WhoisHop{Server: server, Query: query})

		if err != nil {
			if len(result.Servers) == 1 {
				return WhoisResult{}, fmt.Errorf("连接 WHOIS 服务器 %s 失败：%v（请确认网络可用且未被限制 TCP 43 端口）", server, err)
			}
			result.Message = fmt.Sprintf("跳转到 %s 失败：%v", server, err)
			break
		}

		if strings.TrimSpace(response) != "" {
			result.Output = appendWhoisSection(result.Output, server, response)
			result.OK = true
		}
		if refer := parseReferral(response, server); refer != "" && len(result.Servers) <= maxWhoisHops {
			queue = append(queue, refer)
		}
	}

	if !result.OK {
		result.Message = fmt.Sprintf("WHOIS 服务器 %s 未返回有效内容", result.Servers[len(result.Servers)-1].Server)
		return result, nil
	}

	if result.Message == "" {
		chain := make([]string, 0, len(result.Servers))
		for _, hop := range result.Servers {
			chain = append(chain, hop.Server)
		}
		result.Message = fmt.Sprintf("查询链路：%s（共 %d 台服务器）", strings.Join(chain, " → "), len(chain))
	}
	return result, nil
}

// whoisServerForDomain 按内置表选择顶级域对应的 WHOIS 服务器。
func whoisServerForDomain(domain string) (string, bool) {
	labels := strings.Split(domain, ".")
	for i := 0; i < len(labels) && i < 2; i++ {
		// 先匹配二级域（如 com.cn），再匹配顶级域（如 cn）
		suffix := strings.Join(labels[i:], ".")
		if server, ok := knownWhoisServers[suffix]; ok {
			return server, true
		}
	}
	return "", false
}

// whoisQuery 按服务器约定拼查询串：Verisign（.com / .net）要求 "domain " 前缀，其余用裸目标。
func whoisQuery(server, target string) string {
	if strings.Contains(strings.ToLower(server), "verisign") {
		return "domain " + target
	}
	return target
}

// parseWhoisTarget 校验 WHOIS 查询目标：必须是域名、IPv4 或 IPv6。
// 严格拒绝空格、换行等字符，避免向 WHOIS 协议注入额外指令。
func parseWhoisTarget(input string) (string, string, error) {
	text := strings.TrimSpace(input)
	if text == "" {
		return "", "", fmt.Errorf("请先填写要查询的域名或 IP")
	}
	text = strings.TrimSuffix(text, ".")

	if ip := net.ParseIP(strings.Trim(text, "[]")); ip != nil {
		return ip.String(), kindIP, nil
	}
	if !isValidHost(text) {
		return "", "", fmt.Errorf("%q 不是合法的域名或 IP（WHOIS 查询不接受空格、换行等字符）", input)
	}
	if !strings.Contains(text, ".") {
		return "", "", fmt.Errorf("%q 缺少顶级域（如 example.com）", text)
	}
	return strings.ToLower(text), kindDomain, nil
}

// parseReferral 从响应中提取下一跳 WHOIS 服务器。
// 只接受 whois://host 或裸主机名；rwhois（另一套协议、另一个端口）与带端口 / 路径的地址一律忽略。
func parseReferral(response, current string) string {
	match := whoisReferPattern.FindStringSubmatch(response)
	if match == nil {
		return ""
	}

	raw := strings.TrimSpace(match[2])
	raw = strings.TrimSuffix(raw, "/")

	lower := strings.ToLower(raw)
	switch {
	case strings.HasPrefix(lower, "whois://"):
		raw = raw[len("whois://"):]
	case strings.Contains(lower, "://"):
		return "" // rwhois 等其他协议不跟随
	}
	raw = strings.TrimSuffix(strings.TrimSuffix(raw, "/"), ".")

	if raw == "" || strings.Contains(raw, ":") || strings.Contains(raw, "/") {
		return "" // 含端口或路径，不跟随
	}
	if !isValidHost(raw) || strings.EqualFold(raw, current) {
		return ""
	}
	return raw
}

// queryWhoisServer 连接指定 WHOIS 服务器并读取响应。
func queryWhoisServer(ctx context.Context, server, query string) (string, error) {
	dialer := net.Dialer{Timeout: whoisDialTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(server, whoisServerPort))
	if err != nil {
		return "", err
	}
	defer conn.Close()

	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(whoisDialTimeout)
	}
	_ = conn.SetDeadline(deadline)

	if _, err := conn.Write([]byte(query + "\r\n")); err != nil {
		return "", err
	}

	raw, err := io.ReadAll(io.LimitReader(conn, maxWhoisBytes))
	if err != nil && len(raw) == 0 {
		return "", err
	}
	return normalizeOutput(decodeConsole(raw)), nil
}

// appendWhoisSection 把一台服务器的返回内容追加到总输出中，并做长度截断。
func appendWhoisSection(current, server, response string) string {
	section := fmt.Sprintf("===== %s =====\n%s", server, response)
	if current != "" {
		current += "\n\n"
	}
	current += section

	if len(current) > maxWhoisDisplay {
		return current[:maxWhoisDisplay] + "\n\n……（返回内容过长，已截断）"
	}
	return current
}
