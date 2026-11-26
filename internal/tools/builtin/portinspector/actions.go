// actions.go: 进程查杀安全保护、资源管理器定位与外部浏览器调度
package portinspector

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// killProcess 终止指定 PID 进程，带有系统核心进程与自身进程防误杀保护
func killProcess(pid int) (*KillResult, error) {
	if pid <= 0 {
		return nil, errors.New("无效的进程 PID")
	}
	if pid <= 4 {
		return nil, fmt.Errorf("禁止终止系统核心进程 (PID: %d)", pid)
	}
	if pid == os.Getpid() {
		return nil, fmt.Errorf("禁止终止当前工具箱自身进程 (PID: %d)", pid)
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

// validateBrowserURL 校验外部打开 URL，仅允许安全的 http/https 地址，防止命令注入或危险协议调用
func validateBrowserURL(rawURL string) (string, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return "", errors.New("目标 URL 不能为空")
	}
	if strings.ContainsAny(trimmed, " \t\r\n\x00\"'`&|<>^;$()") {
		return "", errors.New("目标 URL 包含非法或危险字符")
	}
	if !strings.Contains(trimmed, "://") {
		trimmed = "http://" + trimmed
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("无效的 URL 格式: %w", err)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("仅支持 http/https 协议，拒绝打开: %s", parsed.Scheme)
	}
	if parsed.Hostname() == "" {
		return "", errors.New("目标 URL 缺少有效主机名")
	}
	return parsed.String(), nil
}

// openBrowser 在系统默认外部浏览器中打开指定 Web 端口 URL
func openBrowser(targetURL string) (any, error) {
	safeURL, err := validateBrowserURL(targetURL)
	if err != nil {
		return nil, err
	}

	if runtime.GOOS == "windows" {
		rundllPath := "rundll32.exe"
		if lp, lookErr := exec.LookPath("rundll32"); lookErr == nil {
			rundllPath = lp
		} else if sysRoot := os.Getenv("SystemRoot"); sysRoot != "" {
			rundllPath = filepath.Join(sysRoot, "System32", "rundll32.exe")
		}
		cmd := exec.Command(rundllPath, "url.dll,FileProtocolHandler", safeURL)
		setHideWindow(cmd)
		if err := cmd.Start(); err != nil {
			return nil, fmt.Errorf("打开外部浏览器失败: %w", err)
		}
		return map[string]any{"success": true, "url": safeURL}, nil
	} else if runtime.GOOS == "darwin" {
		if err := exec.Command("open", safeURL).Start(); err != nil {
			return nil, fmt.Errorf("打开外部浏览器失败: %w", err)
		}
		return map[string]any{"success": true, "url": safeURL}, nil
	} else {
		if err := exec.Command("xdg-open", safeURL).Start(); err != nil {
			return nil, fmt.Errorf("打开外部浏览器失败: %w", err)
		}
		return map[string]any{"success": true, "url": safeURL}, nil
	}
}
