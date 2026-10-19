// system.go: 本地目录选择、浏览器打开与资源管理器调用
package staticserver

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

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
