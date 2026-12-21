package netip

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestConvertEdgeCases(t *testing.T) {
	if _, err := IPv4ToLong("   "); err == nil {
		t.Fatal("空 IPv4 应报错")
	}
	if _, err := IPv4ToLong("not-an-ip"); err == nil {
		t.Fatal("非法 IPv4 应报错")
	}
	if _, err := IPv4ToLong("::1"); err == nil || !strings.Contains(err.Error(), "IPv6") {
		t.Fatalf("IPv6 输入应提示无法转换，实际: %v", err)
	}

	res, err := IPv4ToLong(" 10.0.0.1 ")
	if err != nil {
		t.Fatalf("IPv4ToLong 失败: %v", err)
	}
	if res.IPv4 != "10.0.0.1" || res.Long != 167772161 || res.Hex != "0x0A000001" {
		t.Fatalf("IPv4ToLong 结果异常: %+v", res)
	}
	if res.Binary != "00001010.00000000.00000000.00000001" || res.Scope != "私有地址" {
		t.Fatalf("IPv4ToLong 二进制或地址类型异常: %+v", res)
	}

	back, err := LongToIPv4("0x0A000001")
	if err != nil {
		t.Fatalf("LongToIPv4 失败: %v", err)
	}
	if back.IPv4 != "10.0.0.1" || back.Long != 167772161 {
		t.Fatalf("LongToIPv4 结果异常: %+v", back)
	}
	plus, err := LongToIPv4("+42")
	if err != nil || plus.IPv4 != "0.0.0.42" {
		t.Fatalf("LongToIPv4 正号解析异常: %+v err=%v", plus, err)
	}
	if v, err := ParseLong("0xFFFFFFFF"); err != nil || v != 4294967295 {
		t.Fatalf("ParseLong 最大十六进制异常: v=%d err=%v", v, err)
	}

	for _, bad := range []string{"", "   ", "0x", "0X", "abc", "-1", "4294967296", "0xGG"} {
		if _, err := ParseLong(bad); err == nil {
			t.Errorf("ParseLong(%q) 应报错", bad)
		}
	}

	scopeCases := []struct {
		ip   string
		want string
	}{
		{"127.0.0.1", "环回地址"},
		{"0.0.0.0", "未指定地址"},
		{"169.254.1.1", "链路本地地址"},
		{"224.0.0.1", "组播地址"},
		{"10.1.2.3", "私有地址"},
		{"172.20.1.1", "私有地址"},
		{"192.168.0.1", "私有地址"},
		{"172.32.1.1", "公网地址"},
		{"8.8.8.8", "公网地址"},
	}
	for _, tc := range scopeCases {
		got, _ := ipv4Scope(net.ParseIP(tc.ip))
		if got != tc.want {
			t.Errorf("ipv4Scope(%s) = %q，期望 %q", tc.ip, got, tc.want)
		}
	}
	if isPrivateIPv4(net.ParseIP("::1")) {
		t.Fatal("IPv6 不应判定为私有 IPv4")
	}
}

func TestIPv6ScopeAndLocalFormat(t *testing.T) {
	if !isUniqueLocalIPv6(net.ParseIP("fc00::1")) || !isUniqueLocalIPv6(net.ParseIP("fd12::1")) {
		t.Fatal("fc00::/7 应判定为唯一本地地址")
	}
	if isUniqueLocalIPv6(net.ParseIP("fe80::1")) || isUniqueLocalIPv6(net.ParseIP("10.0.0.1")) {
		t.Fatal("非 ULA 地址不应判定为唯一本地地址")
	}

	scopeCases := []struct {
		ip   string
		want string
	}{
		{"::1", "环回地址"},
		{"fe80::1", "链路本地地址"},
		{"ff02::1", "组播地址"},
		{"fc00::1", "唯一本地地址（ULA）"},
		{"2001:4860:4860::8888", "全局地址"},
		{"::", "未分类"},
	}
	for _, tc := range scopeCases {
		if got := ipv6Scope(net.ParseIP(tc.ip)); got != tc.want {
			t.Errorf("ipv6Scope(%s) = %q，期望 %q", tc.ip, got, tc.want)
		}
	}

	if got := formatLocalList(familyIPv4, nil, "2026-01-01 00:00:00"); got != "未发现 IPv4 地址" {
		t.Fatalf("空列表格式化异常: %q", got)
	}
	items := []LocalAddr{{Address: "192.168.1.2"}, {Address: "10.0.0.2"}}
	if got := formatLocalList(familyIPv4, items, "2026-01-01 00:00:00"); got != "192.168.1.2\n10.0.0.2" {
		t.Fatalf("列表格式化异常: %q", got)
	}
}

