// Package lanipscan 自动化单元测试：验证网卡发现、前缀解析、CSV 导出与扫描调度
package lanipscan

import (
	"context"
	"encoding/json"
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
