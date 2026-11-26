// Package lanipscan 自动化单元测试：验证网卡发现、前缀解析、CSV 导出与扫描调度
package lanipscan

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestToolInfo(t *testing.T) {
	tool := New()
	info := tool.Info()

	if info.ID != ToolID {
		t.Errorf("expected ID %s, got %s", ToolID, info.ID)
	}
	if info.Category == "" {
		t.Errorf("expected non-empty category")
	}
}

func TestExtractIPPrefix(t *testing.T) {
	tests := []struct {
		ip     string
		prefix string
	}{
		{"192.168.11.100", "192.168.11"},
		{"10.0.0.1", "10.0.0"},
		{"172.16.5.254", "172.16.5"},
		{"invalid", "invalid"},
	}

	for _, tt := range tests {
		got := extractIPPrefix(tt.ip)
		if got != tt.prefix {
			t.Errorf("extractIPPrefix(%q) = %q; want %q", tt.ip, got, tt.prefix)
		}
	}
}

func TestExportCSV(t *testing.T) {
	items := []HostResult{
		{Host: 1, IP: "192.168.11.1", Status: "online", RTTMs: 2, MAC: "00:11:22:33:44:55"},
		{Host: 2, IP: "192.168.11.2", Status: "offline", RTTMs: -1, MAC: ""},
	}

	csv, err := ExportCSV("192.168.11", items)
	if err != nil {
		t.Fatalf("ExportCSV failed: %v", err)
	}

	if csv == "" {
		t.Errorf("expected non-empty CSV string")
	}
}

func TestGetInterfaces(t *testing.T) {
	tool := New()
	payload := `{"action":"get-interfaces"}`
	res, err := tool.Run(context.Background(), payload)
	if err != nil {
		t.Fatalf("Run(get-interfaces) failed: %v", err)
	}

	data, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("Marshal result failed: %v", err)
	}

	var ifaces []NetworkInterface
	if err := json.Unmarshal(data, &ifaces); err != nil {
		t.Fatalf("Unmarshal interfaces failed: %v", err)
	}
}

func TestSendARPWithSrcIP(t *testing.T) {
	mac1, ok1, rtt1 := sendARPWin("192.168.11.1")
	t.Logf("SendARP 192.168.11.1 -> ok: %v, mac: %s, rtt: %dms", ok1, mac1, rtt1)
}

func TestParsePortList(t *testing.T) {
	ports := parsePortList("80, 443, 8080-8081; 22")
	if len(ports) < 3 {
		t.Errorf("expected at least 3 ports parsed, got %d", len(ports))
	}
}

func TestBuildToolCommandArgsValidation(t *testing.T) {
	// 非法 IP 与命令注入应被严格拦截
	for _, badIP := range []string{"", "192.168.1.1 & calc", "127.0.0.1'; whoami;'", "evil.com/path", "192.168.1.999"} {
		if _, err := buildToolCommandArgs("ping", badIP); err == nil {
			t.Fatalf("buildToolCommandArgs(ping, %q) 应报错", badIP)
		}
		if _, err := buildToolCommandArgs("portscan", badIP); err == nil {
			t.Fatalf("buildToolCommandArgs(portscan, %q) 应报错", badIP)
		}
	}

	// netstat 允许空 targetIP，且所有命令均使用 start "" 避免标题解析错误
	args, err := buildToolCommandArgs("netstat", "")
	if err != nil {
		t.Fatalf("netstat 不应要求 targetIP：%v", err)
	}
	if len(args) < 3 || args[1] != "start" || args[2] != "" {
		t.Fatalf("netstat 命令参数异常：%v", args)
	}

	args, err = buildToolCommandArgs("ping", " 192.168.1.10 ")
	if err != nil || args[len(args)-1] != "192.168.1.10" {
		t.Fatalf("ping 命令参数异常：%v / %v", args, err)
	}
}

func TestValidateSubnetPrefix(t *testing.T) {
	if got, err := validateSubnetPrefix(" 192.168.11. "); err != nil || got != "192.168.11" {
		t.Fatalf("validateSubnetPrefix 返回异常：%q / %v", got, err)
	}
	for _, bad := range []string{"", "192.168", "192.168.1.1", "192.168.999", "192.168.abc", "192.168..1"} {
		if got, err := validateSubnetPrefix(bad); err == nil {
			t.Fatalf("validateSubnetPrefix(%q) 应报错，实际 %q", bad, got)
		}
	}
}

func TestExportCSVFormulaAndEscaping(t *testing.T) {
	items := []HostResult{
		{Host: 1, IP: "192.168.1.1", Status: "online", RTTMs: 2, MAC: "00:11:22:33:44:55", Hostname: `=CMD("calc"),test`},
		{Host: 2, IP: "192.168.1.2", Status: "offline", RTTMs: -1, MAC: "", Hostname: `host "alpha"`},
	}
	csv, err := ExportCSV("192.168.1", items)
	if err != nil {
		t.Fatalf("ExportCSV failed: %v", err)
	}
	if !strings.Contains(csv, "主机名") {
		t.Fatalf("CSV 表头缺少主机名列：%s", csv)
	}
	if !strings.Contains(csv, `"'=CMD(""calc""),test"`) {
		t.Fatalf("CSV 未正确中和公式并转义逗号/引号：%s", csv)
	}
	if !strings.Contains(csv, `"host ""alpha"""`) {
		t.Fatalf("CSV 未正确转义双引号：%s", csv)
	}
}

func TestCIDRHostIPs(t *testing.T) {
	ips28, err := cidrHostIPs(192, 168, 1, 5, 28)
	if err != nil || len(ips28) != 14 || ips28[0] != "192.168.1.1" || ips28[13] != "192.168.1.14" {
		t.Fatalf("/28 主机范围不符合预期：len=%d ips=%v err=%v", len(ips28), ips28, err)
	}
	ips32, err := cidrHostIPs(10, 0, 0, 5, 32)
	if err != nil || len(ips32) != 1 || ips32[0] != "10.0.0.5" {
		t.Fatalf("/32 主机范围不符合预期：%v / %v", ips32, err)
	}
	if _, err := cidrHostIPs(10, 0, 0, 0, 16); err == nil {
		t.Fatal("超范围 /16 CIDR 应被拒绝")
	}
}

func TestLanIPScanCloseStopsManagers(t *testing.T) {
	tool := New()
	globalScanner.mu.Lock()
	globalScanner.scanning = true
	globalScanner.mu.Unlock()
	globalPortScanner.mu.Lock()
	globalPortScanner.scanning = true
	globalPortScanner.mu.Unlock()

	if err := tool.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}

	prog, _ := globalScanner.GetProgress()
	portProg, _ := globalPortScanner.GetPortProgress()
	if prog.Scanning || portProg.Scanning {
		t.Fatalf("expected both scanners stopped after Close, got ip=%v port=%v", prog.Scanning, portProg.Scanning)
	}
}
