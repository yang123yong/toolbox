// Package staticserver 提供「静态文件 Web 服务器」内置工具模块：
//
//   - 支持选择任意本地目录开启 HTTP 静态文件服务
//   - 支持自定义端口号（默认 8080），自动检测冲突并推荐空闲端口
//   - 支持一键开启 CORS 跨域访问，方便前端独立开发与跨域测试
//   - 支持 Directory Listing 目录文件列表与单页应用 (SPA) 路由回退
//   - 支持自动枚举本机的局域网 IPv4 地址并提供一键复制/打开访问链接
//   - 实时记录 HTTP 请求访问日志（IP、Method、URL Path、Status Code、耗时与响应大小）
package staticserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"toolbox/internal/tools"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// 工具 Action 定义。
const (
	ActionStatus      = "status"       // 查询当前服务器状态
	ActionStart       = "start"        // 启动静态文件服务器
	ActionStop        = "stop"         // 停止静态文件服务器
	ActionSelectDir   = "select-dir"   // 选择本地文件目录
	ActionOpenBrowser = "open-browser" // 在浏览器中打开 URL
	ActionOpenDir     = "open-dir"     // 在资源管理器中打开目录
	ActionClearLogs   = "clear-logs"   // 清空实时访问日志
)

// ToolID 是该工具在注册中心中的唯一标识。
const ToolID = "static-server"

