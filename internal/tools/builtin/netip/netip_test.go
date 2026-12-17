package netip

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestIPv4ToLong(t *testing.T) {
	cases := []struct {
		input   string
		wantIP  string
		wantVal uint32
		wantHex string
		wantBin string
		wantErr bool
	}{
		{input: "192.168.1.3", wantIP: "192.168.1.3", wantVal: 3232235779, wantHex: "0xC0A80103", wantBin: "11000000.10101000.00000001.00000011"},
		{input: " 10.0.0.1 ", wantIP: "10.0.0.1", wantVal: 167772161, wantHex: "0x0A000001", wantBin: "00001010.00000000.00000000.00000001"},
		{input: "0.0.0.0", wantIP: "0.0.0.0", wantVal: 0, wantHex: "0x00000000", wantBin: "00000000.00000000.00000000.00000000"},
		{input: "255.255.255.255", wantIP: "255.255.255.255", wantVal: 4294967295, wantHex: "0xFFFFFFFF", wantBin: "11111111.11111111.11111111.11111111"},
		{input: "", wantErr: true},
		{input: "192.168.1.256", wantErr: true},
		{input: "192.168.1", wantErr: true},
		{input: "abc", wantErr: true},
		{input: "::1", wantErr: true}, // IPv6 无法转换为 32 位 Long
	}

	for _, tc := range cases {
		got, err := IPv4ToLong(tc.input)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("IPv4ToLong(%q) 期望报错，实际成功", tc.input)
			}
			continue
		}
		if err != nil {
			t.Fatalf("IPv4ToLong(%q) 报错: %v", tc.input, err)
		}
		if got.IPv4 != tc.wantIP || got.Long != tc.wantVal || got.Hex != tc.wantHex || got.Binary != tc.wantBin {
			t.Fatalf("IPv4ToLong(%q) = %+v，与期望不符", tc.input, got)
		}
	}
}

func TestLongToIPv4(t *testing.T) {
	cases := []struct {
		input   string
		wantIP  string
		wantErr bool
	}{
		{input: "3232235779", wantIP: "192.168.1.3"},
		{input: "0", wantIP: "0.0.0.0"},
		{input: "4294967295", wantIP: "255.255.255.255"},
		{input: "0xC0A80103", wantIP: "192.168.1.3"},
		{input: "0xc0a80103", wantIP: "192.168.1.3"},
		{input: "+3232235779", wantIP: "192.168.1.3"},
		{input: "", wantErr: true},
		{input: "0x", wantErr: true},
		{input: "4294967296", wantErr: true}, // 超出 32 位范围
		{input: "-1", wantErr: true},
		{input: "abc", wantErr: true},
	}

	for _, tc := range cases {
		got, err := LongToIPv4(tc.input)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("LongToIPv4(%q) 期望报错，实际成功", tc.input)
			}
			continue
		}
		if err != nil {
			t.Fatalf("LongToIPv4(%q) 报错: %v", tc.input, err)
		}
		if got.IPv4 != tc.wantIP {
			t.Fatalf("LongToIPv4(%q) = %s，期望 %s", tc.input, got.IPv4, tc.wantIP)
		}
		// 往返一致性：转换回来的 IP 再转 Long 应得到同一个值
		back, err := IPv4ToLong(got.IPv4)
		if err != nil || back.Long != got.Long {
			t.Fatalf("Long -> IPv4 -> Long 往返失败：%v / %+v", err, back)
		}
	}
}

func TestIPv4Scope(t *testing.T) {
	cases := []struct {
		ip    string
		scope string
	}{
		{"127.0.0.1", "环回地址"},
		{"0.0.0.0", "未指定地址"},
		{"169.254.10.20", "链路本地地址"},
		{"224.0.0.1", "组播地址"},
		{"10.1.2.3", "私有地址"},
		{"172.16.0.1", "私有地址"},
		{"192.168.1.3", "私有地址"},
		{"8.8.8.8", "公网地址"},
	}

	for _, tc := range cases {
		got, err := IPv4ToLong(tc.ip)
		if err != nil {
			t.Fatalf("IPv4ToLong(%q) 报错: %v", tc.ip, err)
		}
		if got.Scope != tc.scope {
			t.Fatalf("IPv4ToLong(%q).Scope = %q，期望 %q", tc.ip, got.Scope, tc.scope)
		}
	}
}

