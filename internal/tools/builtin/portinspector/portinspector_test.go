// portinspector_test.go: 端口占用排查单元测试集合
package portinspector

import (
	"context"
	"os"
	"testing"

	"toolbox/internal/tools"
)

func TestPortInspectorInfo(t *testing.T) {
	tool := New()
	info := tool.Info()
	if info.ID != ToolID {
		t.Fatalf("expected ID %s, got %s", ToolID, info.ID)
	}
	if info.Category != tools.CatNetwork {
		t.Fatalf("expected category network, got %s", info.Category)
	}
	if info.DocPath == "" {
		t.Fatalf("DocPath should not be empty")
	}
}

func TestExtractPort(t *testing.T) {
	cases := []struct {
		addr string
		port int
	}{
		{"0.0.0.0:80", 80},
		{"127.0.0.1:8080", 8080},
		{"[::]:443", 443},
		{"[::1]:3306", 3306},
		{"invalid", 0},
		{"192.168.1.1:", 0},
	}

	for _, c := range cases {
		p := extractPort(c.addr)
		if p != c.port {
			t.Errorf("extractPort(%q) = %d, expected %d", c.addr, p, c.port)
		}
	}
}

func TestParseNetstatOutput(t *testing.T) {
	mockNetstat := `
  协议  本地地址          外部地址        状态           PID
  TCP    0.0.0.0:80             0.0.0.0:0              LISTENING       1000
  TCP    127.0.0.1:8080         0.0.0.0:0              LISTENING       2000
  TCP    192.168.1.5:54321      1.2.3.4:443            ESTABLISHED     3000
  UDP    0.0.0.0:5353           *:*                                    4000
`
	procMap := map[int]string{
		1000: "nginx.exe",
		2000: "node.exe",
		3000: "chrome.exe",
		4000: "dns.exe",
	}

	items := parseNetstatOutput(mockNetstat, procMap)
	if len(items) != 4 {
		t.Fatalf("expected 4 items, got %d", len(items))
	}

	if items[0].LocalPort != 80 || items[0].ProcessName != "nginx.exe" || items[0].State != "LISTENING" {
		t.Errorf("item 0 mismatch: %+v", items[0])
	}
	if items[1].LocalPort != 8080 || items[1].ProcessName != "node.exe" {
		t.Errorf("item 1 mismatch: %+v", items[1])
	}
	if items[2].State != "ESTABLISHED" || items[2].PID != 3000 {
		t.Errorf("item 2 mismatch: %+v", items[2])
	}
	if items[3].Protocol != "UDP" || items[3].State != "-" {
		t.Errorf("item 3 mismatch: %+v", items[3])
	}
}

func TestSystemPIDKillProtection(t *testing.T) {
	// PID <= 4 must be blocked
	_, err := killProcess(0)
	if err == nil {
		t.Errorf("expected error when killing PID 0, got nil")
	}
	_, err = killProcess(4)
	if err == nil {
		t.Errorf("expected error when killing PID 4, got nil")
	}
}

func TestParseNetstatOutputWindowsServer(t *testing.T) {
	mockServerOutput := `
  活动连接

  协议  本地地址          外部地址        状态           分流状态        PID
  TCP    0.0.0.0:80             0.0.0.0:0              LISTENING       InHost          1001
  TCP    [::]:443               [::]:0                 LISTENING       InHost          1002
  TCP    192.168.1.10:8080      10.0.0.1:54321         ESTABLISHED     Offload         2002
  UDP    0.0.0.0:123            *:*                                    InHost          3003
  UDP    [::]:5353              *:*                                                    4004
`
	procMap := map[int]string{
		1001: "w3wp.exe",
		1002: "nginx.exe",
		2002: "sqlservr.exe",
		3003: "w32time.dll",
		4004: "dns.exe",
	}

	items := parseNetstatOutput(mockServerOutput, procMap)
	if len(items) != 5 {
		t.Fatalf("expected 5 items from Windows Server output, got %d", len(items))
	}

	// Verify PID parsed correctly from the last column even with Offload column present
	if items[0].PID != 1001 || items[0].LocalPort != 80 || items[0].ProcessName != "w3wp.exe" {
		t.Errorf("item 0 mismatch: %+v", items[0])
	}
	if items[1].PID != 1002 || items[1].LocalPort != 443 || items[1].ProcessName != "nginx.exe" {
		t.Errorf("item 1 mismatch: %+v", items[1])
	}
	if items[2].PID != 2002 || items[2].LocalPort != 8080 || items[2].State != "ESTABLISHED" {
		t.Errorf("item 2 mismatch: %+v", items[2])
	}
	if items[3].Protocol != "UDP" || items[3].PID != 3003 || items[3].LocalPort != 123 {
		t.Errorf("item 3 mismatch: %+v", items[3])
	}
	if items[4].Protocol != "UDP" || items[4].PID != 4004 || items[4].LocalPort != 5353 {
		t.Errorf("item 4 mismatch: %+v", items[4])
	}
}

