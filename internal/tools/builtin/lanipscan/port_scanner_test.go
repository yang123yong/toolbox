package lanipscan

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

func TestValidateTargetHost(t *testing.T) {
	if host, err := validateTargetHost("  "); err != nil || host != "127.0.0.1" {
		t.Fatalf("空目标应回退 127.0.0.1：(%q, %v)", host, err)
	}
	if host, err := validateTargetHost(" 192.168.1.20 "); err != nil || host != "192.168.1.20" {
		t.Fatalf("合法目标解析异常：(%q, %v)", host, err)
	}
	for _, bad := range []string{"192.168.1.1 /x", "192.168.1.1\tx", "a\\b", "192.168.1.1\nx"} {
		if _, err := validateTargetHost(bad); err == nil {
			t.Fatalf("validateTargetHost(%q) 应报错", bad)
		}
	}
}

func TestBuildPortScanTasksModes(t *testing.T) {
	// single-range：起止端口反转时自动交换，非法端口回退默认值
	tasks, err := buildPortScanTasks(Payload{
		Mode:      "single-range",
		TargetIP:  "127.0.0.1",
		StartPort: 82,
		EndPort:   80,
	})
	if err != nil || len(tasks) != 3 {
		t.Fatalf("single-range 反转端口解析异常：len=%d err=%v", len(tasks), err)
	}
	if tasks[0].port != 80 || tasks[2].port != 82 || tasks[0].ip != "127.0.0.1" {
		t.Fatalf("single-range 任务内容异常：%+v", tasks)
	}
	tasks, err = buildPortScanTasks(Payload{Mode: "single-range", TargetIP: "127.0.0.1", StartPort: 0, EndPort: 2})
	if err != nil || len(tasks) != 2 || tasks[0].port != 1 || tasks[1].port != 2 {
		t.Fatalf("single-range 默认起始端口异常：%+v / %v", tasks, err)
	}
	if _, err := buildPortScanTasks(Payload{Mode: "single-range", TargetIP: "127.0.0.1 /x", StartPort: 1, EndPort: 2}); err == nil {
		t.Fatal("single-range 非法目标应报错")
	}

	// single-list：默认目标为空时回退 127.0.0.1，端口列表支持逗号/空格/分号/连字符
	tasks, err = buildPortScanTasks(Payload{Mode: "single-list", TargetIP: " ", PortListStr: "80,443,8080-8081;22"})
	if err != nil || len(tasks) != 5 {
		t.Fatalf("single-list 任务数异常：len=%d err=%v", len(tasks), err)
	}
	if tasks[0].ip != "127.0.0.1" || tasks[0].port != 80 || tasks[4].port != 22 {
		t.Fatalf("single-list 任务内容异常：%+v", tasks)
	}
	if _, err := buildPortScanTasks(Payload{Mode: "single-list", TargetIP: "bad/host", PortListStr: "80"}); err == nil {
		t.Fatal("single-list 非法目标应报错")
	}

	// subnet-list：默认网段与主机范围、默认端口
	tasks, err = buildPortScanTasks(Payload{Mode: "subnet-list", Subnet: "192.168.1.", StartHost: 1, EndHost: 2, PortListStr: "80,443"})
	if err != nil || len(tasks) != 4 {
		t.Fatalf("subnet-list 任务数异常：len=%d err=%v", len(tasks), err)
	}
	if tasks[0].ip != "192.168.1.1" || tasks[0].port != 80 || tasks[3].ip != "192.168.1.2" || tasks[3].port != 443 {
		t.Fatalf("subnet-list 任务内容异常：%+v", tasks)
	}
	tasks, err = buildPortScanTasks(Payload{Mode: "subnet-list", Subnet: "", StartHost: 3, EndHost: 0, PortListStr: ""})
	if err != nil || len(tasks) != 252*8 {
		t.Fatalf("subnet-list 默认值异常：len=%d err=%v", len(tasks), err)
	}
	if _, err := buildPortScanTasks(Payload{Mode: "subnet-list", Subnet: "192.168", StartHost: 1, EndHost: 2, PortListStr: "80"}); err == nil {
		t.Fatal("subnet-list 非法网段应报错")
	}
	portTokens := make([]string, 0, 260)
	for i := 1; i <= 260; i++ {
		portTokens = append(portTokens, fmt.Sprintf("%d", i))
	}
	if _, err := buildPortScanTasks(Payload{Mode: "subnet-list", Subnet: "192.168.1", StartHost: 1, EndHost: 254, PortListStr: strings.Join(portTokens, ",")}); err == nil {
		t.Fatal("subnet-list 超出任务上限应报错")
	}

	// cidr：/30 两台主机
	tasks, err = buildPortScanTasks(Payload{Mode: "cidr", IP1: 192, IP2: 168, IP3: 1, IP4: 0, CIDR: 30, PortListStr: "80"})
	if err != nil || len(tasks) != 2 || tasks[0].ip != "192.168.1.1" || tasks[1].ip != "192.168.1.2" {
		t.Fatalf("cidr 任务内容异常：%+v / %v", tasks, err)
	}
	if _, err := buildPortScanTasks(Payload{Mode: "cidr", IP1: 192, IP2: 999, IP3: 1, IP4: 0, CIDR: 30, PortListStr: "80"}); err == nil {
		t.Fatal("cidr 非法 IP 段应报错")
	}
	if _, err := buildPortScanTasks(Payload{Mode: "cidr", IP1: 10, IP2: 0, IP3: 0, IP4: 0, CIDR: 16, PortListStr: "80"}); err == nil {
		t.Fatal("cidr 主机数过多应报错")
	}

	// 未知模式回退单目标扫描
	tasks, err = buildPortScanTasks(Payload{Mode: "unknown", TargetIP: "", PortListStr: "80"})
	if err != nil || len(tasks) != 1 || tasks[0].ip != "127.0.0.1" || tasks[0].port != 80 {
		t.Fatalf("未知模式回退异常：%+v / %v", tasks, err)
	}
}