func TestDecodeConsole(t *testing.T) {
	// GBK(CP936) 编码的「以太网适配器」，该字节序列不是合法 UTF-8，正好用来验证 GBK 解码分支
	gbk := []byte{0xD2, 0xD4, 0xCC, 0xAB, 0xCD, 0xF8, 0xCA, 0xCA, 0xC5, 0xE4, 0xC6, 0xF7}
	if utf8.Valid(gbk) {
		t.Fatal("测试数据前提不成立：该字节序列不应是合法 UTF-8")
	}
	if got := decodeConsole(gbk); got != "以太网适配器" {
		t.Fatalf("decodeConsole(GBK) = %q，期望 %q", got, "以太网适配器")
	}

	// 纯 ASCII / 合法 UTF-8 原样透传
	plain := "Windows IP Configuration\r\n"
	if got := decodeConsole([]byte(plain)); got != plain {
		t.Fatalf("decodeConsole(ASCII) = %q，期望原样返回", got)
	}
	if got := decodeConsole([]byte("以太网适配器")); got != "以太网适配器" {
		t.Fatalf("decodeConsole(UTF-8) = %q，期望原样返回", got)
	}
	if got := decodeConsole(nil); got != "" {
		t.Fatalf("decodeConsole(nil) = %q，期望空字符串", got)
	}
}

func TestNormalizeOutput(t *testing.T) {
	got := normalizeOutput("a\r\nb\rc\n\n")
	if got != "a\nb\nc" {
		t.Fatalf("normalizeOutput = %q", got)
	}
}

func TestSummarizePing(t *testing.T) {
	chinese := CmdResult{
		OK: true,
		Output: "正在 Ping 192.168.1.3 具有 32 字节的数据:\n" +
			"来自 192.168.1.3 的回复: 字节=32 时间<1ms TTL=64\n\n" +
			"192.168.1.3 的 Ping 统计信息:\n" +
			"    数据包: 已发送 = 4，已接收 = 4，丢失 = 0 (0% 丢失)，\n" +
			"往返行程的估计时间(以毫秒为单位):\n" +
			"    最短 = 0ms，最长 = 1ms，平均 = 0ms",
	}
	summary := summarizePing(chinese)
	for _, want := range []string{"发送 4 / 接收 4", "丢失 0（0%）", "最短 0ms", "平均 0ms", "最长 1ms"} {
		if !strings.Contains(summary, want) {
			t.Fatalf("中文 Ping 摘要缺少 %q：%s", want, summary)
		}
	}

	english := CmdResult{
		OK: true,
		Output: "Pinging www.example.com [93.184.216.34] with 32 bytes of data:\n" +
			"Reply from 93.184.216.34: bytes=32 time=12ms TTL=54\n\n" +
			"Packets: Sent = 4, Received = 4, Lost = 0 (0% loss),\n" +
			"Approximate round trip times in milli-seconds:\n" +
			"    Minimum = 10ms, Maximum = 15ms, Average = 12ms",
	}
	summary = summarizePing(english)
	for _, want := range []string{"发送 4 / 接收 4", "最短 10ms", "平均 12ms", "最长 15ms"} {
		if !strings.Contains(summary, want) {
			t.Fatalf("英文 Ping 摘要缺少 %q：%s", want, summary)
		}
	}

	// 解析不到统计信息时回落到命令结论（如超时）
	timeoutResult := CmdResult{OK: false, Message: "命令执行超时（超过 20s），已终止", Output: "正在 Ping ..."}
	if got := summarizePing(timeoutResult); got != timeoutResult.Message {
		t.Fatalf("无统计信息时应回落到命令结论，实际：%q", got)
	}
}

func TestParseReferral(t *testing.T) {
	cases := []struct {
		name     string
		response string
		current  string
		want     string
	}{
		{"IANA refer", "domain: COM\norganisation: VeriSign\nrefer:        whois.verisign-grs.com\n", "whois.iana.org", "whois.verisign-grs.com"},
		{"RIR ReferralServer", "NetRange: 8.0.0.0 - 8.255.255.255\nReferralServer: whois://whois.arin.net\n", "whois.iana.org", "whois.arin.net"},
		{"rwhois 不跟随", "ReferralServer: rwhois://rwhois.demo.com:4321\n", "whois.arin.net", ""},
		{"带端口不跟随", "ReferralServer: whois.example.com:43\n", "whois.arin.net", ""},
		{"自指不跟随", "refer: whois.iana.org\n", "whois.iana.org", ""},
		{"无指向前", "Registrar WHOIS Server: whois.markmonitor.com\nDomain Name: EXAMPLE.COM\n", "whois.verisign-grs.com", ""},
	}

	for _, tc := range cases {
		if got := parseReferral(tc.response, tc.current); got != tc.want {
			t.Fatalf("%s: parseReferral = %q，期望 %q", tc.name, got, tc.want)
		}
	}
}

