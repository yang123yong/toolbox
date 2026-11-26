// server.go: 静态文件 HTTP 服务生命周期管控与请求处理器构建
package staticserver

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

// startServer 启动静态文件服务器。
func (t *Tool) startServer(targetDir string, targetPort int, cors bool, dirList bool, spa bool) (ServerStatus, error) {
	t.lifecycleMu.Lock()
	defer t.lifecycleMu.Unlock()

	t.mu.RLock()
	wasRunning := t.running
	t.mu.RUnlock()
	if wasRunning {
		_ = t.stopServerUnlocked()
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if targetPort == 0 {
		targetPort = 8080
	} else if targetPort < 1 || targetPort > 65535 {
		return ServerStatus{}, fmt.Errorf("端口号必须在 1 到 65535 之间（当前: %d）", targetPort)
	}

	trimmedDir := strings.TrimSpace(targetDir)
	var absDir string
	if trimmedDir == "" {
		absDir = t.dir
		_ = os.MkdirAll(absDir, 0755)
	} else {
		var err error
		absDir, err = filepath.Abs(trimmedDir)
		if err != nil {
			return ServerStatus{}, fmt.Errorf("无效目录路径: %w", err)
		}
		info, statErr := os.Stat(absDir)
		if statErr != nil {
			if absDir == t.dir {
				_ = os.MkdirAll(absDir, 0755)
			} else {
				return ServerStatus{}, fmt.Errorf("指定的根目录不存在或无法访问: %s", absDir)
			}
		} else if !info.IsDir() {
			return ServerStatus{}, fmt.Errorf("指定的路径不是文件夹: %s", absDir)
		}
	}

	// 监听目标端口，占用时自动寻找空闲端口并标记 fallbackFrom
	fallbackFrom := 0
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", targetPort))
	if err != nil {
		fallbackFrom = targetPort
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

	srv := &http.Server{
		Handler:      handler,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}
	t.server = srv
	t.running = true

	go func(activeSrv *http.Server) {
		_ = activeSrv.Serve(listener)
		t.mu.Lock()
		if t.server == activeSrv {
			t.running = false
		}
		t.mu.Unlock()
	}(srv)

	urls := getLocalIPs(targetPort)
	logsCopy := make([]LogEntry, len(t.logs))
	copy(logsCopy, t.logs)

	return ServerStatus{
		Running:          true,
		Dir:              absDir,
		Port:             targetPort,
		PortFallbackFrom: fallbackFrom,
		EnableCors:       cors,
		EnableDirList:    dirList,
		EnableSpa:        spa,
		URLs:             urls,
		ReqCount:         t.reqCount,
		Logs:             logsCopy,
	}, nil
}

// stopServer 停止服务器。
func (t *Tool) stopServer() (ServerStatus, error) {
	t.lifecycleMu.Lock()
	defer t.lifecycleMu.Unlock()

	err := t.stopServerUnlocked()

	t.mu.RLock()
	defer t.mu.RUnlock()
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

// Close 在应用退出时停止静态文件 HTTP 服务器并释放监听端口。
func (t *Tool) Close() error {
	_, err := t.stopServer()
	return err
}

func (t *Tool) stopServerUnlocked() error {
	t.mu.Lock()
	if !t.running && t.server == nil && t.listener == nil {
		t.mu.Unlock()
		return nil
	}
	t.running = false
	srv := t.server
	lis := t.listener
	t.server = nil
	t.listener = nil
	t.mu.Unlock()

	// 在锁外执行优雅关闭，避免请求收尾写入访问日志时与 t.mu 死锁
	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}
	if lis != nil {
		_ = lis.Close()
	}
	return nil
}

// buildHandler 组装 HTTP 服务 Handler，支持 CORS、SPA 回退、目录浏览与日志记录。
func (t *Tool) buildHandler(absDir string, cors bool, dirList bool, spa bool) http.Handler {
	fileServer := http.FileServer(http.Dir(absDir))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		atomic.AddInt64(&t.reqCount, 1)

		// 保留原始请求路径供访问日志记录
		origPath := r.URL.Path

		// CORS 跨域支持
		if cors {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, HEAD, PATCH")
			w.Header().Set("Access-Control-Allow-Headers", "*")
			if r.Method == http.MethodOptions {
				rw := &statusResponseWriter{ResponseWriter: w, statusCode: http.StatusNoContent}
				rw.WriteHeader(http.StatusNoContent)
				t.addLogWithPath(origPath, r, rw, start)
				return
			}
		}

		rw := &statusResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		cleanedURLPath := path.Clean("/" + r.URL.Path)
		absFilePath := filepath.Join(absDir, filepath.FromSlash(cleanedURLPath))
		fi, err := os.Stat(absFilePath)

		// SPA 单页应用模式回退（直接用 ServeFile 返回 index.html，避免 http.FileServer 对 /index.html 的 ./ 重定向死循环）
		if spa && (err != nil || os.IsNotExist(err)) && !strings.Contains(path.Base(cleanedURLPath), ".") {
			indexPath := filepath.Join(absDir, "index.html")
			if _, indexErr := os.Stat(indexPath); indexErr == nil {
				http.ServeFile(rw, r, indexPath)
				t.addLogWithPath(origPath, r, rw, start)
				return
			}
		} else if !dirList && err == nil && fi.IsDir() {
			// 如果禁止目录列表且没有 index.html，返回 403
			indexPath := filepath.Join(absFilePath, "index.html")
			if _, indexErr := os.Stat(indexPath); indexErr != nil {
				http.Error(rw, "403 Forbidden: Directory listing disabled", http.StatusForbidden)
				t.addLogWithPath(origPath, r, rw, start)
				return
			}
		}

		fileServer.ServeHTTP(rw, r)
		t.addLogWithPath(origPath, r, rw, start)
	})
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