func TestToolRunListPorts(t *testing.T) {
	tool := New()
	ctx := context.Background()
	payload := `{"action":"list-ports","protocol":"all","keyword":""}`
	res, err := tool.Run(ctx, payload)
	if err != nil {
		t.Fatalf("tool.Run failed: %v", err)
	}

	listRes, ok := res.(*ListResult)
	if !ok {
		t.Fatalf("expected *ListResult, got %T", res)
	}

	// Local machine should have some ports open
	if listRes.Total < 0 {
		t.Errorf("unexpected negative total")
	}
}

func TestValidateBrowserURL(t *testing.T) {
	validCases := []struct {
		raw  string
		want string
	}{
		{"localhost:8080", "http://localhost:8080"},
		{"https://127.0.0.1:443", "https://127.0.0.1:443"},
		{"http://[::1]:5173/path", "http://[::1]:5173/path"},
	}
	for _, tc := range validCases {
		got, err := validateBrowserURL(tc.raw)
		if err != nil || got != tc.want {
			t.Errorf("validateBrowserURL(%q) = (%q, %v), want (%q, nil)", tc.raw, got, err, tc.want)
		}
	}

	invalidCases := []string{
		"",
		"javascript:alert(1)",
		"file:///C:/Windows/System32/calc.exe",
		"http://localhost:8080&calc.exe",
		"http://localhost:8080 | whoami",
		"http://",
	}
	for _, raw := range invalidCases {
		if got, err := validateBrowserURL(raw); err == nil {
			t.Errorf("validateBrowserURL(%q) expected error, got %q", raw, got)
		}
	}
}

func TestKillSelfPIDBlocked(t *testing.T) {
	if _, err := killProcess(os.Getpid()); err == nil {
		t.Errorf("expected error when killing current process PID %d", os.Getpid())
	}
}

func TestParseNetstatOutputLinuxPIDProgram(t *testing.T) {
	mockLinux := `
Active Internet connections (only servers)
Proto Recv-Q Send-Q Local Address           Foreign Address         State       PID/Program name
tcp        0      0 0.0.0.0:80              0.0.0.0:*               LISTEN      1234/nginx
tcp        0      0 127.0.0.1:6379          0.0.0.0:*               LISTEN      -
`
	items := parseNetstatOutput(mockLinux, map[int]string{})
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].PID != 1234 || items[0].ProcessName != "nginx" || items[0].State != "LISTENING" || items[0].IsSystem {
		t.Errorf("linux item 0 mismatch: %+v", items[0])
	}
	if items[1].PID != -1 || items[1].ProcessName != "-" || items[1].IsSystem {
		t.Errorf("linux item 1 (restricted pid) mismatch: %+v", items[1])
	}
}

func TestFilteredEmptyItemsNonNil(t *testing.T) {
	res, err := listPorts(context.Background(), Payload{
		Action:  ActionListPorts,
		Keyword: "__nonexistent_port_keyword_99999__",
	})
	if err != nil {
		t.Fatalf("listPorts error: %v", err)
	}
	if res.Items == nil {
		t.Fatalf("expected non-nil empty slice for filtered Items")
	}
}

func TestParseLsofOutputDarwin(t *testing.T) {
	mockLsof := `p123
cGoogle Chrome
f10
PTCP
n*:8080
TST=LISTEN
f11
PTCP
n127.0.0.1:5173->127.0.0.1:54321
TST=ESTABLISHED
p456
cnode
f8
PUDP
n*:5353
`
	items := parseLsofOutput(mockLsof, map[int]string{})
	if len(items) != 3 {
		t.Fatalf("expected 3 lsof items, got %d (%+v)", len(items), items)
	}
	if items[0].PID != 123 || items[0].ProcessName != "Google Chrome" || items[0].LocalPort != 8080 || items[0].State != "LISTENING" {
		t.Errorf("lsof item 0 mismatch: %+v", items[0])
	}
	if items[1].ForeignAddr != "127.0.0.1:54321" || items[1].State != "ESTABLISHED" {
		t.Errorf("lsof item 1 mismatch: %+v", items[1])
	}
	if items[2].Protocol != "UDP" || items[2].LocalPort != 5353 || items[2].ProcessName != "node" {
		t.Errorf("lsof item 2 mismatch: %+v", items[2])
	}
}