func TestParseWhoisTarget(t *testing.T) {
	cases := []struct {
		input    string
		wantKind string
		wantErr  bool
	}{
		{input: "EXAMPLE.Com", wantKind: kindDomain},
		{input: "example.com.", wantKind: kindDomain},
		{input: "8.8.8.8", wantKind: kindIP},
		{input: "[2001:4860:4860::8888]", wantKind: kindIP},
		{input: "", wantErr: true},
		{input: "example", wantErr: true},             // 缺顶级域
		{input: "exa mple.com", wantErr: true},        // 含空格
		{input: "example.com\nuser x", wantErr: true}, // 换行注入
		{input: "http://example.com", wantErr: true},  // 含 URL 前缀
	}

	for _, tc := range cases {
		target, kind, err := parseWhoisTarget(tc.input)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("parseWhoisTarget(%q) 期望报错，实际返回 %q", tc.input, target)
			}
			continue
		}
		if err != nil {
			t.Fatalf("parseWhoisTarget(%q) 报错: %v", tc.input, err)
		}
		if kind != tc.wantKind {
			t.Fatalf("parseWhoisTarget(%q) 类型 = %q，期望 %q", tc.input, kind, tc.wantKind)
		}
		if strings.ContainsAny(target, "\r\n \t") {
			t.Fatalf("parseWhoisTarget(%q) 结果含空白字符：%q", tc.input, target)
		}
	}
}

func TestWhoisQueryAndServerPick(t *testing.T) {
	// Verisign 需要 "domain " 前缀，其余服务器使用裸目标
	if got := whoisQuery("whois.verisign-grs.com", "example.com"); got != "domain example.com" {
		t.Fatalf("whoisQuery(verisign) = %q", got)
	}
	if got := whoisQuery("whois.cnnic.cn", "example.cn"); got != "example.cn" {
		t.Fatalf("whoisQuery(cnnic) = %q", got)
	}

	cases := []struct {
		domain string
		want   string
		ok     bool
	}{
		{"example.com", "whois.verisign-grs.com", true},
		{"example.com.cn", "whois.cnnic.cn", true}, // 优先匹配二级域
		{"example.cn", "whois.cnnic.cn", true},
		{"example.unknown-tld", "", false},
	}
	for _, tc := range cases {
		got, ok := whoisServerForDomain(tc.domain)
		if ok != tc.ok || got != tc.want {
			t.Fatalf("whoisServerForDomain(%q) = (%q, %v)，期望 (%q, %v)", tc.domain, got, ok, tc.want, tc.ok)
		}
	}
}

func TestIsValidHostAndNormalizeHost(t *testing.T) {
	valid := []string{"example.com", "www.baidu.com", "a-b.example.com", "example.com.", "localhost"}
	for _, host := range valid {
		if !isValidHost(host) {
			t.Fatalf("isValidHost(%q) 应为 true", host)
		}
	}
	invalid := []string{"", "-example.com", "example-.com", "example..com", "exa mple.com", "example.com\n", strings.Repeat("a", 254)}
	for _, host := range invalid {
		if isValidHost(host) {
			t.Fatalf("isValidHost(%q) 应为 false", host)
		}
	}

	okCases := map[string]string{
		" www.baidu.com ": "www.baidu.com",
		"127.0.0.1":       "127.0.0.1",
		"[::1]":           "::1",
		"fe80::1%以太网":     "fe80::1%以太网",
	}
	for input, want := range okCases {
		got, err := normalizeHost(input)
		if err != nil || got != want {
			t.Fatalf("normalizeHost(%q) = (%q, %v)，期望 %q", input, got, err, want)
		}
	}
	for _, input := range []string{"", "a b", "example.com; rm -rf /", "192.168.1.3 && whoami"} {
		if got, err := normalizeHost(input); err == nil {
			t.Fatalf("normalizeHost(%q) 应报错，实际返回 %q", input, got)
		}
	}
}

// TestListLocalAddrs 只读枚举本机网卡地址，不涉及任何网络请求。
func TestListLocalAddrs(t *testing.T) {
	for _, family := range []string{familyIPv4, familyIPv6} {
		result, err := ListLocalAddrs(family)
		if err != nil {
			t.Fatalf("ListLocalAddrs(%s) 报错: %v", family, err)
		}
		if result.Count != len(result.Items) {
			t.Fatalf("ListLocalAddrs(%s) 计数与明细不一致：%d / %d", family, result.Count, len(result.Items))
		}
		if result.Count > 0 && result.Text == "" {
			t.Fatalf("ListLocalAddrs(%s) 结果文本为空", family)
		}
		if result.CollectedAt == "" {
			t.Fatalf("ListLocalAddrs(%s) 缺少采集时间", family)
		}
		for _, item := range result.Items {
			if item.Family != family {
				t.Fatalf("ListLocalAddrs(%s) 返回了其它协议族条目：%+v", family, item)
			}
			if item.Address == "" || item.Interface == "" {
				t.Fatalf("ListLocalAddrs(%s) 条目缺少地址或网卡名：%+v", family, item)
			}
			if item.Status != "up" && item.Status != "down" {
				t.Fatalf("ListLocalAddrs(%s) 状态取值异常：%+v", family, item)
			}
		}
	}

	if _, err := ListLocalAddrs("IPvX"); err == nil {
		t.Fatal("非法协议族应报错")
	}
}