func TestParsePortListEdgeCases(t *testing.T) {
	defaults := parsePortList("")
	if len(defaults) != 8 || defaults[0] != 80 || defaults[7] != 8443 {
		t.Fatalf("空端口列表应返回默认端口：%v", defaults)
	}
	ports := parsePortList("0, 65536, abc, 22, 8080")
	if len(ports) != 2 || ports[0] != 22 || ports[1] != 8080 {
		t.Fatalf("非法端口应被过滤：%v", ports)
	}
}

func TestPortScanManagerLocalScan(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("启动本地监听失败: %v", err)
	}
	defer ln.Close()
	openPort := ln.Addr().(*net.TCPAddr).Port

	closedLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("启动临时监听失败: %v", err)
	}
	closedPort := closedLn.Addr().(*net.TCPAddr).Port
	_ = closedLn.Close()

	pm := &PortScanManager{}
	if _, err := pm.StartPortScan(Payload{Mode: "single-list", TargetIP: "127.0.0.1 bad", PortListStr: "80"}); err == nil {
		t.Fatal("非法目标应拒绝启动端口扫描")
	}

	if _, err := pm.StartPortScan(Payload{
		Mode:        "single-list",
		TargetIP:    "127.0.0.1",
		PortListStr: fmt.Sprintf("%d,%d", openPort, closedPort),
		TimeoutMs:   300,
	}); err != nil {
		t.Fatalf("StartPortScan 失败: %v", err)
	}

	var progress *PortScanProgress
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		progress, err = pm.GetPortProgress()
		if err != nil {
			t.Fatalf("GetPortProgress 失败: %v", err)
		}
		if !progress.Scanning && progress.ScannedCount >= 2 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if progress == nil || progress.Scanning {
		t.Fatalf("端口扫描未在预期时间内完成: %+v", progress)
	}
	if progress.TotalPorts != 2 || progress.ScannedCount != 2 || progress.OpenCount != 1 {
		t.Fatalf("端口扫描统计异常: %+v", progress)
	}
	if len(progress.OpenResults) != 1 || progress.OpenResults[0].Port != openPort || !progress.OpenResults[0].Open {
		t.Fatalf("开放端口结果异常: %+v", progress.OpenResults)
	}
	if len(progress.Logs) < 2 || !strings.Contains(strings.Join(progress.Logs, "\n"), "扫描完成") {
		t.Fatalf("端口扫描日志异常: %v", progress.Logs)
	}

	pm.StopPortScan()
	after, _ := pm.GetPortProgress()
	if after.Scanning {
		t.Fatal("StopPortScan 后 scanning 应为 false")
	}
}