// LogEntry 记录一条 HTTP 访问日志。
type LogEntry struct {
	ID        int64  `json:"id"`
	Time      string `json:"time"`
	IP        string `json:"ip"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	Status    int    `json:"status"`
	ElapsedMs int64  `json:"elapsedMs"`
	Size      string `json:"size"`
}

// Payload 前端传入的参数。
type Payload struct {
	Action        string `json:"action"`
	Dir           string `json:"dir"`
	Port          int    `json:"port"`
	EnableCors    bool   `json:"enableCors"`
	EnableDirList bool   `json:"enableDirList"`
	EnableSpa     bool   `json:"enableSpa"`
	URL           string `json:"url"`
}

// ServerStatus 返回给前端的状态响应数据结构。
type ServerStatus struct {
	Running       bool       `json:"running"`
	Dir           string     `json:"dir"`
	Port          int        `json:"port"`
	EnableCors    bool       `json:"enableCors"`
	EnableDirList bool       `json:"enableDirList"`
	EnableSpa     bool       `json:"enableSpa"`
	URLs          []string   `json:"urls"`
	ReqCount      int64      `json:"reqCount"`
	Logs          []LogEntry `json:"logs"`
}

// Tool 实现 tools.Tool 接口。
type Tool struct {
	mu            sync.RWMutex
	server        *http.Server
	listener      net.Listener
	running       bool
	dir           string
	port          int
	enableCors    bool
	enableDirList bool
	enableSpa     bool
	reqCount      int64
	logIDCounter  int64
	logs          []LogEntry
	maxLogs       int
}

// New 创建「静态文件服务器」工具实例。
func New() *Tool {
	defaultDir := filepath.Join("data", "static")
	_ = os.MkdirAll(defaultDir, 0755)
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
		Order:    6,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "",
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

// startServer 启动静态文件服务器。
func (t *Tool) startServer(targetDir string, targetPort int, cors bool, dirList bool, spa bool) (ServerStatus, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.running {
		_ = t.stopServerLocked()
	}

	if targetDir == "" {
		targetDir = t.dir
	}
	_ = os.MkdirAll(targetDir, 0755)
	absDir, err := filepath.Abs(targetDir)
	if err != nil {
		absDir = targetDir
	}

	if targetPort <= 0 {
		targetPort = 8080
	}

	// 查找空闲端口
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", targetPort))
	if err != nil {
		// 如果端口被占用，尝试寻找下一个空闲端口
		listener, err = net.Listen("tcp", ":0")
		if err != nil {
			return ServerStatus{}, fmt.Errorf("无法绑定端口: %w", err)
		}
		targetPort = listener.Addr().(*net.TCPAddr).Port
	}

	t.dir = absDir
	t.port = targetPort
	t.enableCors = cors
	t.enableDirList = dirList
	t.enableSpa = spa
	t.listener = listener

	handler := t.buildHandler(absDir, cors, dirList, spa)

	t.server = &http.Server{
		Handler:      handler,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	t.running = true

	go func() {
		_ = t.server.Serve(listener)
		t.mu.Lock()
		t.running = false
		t.mu.Unlock()
	}()

	urls := getLocalIPs(targetPort)
	logsCopy := make([]LogEntry, len(t.logs))
	copy(logsCopy, t.logs)

	return ServerStatus{
		Running:       true,
		Dir:           absDir,
		Port:          targetPort,
		EnableCors:    cors,
		EnableDirList: dirList,
		EnableSpa:     spa,
		URLs:          urls,
		ReqCount:      t.reqCount,
		Logs:          logsCopy,
	}, nil
}

// stopServer 停止服务器。
func (t *Tool) stopServer() (ServerStatus, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	err := t.stopServerLocked()
	urls := make([]string, 0)
	logsCopy := make([]LogEntry, len(t.logs))
	copy(logsCopy, t.logs)

	return ServerStatus{
		Running:       false,
		Dir:           t.dir,
		Port:          t.port,
		EnableCors:    t.enableCors,
		EnableDirList: t.enableDirList,
		EnableSpa:     t.enableSpa,
		URLs:          urls,
		ReqCount:      t.reqCount,
		Logs:          logsCopy,
	}, err
}

func (t *Tool) stopServerLocked() error {
	if !t.running {
		return nil
	}
	t.running = false

	if t.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = t.server.Shutdown(ctx)
	}
	if t.listener != nil {
		_ = t.listener.Close()
	}

	t.server = nil
	t.listener = nil
	return nil
}

// selectDirectory 调用 Wails 原生弹窗选择本地目录。
func (t *Tool) selectDirectory(ctx context.Context, defaultDir string) (map[string]string, error) {
	startDir := defaultDir
	if startDir == "" {
		startDir = t.dir
	}

	var selected string
	var err error

	if ctx != nil {
		selected, err = wailsRuntime.OpenDirectoryDialog(ctx, wailsRuntime.OpenDialogOptions{
			DefaultDirectory: startDir,
			Title:            "选择静态文件根目录",
		})
	}

	if err != nil || selected == "" {
		return map[string]string{"dir": startDir}, nil
	}

	absSelected, _ := filepath.Abs(selected)

	t.mu.Lock()
	t.dir = absSelected
	t.mu.Unlock()

	return map[string]string{"dir": absSelected}, nil
}

// openBrowser 打开默认浏览器。
func (t *Tool) openBrowser(targetURL string) (any, error) {
	if targetURL == "" {
		targetURL = fmt.Sprintf("http://localhost:%d", t.port)
	}
	cmd := exec.Command("cmd", "/c", "start", targetURL)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("打开浏览器失败: %w", err)
	}
	return map[string]string{"url": targetURL}, nil
}

// openExplorer 打开本地资源管理器。
func (t *Tool) openExplorer(targetDir string) (any, error) {
	if targetDir == "" {
		targetDir = t.dir
	}
	absPath, err := filepath.Abs(targetDir)
	if err != nil {
		absPath = targetDir
	}
	_ = os.MkdirAll(absPath, 0755)

	cmd := exec.Command("explorer", absPath)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("打开本地目录失败: %w", err)
	}
	return map[string]string{"dir": absPath}, nil
}

// buildHandler 组装 HTTP 服务 Handler，支持 CORS、SPA 回退、目录浏览与日志记录。
func (t *Tool) buildHandler(absDir string, cors bool, dirList bool, spa bool) http.Handler {
	fileServer := http.FileServer(http.Dir(absDir))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		atomic.AddInt64(&t.reqCount, 1)

		// CORS 跨域支持
		if cors {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, HEAD, PATCH")
			w.Header().Set("Access-Control-Allow-Headers", "*")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}

		// Response 监控包装器
		rw := &statusResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		reqPath := r.URL.Path
		absFilePath := filepath.Join(absDir, filepath.FromSlash(reqPath))

		// 检查路径是否存在
		fi, err := os.Stat(absFilePath)

		// SPA 单页应用模式回退 (若访问不存在的文件，重定向至 /index.html)
		if spa && (err != nil || os.IsNotExist(err)) && !strings.Contains(filepath.Base(reqPath), ".") {
			indexPath := filepath.Join(absDir, "index.html")
			if _, indexErr := os.Stat(indexPath); indexErr == nil {
				r.URL.Path = "/index.html"
			}
		} else if !dirList && err == nil && fi.IsDir() {
			// 如果禁止目录列表且没有 index.html，返回 403
			indexPath := filepath.Join(absFilePath, "index.html")
			if _, indexErr := os.Stat(indexPath); indexErr != nil {
				http.Error(rw, "403 Forbidden: Directory listing disabled", http.StatusForbidden)
				t.addLog(r, rw, start)
				return
			}
		}

		fileServer.ServeHTTP(rw, r)
		t.addLog(r, rw, start)
	})
}

// addLog 添加访问日志。
func (t *Tool) addLog(r *http.Request, rw *statusResponseWriter, start time.Time) {
	elapsed := time.Since(start).Milliseconds()
	ip := getClientIP(r)

	t.mu.Lock()
	defer t.mu.Unlock()

	id := atomic.AddInt64(&t.logIDCounter, 1)
	entry := LogEntry{
		ID:        id,
		Time:      start.Format("15:04:05"),
		IP:        ip,
		Method:    r.Method,
		Path:      r.URL.Path,
		Status:    rw.statusCode,
		ElapsedMs: elapsed,
		Size:      formatBytes(rw.length),
	}

	t.logs = append(t.logs, entry)
	if len(t.logs) > t.maxLogs {
		t.logs = t.logs[len(t.logs)-t.maxLogs:]
	}
}

// statusResponseWriter 用于拦截 HTTP 状态码与响应体长度。
type statusResponseWriter struct {
	http.ResponseWriter
	statusCode int
	length     int64
}

func (rw *statusResponseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

func (rw *statusResponseWriter) Write(b []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(b)
	rw.length += int64(n)
	return n, err
}

// getClientIP 提取客户端 IPv4/IPv6 地址。
func getClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	if host == "::1" {
		return "127.0.0.1"
	}
	return host
}

// getLocalIPs 获取本机所有有效的 IPv4 局域网访问链接。
func getLocalIPs(port int) []string {
	urls := []string{fmt.Sprintf("http://localhost:%d", port), fmt.Sprintf("http://127.0.0.1:%d", port)}
	ifaces, err := net.Interfaces()
	if err != nil {
		return urls
	}

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() {
				continue
			}
			ip4 := ip.To4()
			if ip4 == nil {
				continue
			}
			u := fmt.Sprintf("http://%s:%d", ip4.String(), port)
			// 去重
			exists := false
			for _, existing := range urls {
				if existing == u {
					exists = true
					break
				}
			}
			if !exists {
				urls = append(urls, u)
			}
		}
	}
	return urls
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