func TestRunDispatchInvalidAction(t *testing.T) {
	tool := New()
	if _, err := tool.Run(context.Background(), `{"action":"not-exist"}`); err == nil {
		t.Fatal("未知 action 应报错")
	}
	if _, err := tool.Run(context.Background(), `{`); err == nil {
		t.Fatal("非法 JSON 应报错")
	}
	if _, err := runIPConfig(context.Background(), "weird"); err == nil {
		t.Fatal("非法 ipconfig 模式应报错")
	}
}

func TestFormatPublicIPResult(t *testing.T) {
	res := PublicIPResult{
		IP:        "1.2.3.4",
		Location:  "中国 广东省 深圳市",
		ISP:       "中国电信",
		Provider:  "ip-api.com",
		QueryTime: "2026-09-16 09:35:00",
	}
	formatted := formatPublicIPResult(res)
	if !strings.Contains(formatted, "1.2.3.4") || !strings.Contains(formatted, "中国电信") {
		t.Fatalf("formatPublicIPResult 格式化异常: %s", formatted)
	}
}

func TestInfoMetadata(t *testing.T) {
	info := New().Info()
	if info.ID != ToolID {
		t.Fatalf("工具 ID = %q，期望 %q", info.ID, ToolID)
	}
	if info.Category != "network" {
		t.Fatalf("工具分类 = %q，期望 network", info.Category)
	}
	if info.DocPath != "docs/网络IP计算使用说明.md" {
		t.Fatalf("DocPath = %q，期望 docs/网络IP计算使用说明.md", info.DocPath)
	}
	if len(info.Keywords) == 0 && len(info.Tags) == 0 {
		t.Fatal("Keywords 与 Tags 不能同时为空")
	}
}

func TestBuildPingArgs(t *testing.T) {
	if got := strings.Join(buildPingArgs("127.0.0.1", 0), " "); got != "-n 4 127.0.0.1" {
		t.Fatalf("默认发包数参数异常：%q", got)
	}
	if got := strings.Join(buildPingArgs("223.5.5.5", 99), " "); got != "-n 10 223.5.5.5" {
		t.Fatalf("上限截断参数异常：%q", got)
	}
	if got := strings.Join(buildPingArgs("2400:3200::1", 2), " "); got != "-n 2 -6 2400:3200::1" {
		t.Fatalf("IPv6 ping 参数异常：%q", got)
	}
}

func TestPublicIPFetchValidationAndFallback(t *testing.T) {
	origAPI, origInfo, origIPify := ipAPIEndpoint, ipInfoEndpoint, ipifyEndpoint
	defer func() {
		ipAPIEndpoint, ipInfoEndpoint, ipifyEndpoint = origAPI, origInfo, origIPify
	}()

	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer errSrv.Close()

	hugeSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(strings.Repeat("a", maxPublicIPBodyBytes+64)))
	}))
	defer hugeSrv.Close()

	okIPifySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ip":"203.0.113.42"}`))
	}))
	defer okIPifySrv.Close()

	// 非 200 状态码应拒绝（覆盖 ipify 缺失状态码校验的历史问题）
	if _, err := fetchPublicIPJSON(context.Background(), publicIPHTTPClient, errSrv.URL, "test"); err == nil {
		t.Fatal("非 200 状态码应报错")
	}

	// 超大响应体应拦截
	if _, err := fetchPublicIPJSON(context.Background(), publicIPHTTPClient, hugeSrv.URL, "test"); err == nil {
		t.Fatal("超大响应体应报错")
	}

	// 回退链路验证：前两家失败，第三家 ipify 成功返回
	ipAPIEndpoint = errSrv.URL
	ipInfoEndpoint = hugeSrv.URL
	ipifyEndpoint = okIPifySrv.URL

	res, err := GetPublicIP(context.Background())
	if err != nil {
		t.Fatalf("GetPublicIP 回退链路应成功，实际报错：%v", err)
	}
	if res.IP != "203.0.113.42" || res.Provider != "ipify.org" {
		t.Fatalf("GetPublicIP 返回结果不符合预期：%+v", res)
	}

	// 三家均异常时报错
	ipifyEndpoint = errSrv.URL
	if _, err := GetPublicIP(context.Background()); err == nil {
		t.Fatal("全部数据源失败时应报错")
	}
}
