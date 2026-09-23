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

	// 等待服务启动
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

	// 测试 status
	res, err := tool.Run(context.Background(), `{"action":"status"}`)
	if err != nil {
		t.Fatalf("Run status failed: %v", err)
	}
	st, ok := res.(ProxyStatus)
	if !ok {
		t.Fatalf("expected ProxyStatus result, got %T", res)
	}
	if !st.Running {
		t.Errorf("expected server to be running")
	}
}
