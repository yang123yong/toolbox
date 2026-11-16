// actions.go: 进程查杀安全保护、资源管理器定位与外部浏览器调度
package portinspector

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

// killProcess 终止指定 PID 进程，带有系统核心进程防误杀保护
func killProcess(pid int) (*KillResult, error) {
	if pid <= 0 {
		return nil, errors.New("无效的进程 PID")
	}
	if pid <= 4 {
		return nil, fmt.Errorf("禁止终止系统核心进程 (PID: %d)", pid)
	}

	if runtime.GOOS == "windows" {
		cmdPath := "taskkill"
		if lp, err := exec.LookPath("taskkill"); err == nil {
			cmdPath = lp
		} else if sysRoot := os.Getenv("SystemRoot"); sysRoot != "" {
			cmdPath = filepath.Join(sysRoot, "System32", "taskkill.exe")
		}
		cmd := exec.Command(cmdPath, "/F", "/T", "/PID", strconv.Itoa(pid))
		setHideWindow(cmd)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return &KillResult{
				Success: false,
				PID:     pid,
				Message: fmt.Sprintf("结束进程失败: %s (%v)", strings.TrimSpace(string(out)), err),
			}, nil
		}
		return &KillResult{
			Success: true,
			PID:     pid,
			Message: fmt.Sprintf("已成功终止进程 PID: %d", pid),
		}, nil
	}

	// Linux / macOS fallback
	cmd := exec.Command("kill", "-9", strconv.Itoa(pid))
	if err := cmd.Run(); err != nil {
		return &KillResult{
			Success: false,
			PID:     pid,
			Message: fmt.Sprintf("结束进程失败: %v", err),
		}, nil
	}

	return &KillResult{
		Success: true,
		PID:     pid,
		Message: fmt.Sprintf("已成功终止进程 PID: %d", pid),
	}, nil
}

// openLocation 在系统资源管理器中定位并选中可执行文件
func openLocation(path string, pid int) (any, error) {
	if path == "" && pid > 0 {
		path = getProcessExePath(pid)
	}
	if path == "" {
		return nil, errors.New("未能获取到该进程的可执行文件路径（可能为系统核心服务或权限受限）")
	}

	cleanPath := filepath.Clean(path)
	if _, err := os.Stat(cleanPath); err != nil {
		return nil, fmt.Errorf("目标文件路径不存在或已被移动: %s", cleanPath)
	}

	if runtime.GOOS == "windows" {
		cmd := exec.Command("explorer.exe", "/select,", cleanPath)
		if err := cmd.Start(); err != nil {
			return nil, fmt.Errorf("在资源管理器中定位文件失败: %w", err)
		}
		return map[string]any{"success": true, "path": cleanPath}, nil
	} else if runtime.GOOS == "darwin" {
		cmd := exec.Command("open", "-R", cleanPath)
		if err := cmd.Start(); err != nil {
			return nil, fmt.Errorf("定位文件失败: %w", err)
		}
		return map[string]any{"success": true, "path": cleanPath}, nil
	} else {
		dir := filepath.Dir(cleanPath)
		cmd := exec.Command("xdg-open", dir)
		if err := cmd.Start(); err != nil {
			return nil, fmt.Errorf("打开文件目录失败: %w", err)
		}
		return map[string]any{"success": true, "path": cleanPath}, nil
	}
}

// openBrowser 在系统默认外部浏览器中打开指定 Web 端口 URL
func openBrowser(targetURL string) (any, error) {
	if targetURL == "" {
		return nil, errors.New("目标 URL 不能为空")
	}
	if !strings.HasPrefix(targetURL, "http://") && !strings.HasPrefix(targetURL, "https://") {
		targetURL = "http://" + targetURL
	}

	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/c", "start", "", targetURL)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := cmd.Start(); err != nil {
			return nil, fmt.Errorf("打开外部浏览器失败: %w", err)
		}
		return map[string]any{"success": true, "url": targetURL}, nil
	} else if runtime.GOOS == "darwin" {
		if err := exec.Command("open", targetURL).Start(); err != nil {
			return nil, fmt.Errorf("打开外部浏览器失败: %w", err)
		}
		return map[string]any{"success": true, "url": targetURL}, nil
	} else {
		if err := exec.Command("xdg-open", targetURL).Start(); err != nil {
			return nil, fmt.Errorf("打开外部浏览器失败: %w", err)
		}
		return map[string]any{"success": true, "url": targetURL}, nil
	}
}
