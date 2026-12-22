// staticserver.go: 静态文件服务器工具入口与调度分发
package staticserver

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"toolbox/internal/tools"
)

// New 创建「静态文件服务器」工具实例。
func New() *Tool {
	// 默认目录在启动服务时再创建，避免仅注册工具（如测试）就在当前目录产生空目录。
	defaultDir := filepath.Join("data", "static")
	absDefaultDir, err := filepath.Abs(defaultDir)
	if err != nil {
		absDefaultDir = defaultDir
	}

	return &Tool{
		dir:           absDefaultDir,
		port:          8080,
		enableCors:    true,
		enableDirList: true,
		enableSpa:     false,
		logs:          make([]LogEntry, 0),
		maxLogs:       200,
	}
}

// Info 返回工具元信息。
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "静态文件服务器",
		Description: "本地 HTTP 静态文件 Web 服务器：支持任意目录开启访问、CORS 跨域、单页应用 SPA 路由、局域网 IP 共享与实时请求日志",
		Category:    tools.CatNetwork,
		Tags:        []string{"静态服务器", "HTTP服务", "文件共享", "本地服务", "Web服务器", "CORS", "静态网站", "http-server", "serve"},
		Keywords: []string{
			"静态文件", "HTTP服务器", "Web服务", "局域网共享", "本地网站",
			"端口转发", "跨域", "CORS", "http-server", "serve", "live-server", "spa",
		},
		Icon:     "globe",
		Order:    10,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/本地静态服务使用说明.md",
		Degraded: "启动后将在后台建立 HTTP 监听服务，允许同局域网设备通过 IP 访问选择的目录文件",
	}
}

// Run 操作分发入口。
func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	switch p.Action {
	case ActionStatus:
		return t.getStatus(), nil

	case ActionStart:
		return t.startServer(p.Dir, p.Port, p.EnableCors, p.EnableDirList, p.EnableSpa)

	case ActionStop:
		return t.stopServer()

	case ActionSelectDir:
		return t.selectDirectory(ctx, p.Dir)

	case ActionOpenBrowser:
		return t.openBrowser(p.URL)

	case ActionOpenDir:
		return t.openExplorer(p.Dir)

	case ActionClearLogs:
		t.mu.Lock()
		t.logs = make([]LogEntry, 0)
		t.mu.Unlock()
		return t.getStatus(), nil

	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}

// getStatus 返回服务器当前状态。
func (t *Tool) getStatus() ServerStatus {
	t.mu.RLock()
	defer t.mu.RUnlock()

	urls := make([]string, 0)
	if t.running {
		urls = getLocalIPs(t.port)
	}

	logsCopy := make([]LogEntry, len(t.logs))
	copy(logsCopy, t.logs)

	return ServerStatus{
		Running:       t.running,
		Dir:           t.dir,
		Port:          t.port,
		EnableCors:    t.enableCors,
		EnableDirList: t.enableDirList,
		EnableSpa:     t.enableSpa,
		URLs:          urls,
		ReqCount:      t.reqCount,
		Logs:          logsCopy,
	}
}
