// Package webbrowser webbrowser_test.go 针对内嵌浏览器元信息、代理防内嵌标头剥离及深色模式样式注入进行单元测试
package webbrowser

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"toolbox/internal/tools"
)

func TestWebBrowserInfo(t *testing.T) {
	tool := New()
	defer tool.stopServer()

	info := tool.Info()
	if info.ID != ToolID {
		t.Errorf("expected ID %s, got %s", ToolID, info.ID)
	}
	if info.Category != tools.CatNetwork {
		t.Errorf("expected category %s, got %s", tools.CatNetwork, info.Category)
	}
	if len(info.Keywords) == 0 && len(info.Tags) == 0 {
		t.Errorf("keywords and tags should not be empty")
	}
}

func TestWebBrowserProxyHeaderStripping(t *testing.T) {
	// 创建一个模拟带有严苛防内嵌标头的目标网站
	targetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("<html><head><title>Mock Website</title></head><body><h1>Hello World</h1></body></html>"))
	}))
	defer targetServer.Close()

	tool := New()
	defer tool.stopServer()

	// 刚注册时应处于未监听状态（懒启动）
	if initStatus := tool.getStatus(); initStatus.Running {
		t.Fatalf("proxy server should be lazy-started, got running on port %d", initStatus.Port)
	}

	// 按需启动代理服务
	if err := tool.startServer(); err != nil {
		t.Fatalf("failed to start proxy server: %v", err)
	}
	status := tool.getStatus()
	if !status.Running || status.Port <= 0 {
		t.Fatalf("proxy server failed to start: %+v", status)
	}

	// 请求本地代理端点
	proxyReqURL := fmt.Sprintf("http://127.0.0.1:%d/proxy?url=%s", status.Port, targetServer.URL)
	resp, err := http.Get(proxyReqURL)
	if err != nil {
		t.Fatalf("proxy request failed: %v", err)
	}
	defer resp.Body.Close()

	// 验证防内嵌标头已被彻底剥离
	if xfo := resp.Header.Get("X-Frame-Options"); xfo != "" {
		t.Errorf("X-Frame-Options should be stripped, got: %s", xfo)
	}
	if csp := resp.Header.Get("Content-Security-Policy"); csp != "" {
		t.Errorf("Content-Security-Policy should be stripped, got: %s", csp)
	}

	// 验证 HTML 注入了 <base href="...">
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading body failed: %v", err)
	}
	bodyStr := string(body)
	if !strings.Contains(bodyStr, "<base href=") {
		t.Errorf("expected <base href=...> to be injected into HTML, got: %s", bodyStr)
	}
}

func TestWebBrowserRunTool(t *testing.T) {
	tool := New()
	defer tool.stopServer()

	// 初始 status 应为未运行（懒启动）
	res, err := tool.Run(context.Background(), `{"action":"status"}`)
	if err != nil {
		t.Fatalf("Run status failed: %v", err)
	}
	st, ok := res.(ProxyStatus)
	if !ok {
		t.Fatalf("expected ProxyStatus result, got %T", res)
	}
	if st.Running {
		t.Errorf("expected server to be lazy-started (not running initially)")
	}

	// 按需 start 后应处于运行态
	startRes, err := tool.Run(context.Background(), `{"action":"start"}`)
	if err != nil {
		t.Fatalf("Run start failed: %v", err)
	}
	if !startRes.(ProxyStatus).Running {
		t.Errorf("expected server to be running after start")
	}
}

func TestWebBrowserDarkModeInjection(t *testing.T) {
	targetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("<html><head><title>Page Test</title></head><body><div class='content'>Hello Page</div></body></html>"))
	}))
	defer targetServer.Close()

	tool := New()
	defer tool.stopServer()
	if err := tool.startServer(); err != nil {
		t.Fatalf("failed to start proxy server: %v", err)
	}

	status := tool.getStatus()

	// 1. 默认代理模式应注入 PROXY_BASE 脚本
	proxyReqURL := fmt.Sprintf("http://127.0.0.1:%d/proxy?url=%s", status.Port, targetServer.URL)
	resp, err := http.Get(proxyReqURL)
	if err != nil {
		t.Fatalf("proxy request failed: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading body failed: %v", err)
	}
	bodyStr := string(body)
	if !strings.Contains(bodyStr, "PROXY_BASE") {
		t.Errorf("expected PROXY_BASE in injected script, got: %s", bodyStr)
	}

	// 2. 带 dark=1 参数时应注入深色模式样式表
	proxyDarkURL := fmt.Sprintf("http://127.0.0.1:%d/proxy?url=%s&dark=1", status.Port, targetServer.URL)
	resp2, err := http.Get(proxyDarkURL)
	if err != nil {
		t.Fatalf("proxy request with dark=1 failed: %v", err)
	}
	defer resp2.Body.Close()

	body2, _ := io.ReadAll(resp2.Body)
	if !strings.Contains(string(body2), "tb-dark-style") {
		t.Errorf("expected tb-dark-style to be injected when dark=1, got: %s", string(body2))
	}
}

func TestWebBrowserBlocksSelfProxyLoop(t *testing.T) {
	tool := New()
	defer tool.stopServer()
	if err := tool.startServer(); err != nil {
		t.Fatalf("failed to start proxy server: %v", err)
	}

	status := tool.getStatus()
	selfTarget := fmt.Sprintf("http://127.0.0.1:%d/proxy?url=https://example.com", status.Port)
	proxyReqURL := fmt.Sprintf("http://127.0.0.1:%d/proxy?url=%s", status.Port, selfTarget)
	resp, err := http.Get(proxyReqURL)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request for self-proxy loop, got %d", resp.StatusCode)
	}
}

func TestWebBrowserCloseStopsProxy(t *testing.T) {
	tool := New()
	if err := tool.startServer(); err != nil {
		t.Fatalf("failed to start proxy server: %v", err)
	}
	if !tool.getStatus().Running {
		t.Fatal("expected proxy server running after startServer")
	}
	if err := tool.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
	if tool.getStatus().Running {
		t.Fatal("expected proxy server stopped after Close")
	}
}
