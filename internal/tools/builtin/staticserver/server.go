// server.go: 静态文件 HTTP 服务生命周期管控与请求处理器构建
package staticserver

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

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
