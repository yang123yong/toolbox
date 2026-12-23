package staticserver

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStaticServer_InfoAndDispatchErrors(t *testing.T) {
	tool := New()
	info := tool.Info()
	if info.ID != ToolID || info.DocPath == "" || info.Name == "" || info.Category == "" {
		t.Fatalf("Info 元数据异常: %+v", info)
	}

	ctx := context.Background()
	if _, err := tool.Run(ctx, "{bad"); err == nil {
		t.Fatal("非法 JSON 应报错")
	}
	if _, err := tool.Run(ctx, `{"action":"nope"}`); err == nil || !strings.Contains(err.Error(), "不支持的操作") {
		t.Fatalf("未知操作应报错，实际: %v", err)
	}
	stRes, err := tool.Run(ctx, `{"action":"status"}`)
	if err != nil {
		t.Fatalf("status 失败: %v", err)
	}
	st := stRes.(ServerStatus)
	if st.Running || len(st.URLs) != 0 || st.Port != 8080 || !st.EnableCors || !st.EnableDirList {
		t.Fatalf("初始状态异常: %+v", st)
	}

	// 文件路径作为根目录应拒绝
	filePath := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(filePath, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.startServer(filePath, 0, true, true, false); err == nil || !strings.Contains(err.Error(), "不是文件夹") {
		t.Fatalf("文件路径应报错，实际: %v", err)
	}
	if _, err := tool.startServer("", -1, true, true, false); err == nil || !strings.Contains(err.Error(), "1 到 65535") {
		t.Fatalf("非法端口应报错，实际: %v", err)
	}

	// 停止未运行的服务应幂等
	stopRes, err := tool.Run(ctx, `{"action":"stop"}`)
	if err != nil {
		t.Fatalf("stop 未运行服务失败: %v", err)
	}
	if stopRes.(ServerStatus).Running {
		t.Fatal("停止后不应处于运行状态")
	}

	// clear-logs 清空日志
	tool.mu.Lock()
	tool.logs = append(tool.logs, LogEntry{ID: 1, Path: "/old"})
	tool.mu.Unlock()
	clearRes, err := tool.Run(ctx, `{"action":"clear-logs"}`)
	if err != nil {
		t.Fatalf("clear-logs 失败: %v", err)
	}
	if len(clearRes.(ServerStatus).Logs) != 0 {
		t.Fatalf("clear-logs 后日志应为空: %+v", clearRes.(ServerStatus).Logs)
	}
}

func TestStaticServer_Helpers(t *testing.T) {
	if got := formatBytes(0); got != "0 B" {
		t.Fatalf("formatBytes(0) = %q", got)
	}
	if got := formatBytes(1023); got != "1023 B" {
		t.Fatalf("formatBytes(1023) = %q", got)
	}
	cases := []struct {
		in   int64
		want string
	}{
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1024 * 1024, "1.0 MB"},
		{1024 * 1024 * 1024, "1.0 GB"},
		{1024 * 1024 * 1024 * 1024, "1.0 TB"},
	}
	for _, tc := range cases {
		if got := formatBytes(tc.in); got != tc.want {
			t.Errorf("formatBytes(%d) = %q，期望 %q", tc.in, got, tc.want)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "http://example.com/a", nil)
	req.RemoteAddr = "10.0.0.1:1234"
	if got := getClientIP(req); got != "10.0.0.1" {
		t.Fatalf("getClientIP RemoteAddr = %q", got)
	}
	req.RemoteAddr = "[::1]:8080"
	if got := getClientIP(req); got != "127.0.0.1" {
		t.Fatalf("getClientIP IPv6 loopback = %q", got)
	}
	req.RemoteAddr = "invalid-address"
	if got := getClientIP(req); got != "invalid-address" {
		t.Fatalf("getClientIP 解析失败回退 = %q", got)
	}
	req.Header.Set("X-Real-IP", "9.9.9.9")
	if got := getClientIP(req); got != "9.9.9.9" {
		t.Fatalf("getClientIP X-Real-IP = %q", got)
	}
	req.Header.Set("X-Forwarded-For", " 1.2.3.4 , 5.6.7.8")
	if got := getClientIP(req); got != "1.2.3.4" {
		t.Fatalf("getClientIP XFF = %q", got)
	}

	urls := getLocalIPs(8080)
	if len(urls) < 2 || urls[0] != "http://localhost:8080" || urls[1] != "http://127.0.0.1:8080" {
		t.Fatalf("getLocalIPs 基础链接异常: %v", urls)
	}
	seen := map[string]bool{}
	for _, u := range urls {
		if seen[u] {
			t.Fatalf("getLocalIPs 存在重复链接: %v", urls)
		}
		seen[u] = true
	}

	// 日志记录与上限截断
	tool := New()
	tool.maxLogs = 2
	logReq := httptest.NewRequest(http.MethodPost, "http://example.com/override", nil)
	logReq.Header.Set("X-Forwarded-For", "8.8.8.8")
	rw := &statusResponseWriter{statusCode: http.StatusCreated, length: 2048}
	tool.addLogWithPath("/origin", logReq, rw, time.Now())
	tool.addLog(logReq, rw, time.Now())
	tool.addLog(logReq, rw, time.Now())
	st := tool.getStatus()
	if len(st.Logs) != 2 {
		t.Fatalf("日志上限截断异常: %d", len(st.Logs))
	}
	first := st.Logs[0]
	if first.IP != "8.8.8.8" || first.Method != "POST" || first.Path != "/override" || first.Status != http.StatusCreated || first.Size != "2.0 KB" {
		t.Fatalf("日志字段异常: %+v", first)
	}
	if st.Logs[1].ID != first.ID+1 {
		t.Fatalf("日志 ID 未递增: %+v", st.Logs)
	}

	// 目录选择：ctx 为 nil 时返回取消并回退当前目录
	tool.dir = "/tmp/fallback"
	sel, err := tool.selectDirectory(nil, "")
	if err != nil {
		t.Fatalf("selectDirectory 失败: %v", err)
	}
	if sel["cancelled"] != true || sel["dir"] != "/tmp/fallback" {
		t.Fatalf("selectDirectory 回退异常: %+v", sel)
	}
	sel, err = tool.selectDirectory(nil, "  /custom/dir  ")
	if err != nil || sel["cancelled"] != true || sel["dir"] != "/custom/dir" {
		t.Fatalf("selectDirectory 自定义目录异常: %+v err=%v", sel, err)
	}

	// 打开浏览器/资源管理器的校验路径（不启动外部程序）
	if _, err := tool.openBrowser("ftp://example.com"); err == nil {
		t.Fatal("非 http/https 链接应报错")
	}
	if _, err := tool.openBrowser("javascript:alert(1)"); err == nil {
		t.Fatal("javascript 链接应报错")
	}
	if _, err := tool.openBrowser("http://example.com/&calc"); err == nil {
		t.Fatal("包含 shell 元字符的链接应报错")
	}
	if _, err := tool.openBrowser("http://"); err == nil {
		t.Fatal("缺少主机名的链接应报错")
	}
	if _, err := tool.openExplorer(filepath.Join(t.TempDir(), "missing-dir")); err == nil || !strings.Contains(err.Error(), "目录不存在") {
		t.Fatalf("不存在目录应报错，实际: %v", err)
	}
	if _, err := tool.Run(context.Background(), `{"action":"open-browser","url":"file:///etc/passwd"}`); err == nil {
		t.Fatal("file 链接应报错")
	}
	if _, err := tool.Run(nil, `{"action":"select-dir","dir":"/tmp/x"}`); err != nil {
		t.Fatalf("Run select-dir(nil ctx) 失败: %v", err)
	}
}

func TestStaticServer_StartFallbackAndDirectoryRules(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "a.txt"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(tmpDir, "empty"), 0755); err != nil {
		t.Fatal(err)
	}

	tool := New()
	defer tool.Close()

	// 占用指定端口以触发自动回退
	blocker, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("alloc port failed: %v", err)
	}
	occupied := blocker.Addr().(*net.TCPAddr).Port
	defer blocker.Close()

	st, err := tool.startServer(tmpDir, occupied, true, false, false)
	if err != nil {
		t.Fatalf("startServer 回退失败: %v", err)
	}
	if !st.Running || st.PortFallbackFrom != occupied || st.Port == occupied || st.Port == 0 {
		t.Fatalf("端口回退状态异常: %+v", st)
	}
	base := "http://127.0.0.1:" + itoa(st.Port)

	client := &http.Client{Timeout: 3 * time.Second}
	// 目录列表关闭且无 index.html → 403
	resp, err := client.Get(base + "/empty/")
	if err != nil {
		t.Fatalf("请求目录失败: %v", err)
	}
	_, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("禁止目录列表应返回 403，实际 %d", resp.StatusCode)
	}

	// OPTIONS 预检返回 204
	optReq, _ := http.NewRequest(http.MethodOptions, base+"/a.txt", nil)
	optResp, err := client.Do(optReq)
	if err != nil {
		t.Fatalf("OPTIONS 请求失败: %v", err)
	}
	optResp.Body.Close()
	if optResp.StatusCode != http.StatusNoContent {
		t.Fatalf("OPTIONS 应返回 204，实际 %d", optResp.StatusCode)
	}

	// 正常文件访问
	fileResp, err := client.Get(base + "/a.txt")
	if err != nil {
		t.Fatalf("请求文件失败: %v", err)
	}
	body, _ := io.ReadAll(fileResp.Body)
	fileResp.Body.Close()
	if fileResp.StatusCode != http.StatusOK || string(body) != "hello" {
		t.Fatalf("文件响应异常: status=%d body=%q", fileResp.StatusCode, body)
	}

	// 重复启动会替换旧服务；空目录参数使用当前 t.dir 且不存在时自动创建
	autoDir := filepath.Join(t.TempDir(), "auto-created")
	tool.dir = autoDir
	st2, err := tool.startServer("", 0, false, true, false)
	if err != nil {
		t.Fatalf("重复启动失败: %v", err)
	}
	if !st2.Running || st2.Dir != autoDir || st2.EnableCors || !st2.EnableDirList {
		t.Fatalf("重复启动状态异常: %+v", st2)
	}
	if _, err := os.Stat(autoDir); err != nil {
		t.Fatalf("默认目录未自动创建: %v", err)
	}
	stAfter := tool.getStatus()
	if !stAfter.Running || len(stAfter.Logs) < 3 {
		t.Fatalf("状态或日志异常: %+v", stAfter)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := make([]byte, 0, 10)
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
