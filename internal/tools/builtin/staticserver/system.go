// system.go: 本地目录选择、浏览器打开与资源管理器调用
package staticserver

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// selectDirectory 调用 Wails 原生弹窗选择本地目录。
func (t *Tool) selectDirectory(ctx context.Context, defaultDir string) (map[string]any, error) {
	t.mu.RLock()
	fallbackDir := t.dir
	t.mu.RUnlock()

	startDir := strings.TrimSpace(defaultDir)
	if startDir == "" {
		startDir = fallbackDir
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
		return map[string]any{"dir": startDir, "cancelled": true}, nil
	}

	absSelected, absErr := filepath.Abs(selected)
	if absErr != nil {
		absSelected = selected
	}

	t.mu.Lock()
	t.dir = absSelected
	t.mu.Unlock()

	return map[string]any{"dir": absSelected, "cancelled": false}, nil
}

// openBrowser 打开默认浏览器（严格校验 http/https 协议）。
func (t *Tool) openBrowser(targetURL string) (any, error) {
	u := strings.TrimSpace(targetURL)
	if u == "" {
		t.mu.RLock()
		port := t.port
		t.mu.RUnlock()
		u = fmt.Sprintf("http://localhost:%d", port)
	}
	lower := strings.ToLower(u)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return nil, fmt.Errorf("仅支持打开 http:// 或 https:// 链接")
	}
	// 交给 cmd /c start 前拒绝空白、引号与 shell 元字符，避免命令注入
	if strings.ContainsAny(u, " \t\r\n\x00\"'`&|<>^;$()") {
		return nil, fmt.Errorf("链接包含非法或危险字符")
	}
	parsed, err := url.Parse(u)
	if err != nil || parsed.Hostname() == "" {
		return nil, fmt.Errorf("无效的链接格式")
	}

	cmd := exec.Command("cmd", "/c", "start", "", u)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("打开浏览器失败: %w", err)
	}
	return map[string]string{"url": u}, nil
}

// openExplorer 打开本地资源管理器。
func (t *Tool) openExplorer(targetDir string) (any, error) {
	dir := strings.TrimSpace(targetDir)
	if dir == "" {
		t.mu.RLock()
		dir = t.dir
		t.mu.RUnlock()
	}
	absPath, err := filepath.Abs(dir)
	if err != nil {
		absPath = dir
	}
	if _, statErr := os.Stat(absPath); statErr != nil {
		return nil, fmt.Errorf("目录不存在: %s", absPath)
	}

	cmd := exec.Command("explorer", absPath)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("打开本地目录失败: %w", err)
	}
	return map[string]string{"dir": absPath}, nil
}
