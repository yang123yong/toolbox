package staticserver

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStaticServerTool(t *testing.T) {
	// 创建临时目录并写入测试 HTML 文件
	tmpDir, err := os.MkdirTemp("", "staticserver_test_*")
	if err != nil {
		t.Fatalf("创建临时测试目录失败: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	testFile := filepath.Join(tmpDir, "index.html")
	testContent := "<html><body>Hello Static Server</body></html>"
	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("写入测试文件失败: %v", err)
	}

	tool := New()

	// 1. 测试查询初始状态
	statusRes, err := tool.Run(context.Background(), `{"action":"status"}`)
	if err != nil {
		t.Fatalf("status 查询失败: %v", err)
	}
	status, ok := statusRes.(ServerStatus)
	if !ok || status.Running {
		t.Fatalf("初始状态异常: %+v", statusRes)
	}

	// 2. 测试启动 HTTP 静态文件服务器
	startPayload := `{"action":"start", "dir":"` + filepath.ToSlash(tmpDir) + `", "port":9876, "enableCors":true, "enableDirList":true}`
	startRes, err := tool.Run(context.Background(), startPayload)
	if err != nil {
		t.Fatalf("start 失败: %v", err)
	}
	startedStatus := startRes.(ServerStatus)
	if !startedStatus.Running || startedStatus.Port == 0 || len(startedStatus.URLs) == 0 {
		t.Fatalf("服务器启动状态不符: %+v", startedStatus)
	}

	defer func() {
		_, _ = tool.Run(context.Background(), `{"action":"stop"}`)
	}()

	// 给 HTTP 服务器启动一小段缓冲时间
	time.Sleep(100 * time.Millisecond)

	// 3. 发起 HTTP GET 请求测试静态文件访问与 CORS 响应头
	targetURL := startedStatus.URLs[0] + "/index.html"
	req, _ := http.NewRequest("GET", targetURL, nil)
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("HTTP 请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("HTTP 状态码异常: %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil || string(bodyBytes) != testContent {
		t.Fatalf("返回静态文件内容不匹配: %s", string(bodyBytes))
	}

	// 验证 CORS 响应头
	corsHeader := resp.Header.Get("Access-Control-Allow-Origin")
	if corsHeader != "*" {
		t.Fatalf("CORS 响应头缺失或不为 *: %s", corsHeader)
	}

	// 4. 再次查询状态，验证日志记录
	statusRes2, _ := tool.Run(context.Background(), `{"action":"status"}`)
	status2 := statusRes2.(ServerStatus)
	if status2.ReqCount < 1 || len(status2.Logs) < 1 {
		t.Fatalf("访问日志未能成功记录: %+v", status2)
	}

	// 5. 测试停止服务器
	stopRes, err := tool.Run(context.Background(), `{"action":"stop"}`)
	if err != nil {
		t.Fatalf("stop 失败: %v", err)
	}
	stoppedStatus := stopRes.(ServerStatus)
	if stoppedStatus.Running {
		t.Fatalf("停止服务失败: %+v", stoppedStatus)
	}
}

func TestStaticServerValidationAndSpaLogs(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "index.html"), []byte("SPA_INDEX"), 0644); err != nil {
		t.Fatal(err)
	}

	tool := New()

	// 1. 非法端口应报错
	if _, err := tool.Run(context.Background(), `{"action":"start","dir":"`+filepath.ToSlash(tmpDir)+`","port":70000}`); err == nil {
		t.Fatalf("端口号 > 65535 应返回错误")
	}

	// 2. 不存在目录应报错
	if _, err := tool.Run(context.Background(), `{"action":"start","dir":"`+filepath.ToSlash(filepath.Join(tmpDir, "missing_dir"))+`","port":9877}`); err == nil {
		t.Fatalf("不存在的自定义目录应返回错误")
	}

	// 3. 启动 SPA 模式并访问子路由，日志应保留原始路径而非 /index.html
	startRes, err := tool.Run(context.Background(), `{"action":"start","dir":"`+filepath.ToSlash(tmpDir)+`","port":0,"enableSpa":true}`)
	if err != nil {
		t.Fatalf("start SPA 失败: %v", err)
	}
	defer func() { _, _ = tool.Run(context.Background(), `{"action":"stop"}`) }()

	st := startRes.(ServerStatus)
	resp, err := http.Get(st.URLs[0] + "/users/profile")
	if err != nil {
		t.Fatalf("请求 SPA 路由失败: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(body) != "SPA_INDEX" {
		t.Fatalf("SPA 回退内容不匹配: %q", string(body))
	}

	statusAfter, _ := tool.Run(context.Background(), `{"action":"status"}`)
	logs := statusAfter.(ServerStatus).Logs
	if len(logs) == 0 || logs[len(logs)-1].Path != "/users/profile" {
		t.Fatalf("日志应保留原始 SPA 路由 /users/profile，实际: %+v", logs)
	}
}

func TestStaticServerCloseStopsListener(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "staticserver_close_test_*")
	if err != nil {
		t.Fatalf("创建临时目录失败: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	tool := New()
	startRes, err := tool.Run(context.Background(), `{"action":"start","dir":"`+filepath.ToSlash(tmpDir)+`","port":0}`)
	if err != nil {
		t.Fatalf("start 失败: %v", err)
	}
	st := startRes.(ServerStatus)
	if !st.Running {
		t.Fatal("expected server running before Close")
	}

	if err := tool.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
	statusAfter, _ := tool.Run(context.Background(), `{"action":"status"}`)
	if statusAfter.(ServerStatus).Running {
		t.Fatal("expected server stopped after Close")
	}
}
