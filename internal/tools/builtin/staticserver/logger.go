// logger.go: HTTP 实时请求访问日志记录与格式化输出
package staticserver

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

// addLog 添加访问日志。
func (t *Tool) addLog(r *http.Request, rw *statusResponseWriter, start time.Time) {
	t.addLogWithPath(r.URL.Path, r, rw, start)
}

// addLogWithPath 按指定路径添加访问日志（保留 SPA 回退前的原始访问路径）。
func (t *Tool) addLogWithPath(reqPath string, r *http.Request, rw *statusResponseWriter, start time.Time) {
	elapsed := time.Since(start).Milliseconds()
	ip := getClientIP(r)
	if reqPath == "" {
		reqPath = r.URL.Path
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	id := atomic.AddInt64(&t.logIDCounter, 1)
	entry := LogEntry{
		ID:        id,
		Time:      start.Format("15:04:05"),
		IP:        ip,
		Method:    r.Method,
		Path:      reqPath,
		Status:    rw.statusCode,
		ElapsedMs: elapsed,
		Size:      formatBytes(rw.length),
	}

	t.logs = append(t.logs, entry)
	if len(t.logs) > t.maxLogs {
		t.logs = t.logs[len(t.logs)-t.maxLogs:]
	}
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