func TestScannerManagerStateAndProgress(t *testing.T) {
	sm := &ScannerManager{}
	if _, err := sm.StartScan("not-a-prefix", 100, 1000, false); err == nil {
		t.Fatal("非法网段前缀应拒绝启动扫描")
	}

	sm.mu.Lock()
	sm.prefix = "10.0.0"
	sm.scannedCount = 1
	sm.totalOnline = 1
	sm.items = []HostResult{{Host: 1, IP: "10.0.0.1", Status: "online"}}
	sm.mu.Unlock()

	progress, err := sm.GetProgress()
	if err != nil {
		t.Fatalf("GetProgress 失败: %v", err)
	}
	if progress.Prefix != "10.0.0" || progress.ScannedCount != 1 || progress.TotalOnline != 1 || len(progress.Items) != 1 {
		t.Fatalf("GetProgress 结果异常: %+v", progress)
	}
	progress.Items[0].Status = "mutated"
	again, _ := sm.GetProgress()
	if again.Items[0].Status != "online" {
		t.Fatal("GetProgress 应返回 items 副本，避免外部修改污染内部状态")
	}

	cancelled := false
	sm.mu.Lock()
	sm.cancelFunc = func() { cancelled = true }
	sm.scanning = true
	sm.mu.Unlock()
	sm.StopScan()
	if !cancelled || sm.scanning {
		t.Fatalf("StopScan 应取消任务并复位 scanning：cancelled=%v scanning=%v", cancelled, sm.scanning)
	}
	sm.StopScan()
}

func TestVirtualInterfaceAndCSVCell(t *testing.T) {
	for _, name := range []string{"VMware Network Adapter VMnet8", "vEthernet (WSL)", "docker0", "Tailscale"} {
		if !isVirtualInterfaceName(name) {
			t.Fatalf("应识别为虚拟网卡：%q", name)
		}
	}
	for _, name := range []string{"Ethernet", "Wi-Fi", "en0", "eth0"} {
		if isVirtualInterfaceName(name) {
			t.Fatalf("不应识别为虚拟网卡：%q", name)
		}
	}

	cases := []struct{ in, want string }{
		{"=1+1", "'=1+1"},
		{"@SUM(A1)", "'@SUM(A1)"},
		{"-", "-"},
		{"a,b", `"a,b"`},
		{`a"b`, `"a""b"`},
		{"plain", "plain"},
	}
	for _, c := range cases {
		if got := csvCell(c.in); got != c.want {
			t.Fatalf("csvCell(%q) = %q，期望 %q", c.in, got, c.want)
		}
	}
}

func TestToolRunDispatch(t *testing.T) {
	tool := New()
	ctx := context.Background()

	if _, err := tool.Run(ctx, "{bad"); err == nil {
		t.Fatal("非法 JSON 应报错")
	}
	if _, err := tool.Run(ctx, `{"action":"not-exist"}`); err == nil {
		t.Fatal("未知 action 应报错")
	}

	res, err := tool.Run(ctx, `{"action":"get-progress"}`)
	if err != nil {
		t.Fatalf("get-progress 失败: %v", err)
	}
	if _, ok := res.(*ProgressResult); !ok {
		t.Fatalf("get-progress 返回类型异常: %T", res)
	}
	res, err = tool.Run(ctx, `{"action":"get-port-progress"}`)
	if err != nil {
		t.Fatalf("get-port-progress 失败: %v", err)
	}
	if _, ok := res.(*PortScanProgress); !ok {
		t.Fatalf("get-port-progress 返回类型异常: %T", res)
	}
	for _, action := range []string{"stop-scan", "stop-port-scan"} {
		res, err = tool.Run(ctx, fmt.Sprintf(`{"action":%q}`, action))
		if err != nil {
			t.Fatalf("%s 失败: %v", action, err)
		}
		if m, ok := res.(map[string]string); !ok || m["status"] != "stopped" {
			t.Fatalf("%s 返回异常: %#v", action, res)
		}
	}

	res, err = tool.Run(ctx, `{"action":"export","prefix":"192.168.1","items":[{"host":1,"ip":"192.168.1.1","status":"online","rttMs":3}]}`)
	if err != nil {
		t.Fatalf("export 失败: %v", err)
	}
	csvText, ok := res.(string)
	if !ok || !strings.Contains(csvText, "192.168.1.1") {
		t.Fatalf("export 返回异常: %#v", res)
	}

	if _, err := tool.Run(ctx, `{"action":"port-scan","mode":"single-list","targetIp":"bad/host","portListStr":"80"}`); err == nil {
		t.Fatal("port-scan 非法目标应报错")
	}
	if _, err := tool.Run(ctx, `{"action":"exec-cmd","cmdType":"unknown","targetIp":"127.0.0.1"}`); err == nil {
		t.Fatal("exec-cmd 未知命令类型应报错")
	}
	if _, err := tool.Run(ctx, `{"action":"exec-cmd","cmdType":"ping","targetIp":"127.0.0.1;calc"}`); err == nil {
		t.Fatal("exec-cmd 非法 IP 应报错")
	}

	data, err := json.Marshal(tool.Info())
	if err != nil || !strings.Contains(string(data), ToolID) {
		t.Fatalf("ToolInfo 序列化异常: %s / %v", data, err)
	}
}
