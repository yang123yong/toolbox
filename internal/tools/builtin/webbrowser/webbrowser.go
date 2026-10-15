// Package webbrowser 提供「内嵌网页浏览器」内置工具模块：轻量分发入口与生命周期管理
package webbrowser

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"toolbox/internal/tools"
)

// Tool 实现 tools.Tool 接口。
type Tool struct {
	mu         sync.RWMutex
	server     *http.Server
	listener   net.Listener
	running    bool
	port       int
	httpClient *http.Client
}

// New 创建「内嵌网页浏览器」工具实例。
func New() *Tool {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // 兼容自签名与证书异常站点
		Proxy:           http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   15 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("重定向次数过多")
			}
			return nil
		},
	}

	t := &Tool{
		httpClient: client,
	}

	// 自动启动本地代理网关
	_ = t.startServer()
	return t
}

// Info 返回工具元信息。
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "内嵌网页浏览器",
		Description: "内置多功能网页浏览器：支持任意网页内嵌穿透浏览、手机小窗摸鱼模式、防嵌套限制解除、老板键伪装与常用热搜导航",
		Category:    tools.CatNetwork,
		Tags:        []string{"网页", "浏览器", "内嵌浏览器", "摸鱼", "WebView", "小窗浏览", "网页代理", "iframe"},
		Keywords: []string{
			"web", "browser", "iframe", "网页", "浏览器", "摸鱼", "看网页", "刷网页", "内嵌", "代理", "热搜", "小窗",
		},
		Icon:     "globe",
		Order:    8,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/内嵌网页浏览器使用说明.md",
		Degraded: "内置本地代理服务，自动剥离目标网页的 X-Frame-Options 与 CSP 限制",
	}
}

// Run 操作分发入口。
func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if payload != "" && payload != "{}" {
		if err := json.Unmarshal([]byte(payload), &p); err != nil {
			return nil, fmt.Errorf("参数解析失败: %w", err)
		}
	} else {
		p.Action = ActionStatus
	}

	switch p.Action {
	case ActionStatus:
		return t.getStatus(), nil

	case ActionStart:
		if err := t.startServer(); err != nil {
			return nil, err
		}
		return t.getStatus(), nil

	case ActionStop:
		t.stopServer()
		return t.getStatus(), nil

	case ActionOpenExternal:
		if p.URL == "" {
			return nil, fmt.Errorf("目标网址不能为空")
		}
		return t.openExternal(p.URL)

	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}

// getStatus 获取当前代理服务状态。
func (t *Tool) getStatus() ProxyStatus {
	t.mu.RLock()
	defer t.mu.RUnlock()

	proxyURL := ""
	if t.running && t.port > 0 {
		proxyURL = fmt.Sprintf("http://127.0.0.1:%d/proxy?url=", t.port)
	}

	return ProxyStatus{
		Running:  t.running,
		Port:     t.port,
		ProxyURL: proxyURL,
	}
}