func TestResolveHelpersAndErrors(t *testing.T) {
	ctx := context.Background()
	if _, err := ResolveDomain(ctx, "   "); err == nil {
		t.Fatal("空域名应报错")
	}
	if _, err := ResolveDomain(ctx, "bad host!"); err == nil {
		t.Fatal("非法域名应报错")
	}

	v4Res, err := ResolveDomain(ctx, "192.168.1.3")
	if err != nil {
		t.Fatalf("IP 字面量解析失败: %v", err)
	}
	if len(v4Res.IPv4) != 1 || v4Res.IPv4[0] != "192.168.1.3" || v4Res.Primary != "192.168.1.3" {
		t.Fatalf("IPv4 字面量结果异常: %+v", v4Res)
	}
	if !strings.Contains(v4Res.Text, "IPv4") || !strings.Contains(v4Res.Text, "私有地址") {
		t.Fatalf("IPv4 字面量文本异常: %s", v4Res.Text)
	}

	v6Res, err := ResolveDomain(ctx, "[::1]")
	if err != nil {
		t.Fatalf("IPv6 字面量解析失败: %v", err)
	}
	if len(v6Res.IPv6) != 1 || v6Res.IPv6[0] != "::1" || v6Res.Primary != "::1" {
		t.Fatalf("IPv6 字面量结果异常: %+v", v6Res)
	}
	if !strings.Contains(v6Res.Text, "IPv6") || !strings.Contains(v6Res.Text, "环回地址") {
		t.Fatalf("IPv6 字面量文本异常: %s", v6Res.Text)
	}

	formatted := formatResolveResult(ResolveResult{
		Domain:  "example.com",
		CNAME:   "alias.example.com",
		IPv4:    []string{"1.1.1.1", "2.2.2.2"},
		IPv6:    nil,
		Elapsed: 12,
	})
	if !strings.Contains(formatted, "CNAME：alias.example.com") || !strings.Contains(formatted, "IPv4（2 条）：1.1.1.1, 2.2.2.2") ||
		!strings.Contains(formatted, "IPv6（0 条）：无记录") || !strings.Contains(formatted, "12 ms") {
		t.Fatalf("formatResolveResult 输出异常:\n%s", formatted)
	}
	if joinOrDash(nil) != "无记录" || joinOrDash([]string{"a", "b"}) != "a, b" {
		t.Fatal("joinOrDash 异常")
	}

	// 本机 localhost 解析（不依赖外网）
	if localRes, err := ResolveDomain(ctx, "localhost"); err == nil {
		if localRes.Primary == "" || len(localRes.IPv4)+len(localRes.IPv6) == 0 {
			t.Fatalf("localhost 解析结果异常: %+v", localRes)
		}
	} else {
		t.Logf("跳过 localhost 解析校验: %v", err)
	}
}

func TestRunDispatchAndExecHelpers(t *testing.T) {
	tool := New()
	ctx := context.Background()

	if res, err := tool.Run(ctx, `{"action":"ipv4-to-long","ipv4":"192.168.1.3"}`); err != nil {
		t.Fatalf("ipv4-to-long 失败: %v", err)
	} else if cr := res.(ConvertResult); cr.Long != 3232235779 {
		t.Fatalf("ipv4-to-long 结果异常: %+v", cr)
	}
	if res, err := tool.Run(ctx, `{"action":"long-to-ipv4","long":"3232235779"}`); err != nil {
		t.Fatalf("long-to-ipv4 失败: %v", err)
	} else if cr := res.(ConvertResult); cr.IPv4 != "192.168.1.3" {
		t.Fatalf("long-to-ipv4 结果异常: %+v", cr)
	}
	if res, err := tool.Run(ctx, `{"action":"local-ipv4"}`); err != nil {
		t.Fatalf("local-ipv4 失败: %v", err)
	} else if lr := res.(LocalListResult); lr.Family != familyIPv4 {
		t.Fatalf("local-ipv4 结果异常: %+v", lr)
	}
	if res, err := tool.Run(ctx, `{"action":"local-ipv6"}`); err != nil {
		t.Fatalf("local-ipv6 失败: %v", err)
	} else if lr := res.(LocalListResult); lr.Family != familyIPv6 {
		t.Fatalf("local-ipv6 结果异常: %+v", lr)
	}
	if res, err := tool.Run(ctx, `{"action":"resolve","domain":"10.0.0.1"}`); err != nil {
		t.Fatalf("resolve IP 字面量失败: %v", err)
	} else if rr := res.(ResolveResult); rr.Primary != "10.0.0.1" {
		t.Fatalf("resolve 结果异常: %+v", rr)
	}
	if _, err := tool.Run(ctx, `{"action":"ping","host":"bad host!"}`); err == nil {
		t.Fatal("非法 ping 主机应报错")
	}
	if _, err := tool.Run(ctx, `{"action":"ipconfig","mode":"weird"}`); err == nil {
		t.Fatal("非法 ipconfig 模式应报错")
	}
	if _, err := tool.Run(ctx, `{"action":"whois","target":""}`); err == nil {
		t.Fatal("空 whois 目标应报错")
	}

	// 已取消的上下文下执行本地命令应快速失败且不报错（仅覆盖命令构造与结果组装路径）
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	flush := runFlushDNS(canceled)
	if flush.Command != "ipconfig /flushdns" || flush.OK || flush.Message == "" {
		t.Fatalf("runFlushDNS 异常: %+v", flush)
	}
	basic, err := runIPConfig(canceled, "")
	if err != nil || basic.Command != "ipconfig" {
		t.Fatalf("runIPConfig basic 异常: %+v err=%v", basic, err)
	}
	all, err := runIPConfig(canceled, ipconfigModeAll)
	if err != nil || all.Command != "ipconfig /all" {
		t.Fatalf("runIPConfig all 异常: %+v err=%v", all, err)
	}

	pingRes, err := runPing(canceled, "127.0.0.1", 1)
	if err != nil || !strings.Contains(pingRes.Command, "ping -n 1 127.0.0.1") || pingRes.Summary == "" {
		t.Fatalf("runPing IPv4 异常: %+v err=%v", pingRes, err)
	}
	pingV6, err := runPing(canceled, "2400:3200::1", 0)
	if err != nil || !strings.Contains(pingV6.Command, "-6") {
		t.Fatalf("runPing IPv6 异常: %+v err=%v", pingV6, err)
	}
	if _, err := runPing(canceled, "bad host!", 1); err == nil {
		t.Fatal("非法 ping 主机应报错")
	}

	// 极短超时覆盖超时文案分支
	timeoutRes := execLocal(context.Background(), time.Nanosecond, "ping", "127.0.0.1")
	if timeoutRes.OK || !strings.Contains(timeoutRes.Message, "超时") {
		t.Fatalf("execLocal 超时结果异常: %+v", timeoutRes)
	}
}

