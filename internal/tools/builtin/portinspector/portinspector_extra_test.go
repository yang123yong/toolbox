package portinspector

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPortInspector_DispatchAndActionValidation(t *testing.T) {
	tool := New()
	ctx := context.Background()

	if _, err := tool.Run(ctx, "  "); err == nil {
		t.Fatal("空参数应报错")
	}
	if _, err := tool.Run(ctx, "{bad"); err == nil {
		t.Fatal("非法 JSON 应报错")
	}
	if _, err := tool.Run(ctx, `{"action":"nope"}`); err == nil || !strings.Contains(err.Error(), "未知操作") {
		t.Fatalf("未知操作应报错，实际: %v", err)
	}

	// killProcess 参数与系统进程保护
	for _, pid := range []int{0, -5, 1, 4} {
		if _, err := killProcess(pid); err == nil {
			t.Errorf("killProcess(%d) 应被拒绝", pid)
		}
	}
	if res, err := killProcess(999999); err != nil {
		t.Fatalf("不存在的 PID 应返回结果而非错误: %v", err)
	} else if res.Success {
		t.Fatalf("不存在的 PID 不应成功: %+v", res)
	}

	// 终止自己启动的测试进程
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("ping", "-n", "30", "127.0.0.1")
	} else {
		cmd = exec.Command("sleep", "30")
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("启动测试进程失败: %v", err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	res, err := killProcess(cmd.Process.Pid)
	if err != nil {
		t.Fatalf("终止测试进程失败: %v", err)
	}
	if !res.Success || res.PID != cmd.Process.Pid {
		t.Fatalf("终止测试进程结果异常: %+v", res)
	}

	// openLocation 校验路径（不启动资源管理器）
	if _, err := openLocation("", 0); err == nil || !strings.Contains(err.Error(), "未能获取") {
		t.Fatalf("空路径应报错，实际: %v", err)
	}
	if _, err := openLocation("", 4); err == nil {
		t.Fatal("系统进程无法获取路径应报错")
	}
	missing := filepath.Join(t.TempDir(), "missing.exe")
	if _, err := openLocation(missing, 0); err == nil || !strings.Contains(err.Error(), "不存在") {
		t.Fatalf("不存在路径应报错，实际: %v", err)
	}

	// openBrowser 仅测试校验失败路径
	if _, err := openBrowser(""); err == nil {
		t.Fatal("空 URL 应报错")
	}
	if _, err := openBrowser("ftp://example.com"); err == nil {
		t.Fatal("非 http/https URL 应报错")
	}
	if _, err := tool.Run(ctx, `{"action":"open-location","path":"`+strings.ReplaceAll(missing, `\`, `\\`)+`"}`); err == nil {
		t.Fatal("open-location 不存在路径应报错")
	}
	if _, err := tool.Run(ctx, `{"action":"open-browser","url":"javascript:alert(1)"}`); err == nil {
		t.Fatal("open-browser 危险协议应报错")
	}
	if _, err := tool.Run(ctx, `{"action":"kill-process","pid":0}`); err == nil {
		t.Fatal("kill-process pid=0 应报错")
	}
}

func TestPortInspector_ParsingEdgeCases(t *testing.T) {
	pidCases := []struct {
		in       string
		wantPID  int
		wantName string
	}{
		{"", -1, ""},
		{"-", -1, ""},
		{"1234", 1234, ""},
		{"0", 0, ""},
		{"1234/nginx", 1234, "nginx"},
		{"-/nginx", -1, ""},
		{"abc", -1, ""},
		{"12/", 12, ""},
		{"-1", -1, ""},
	}
	for _, tc := range pidCases {
		pid, name := parsePIDField(tc.in)
		if pid != tc.wantPID || name != tc.wantName {
			t.Errorf("parsePIDField(%q) = (%d,%q)，期望 (%d,%q)", tc.in, pid, name, tc.wantPID, tc.wantName)
		}
	}

	for _, s := range []string{"", "123", "12a", "-1", " 1"} {
		want := s == "123"
		if got := isDigits(s); got != want {
			t.Errorf("isDigits(%q) = %v，期望 %v", s, got, want)
		}
	}

	// parseNetstatOutput：UDP 无状态、去重、PID 0、procMap 覆盖、非法行跳过
	raw := strings.Join([]string{
		"Active Connections",
		"  Proto  Local Address          Foreign Address        State           PID",
		"  TCP    0.0.0.0:80             0.0.0.0:0              LISTENING       0",
		"  TCP    0.0.0.0:80             0.0.0.0:0              LISTENING       0",
		"  TCP    192.168.1.2:5000       10.0.0.1:443           ESTABLISHED     4321",
		"  UDP    0.0.0.0:5353           *:*                                    4321",
		"  UDP    [::]:5353              *:*                                    -",
		"  TCP    0.0.0.0:0              0.0.0.0:0              LISTENING       10",
		"  TCP    0.0.0.0:99999          0.0.0.0:0              LISTENING       10",
		"  ICMP   0.0.0.0:1              0.0.0.0:0              -               10",
		"  TCP    short",
	}, "\n")
	items := parseNetstatOutput(raw, map[int]string{4321: "custom.exe"})
	if len(items) != 4 {
		t.Fatalf("期望解析 4 条有效连接，实际 %d: %+v", len(items), items)
	}
	if items[0].LocalPort != 80 || items[0].ProcessName != "System Idle Process" || !items[0].IsSystem || items[0].State != "LISTENING" {
		t.Fatalf("PID 0 监听项异常: %+v", items[0])
	}
	if items[1].LocalPort != 5000 || items[1].ProcessName != "custom.exe" || items[1].State != "ESTABLISHED" || items[1].PID != 4321 {
		t.Fatalf("ESTABLISHED 项异常: %+v", items[1])
	}
	if items[2].Protocol != "UDP" || items[2].LocalPort != 5353 || items[2].State != "-" || items[2].ProcessName != "custom.exe" {
		t.Fatalf("UDP 项异常: %+v", items[2])
	}
	if items[3].LocalAddr != "[::]:5353" || items[3].PID != -1 || items[3].ProcessName != "-" {
		t.Fatalf("IPv6 UDP 项异常: %+v", items[3])
	}

	// parseLsofOutput：LISTEN 状态映射、缺省状态、去重、未知协议忽略、procMap 回退
	lsofRaw := strings.Join([]string{
		"p100",
		"cmyapp",
		"f3",
		"PTCP",
		"n*:8080",
		"TST=LISTEN",
		"f4",
		"PTCP",
		"n127.0.0.1:8080->10.0.0.1:9000",
		"TST=ESTABLISHED",
		"f5",
		"PTCP",
		"n127.0.0.1:8080->10.0.0.1:9000",
		"TST=ESTABLISHED",
		"f6",
		"PUDP",
		"n*:5353",
		"f7",
		"PTCP",
		"n*:0",
		"f8",
		"PICMP",
		"n*:1",
		"p200",
		"f9",
		"PTCP",
		"n*:9090",
	}, "\n")
	lsofItems := parseLsofOutput(lsofRaw, map[int]string{200: "mapped"})
	if len(lsofItems) != 4 {
		t.Fatalf("期望解析 4 条 lsof 连接，实际 %d: %+v", len(lsofItems), lsofItems)
	}
	if lsofItems[0].State != "LISTENING" || lsofItems[0].ProcessName != "myapp" || lsofItems[0].LocalPort != 8080 || lsofItems[0].IsSystem {
		t.Fatalf("lsof 监听项异常: %+v", lsofItems[0])
	}
	if lsofItems[1].State != "ESTABLISHED" || lsofItems[1].ForeignAddr != "10.0.0.1:9000" || lsofItems[1].LocalAddr != "127.0.0.1:8080" {
		t.Fatalf("lsof 连接项异常: %+v", lsofItems[1])
	}
	if lsofItems[2].Protocol != "UDP" || lsofItems[2].State != "-" || lsofItems[2].LocalPort != 5353 {
		t.Fatalf("lsof UDP 项异常: %+v", lsofItems[2])
	}
	if lsofItems[3].PID != 200 || lsofItems[3].ProcessName != "mapped" || lsofItems[3].LocalPort != 9090 {
		t.Fatalf("lsof procMap 回退项异常: %+v", lsofItems[3])
	}
}

func TestPortInspector_ProcessHelpersAndContextErrors(t *testing.T) {
	ctx := context.Background()
	procMap := getProcessMap(ctx)
	if procMap[0] == "" || procMap[4] == "" {
		t.Fatalf("getProcessMap 应包含系统基础 PID: %+v", procMap)
	}
	if getProcessExePath(0) != "" || getProcessExePath(4) != "" || getProcessExePath(-1) != "" {
		t.Fatal("系统 PID 不应返回可执行文件路径")
	}
	if p := getProcessExePath(os.Getpid()); runtime.GOOS == "linux" && p == "" {
		t.Log("Linux 下未读取到自身 exe 路径（可能受权限限制）")
	}
	if p := getProcessExePath(999999); p != "" {
		t.Fatalf("不存在的 PID 应返回空路径，实际 %q", p)
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := listPorts(canceled, Payload{}); err == nil {
		t.Fatal("已取消上下文应报错")
	}
	if _, err := getConnectionsFromNetstat(canceled, nil); err == nil {
		t.Fatal("已取消上下文执行 netstat 应报错")
	}
	if _, err := getConnectionsFromLsofDarwin(canceled, nil); err == nil {
		t.Fatal("已取消上下文执行 lsof 应报错")
	}

	// 正常调用 netstat 解析链路（非 Windows 平台无原生 API 时走 netstat；失败时返回错误或空列表）
	if items, err := getConnectionsFromNetstat(ctx, nil); err == nil && items == nil {
		t.Log("当前环境 netstat 返回空列表")
	}
}