func TestQueryPublicIPProviders(t *testing.T) {
	origAPI, origInfo, origIPify := ipAPIEndpoint, ipInfoEndpoint, ipifyEndpoint
	defer func() {
		ipAPIEndpoint, ipInfoEndpoint, ipifyEndpoint = origAPI, origInfo, origIPify
	}()

	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"success","query":"1.2.3.4","country":"中国","regionName":"广东","city":"深圳","isp":"电信","as":"AS4134"}`))
	}))
	defer apiSrv.Close()
	apiFailSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"fail","query":""}`))
	}))
	defer apiFailSrv.Close()
	apiSparseSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"success","query":"9.9.9.9"}`))
	}))
	defer apiSparseSrv.Close()

	infoSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ip":"5.6.7.8","city":"Tokyo","region":"Kanto","country":"JP","org":"Example Org"}`))
	}))
	defer infoSrv.Close()
	infoEmptySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ip":""}`))
	}))
	defer infoEmptySrv.Close()
	badJSONSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not-json`))
	}))
	defer badJSONSrv.Close()

	ctx := context.Background()

	ipAPIEndpoint = apiSrv.URL
	res, err := queryIPAPI(ctx)
	if err != nil {
		t.Fatalf("queryIPAPI 失败: %v", err)
	}
	if res.IP != "1.2.3.4" || res.Location != "中国 广东 深圳" || res.ISP != "电信 (AS4134)" || res.Provider != "ip-api.com" {
		t.Fatalf("queryIPAPI 结果异常: %+v", res)
	}
	if !strings.Contains(res.Text, "1.2.3.4") {
		t.Fatalf("queryIPAPI 文本异常: %s", res.Text)
	}

	ipAPIEndpoint = apiSparseSrv.URL
	sparse, err := queryIPAPI(ctx)
	if err != nil {
		t.Fatalf("queryIPAPI 稀疏响应失败: %v", err)
	}
	if sparse.Location != "未知" || sparse.ISP != "未知" {
		t.Fatalf("queryIPAPI 稀疏响应回退异常: %+v", sparse)
	}

	ipAPIEndpoint = apiFailSrv.URL
	if _, err := queryIPAPI(ctx); err == nil {
		t.Fatal("queryIPAPI 失败状态应报错")
	}
	ipAPIEndpoint = badJSONSrv.URL
	if _, err := queryIPAPI(ctx); err == nil {
		t.Fatal("queryIPAPI 非法 JSON 应报错")
	}

	ipInfoEndpoint = infoSrv.URL
	infoRes, err := queryIPInfo(ctx)
	if err != nil {
		t.Fatalf("queryIPInfo 失败: %v", err)
	}
	if infoRes.IP != "5.6.7.8" || infoRes.Location != "JP Kanto Tokyo" || infoRes.ISP != "Example Org" || infoRes.Provider != "ipinfo.io" {
		t.Fatalf("queryIPInfo 结果异常: %+v", infoRes)
	}
	ipInfoEndpoint = infoEmptySrv.URL
	if _, err := queryIPInfo(ctx); err == nil {
		t.Fatal("queryIPInfo 空 IP 应报错")
	}
	ipInfoEndpoint = badJSONSrv.URL
	if _, err := queryIPInfo(ctx); err == nil {
		t.Fatal("queryIPInfo 非法 JSON 应报错")
	}

	ipifyEndpoint = badJSONSrv.URL
	if _, err := queryIPify(ctx); err == nil {
		t.Fatal("queryIPify 非法 JSON 应报错")
	}
	ipifyEndpoint = infoEmptySrv.URL
	if _, err := queryIPify(ctx); err == nil {
		t.Fatal("queryIPify 空 IP 应报错")
	}
}
