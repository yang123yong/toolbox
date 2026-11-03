//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

const defaultShortcutName = "Toolbox 工具箱.lnk"

// getDesktopPath 获取当前用户的真实桌面路径（自动适配 OneDrive 桌面同步重定向）
func getDesktopPath() (string, error) {
	// 优先检查常见环境变量路径
	if home, err := os.UserHomeDir(); err == nil {
		candidates := []string{
			filepath.Join(home, "OneDrive", "Desktop"),
			filepath.Join(home, "OneDrive", "桌面"),
			filepath.Join(home, "Desktop"),
			filepath.Join(home, "桌面"),
		}
		for _, cand := range candidates {
			if fi, err := os.Stat(cand); err == nil && fi.IsDir() {
				return cand, nil
			}
		}
	}

	// 降级使用 PowerShell 标准环境读取
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", "[Environment]::GetFolderPath('Desktop')")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("获取桌面路径失败: %w", err)
	}
	desktop := strings.TrimSpace(string(out))
	if desktop == "" {
		return "", fmt.Errorf("未能获取到有效的桌面路径")
	}
	return desktop, nil
}

// HasDesktopShortcut 检查桌面是否已存在该快捷方式
func (a *App) HasDesktopShortcut() bool {
	desktop, err := getDesktopPath()
	if err != nil {
		return false
	}
	targetLnk := filepath.Join(desktop, defaultShortcutName)
	_, err = os.Stat(targetLnk)
	return err == nil
}

// CreateDesktopShortcut 创建桌面快捷方式
func (a *App) CreateDesktopShortcut() error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("获取主程序路径失败: %w", err)
	}
	absExe, err := filepath.Abs(exePath)
	if err == nil {
		exePath = absExe
	}
	workDir := filepath.Dir(exePath)

	desktop, err := getDesktopPath()
	if err != nil {
		return err
	}
	lnkPath := filepath.Join(desktop, defaultShortcutName)

	safeLnk := strings.ReplaceAll(lnkPath, "'", "''")
	safeExe := strings.ReplaceAll(exePath, "'", "''")
	safeDir := strings.ReplaceAll(workDir, "'", "''")

	script := fmt.Sprintf(`$ws = New-Object -ComObject WScript.Shell; $s = $ws.CreateShortcut('%s'); $s.TargetPath = '%s'; $s.WorkingDirectory = '%s'; $s.Description = 'Toolbox - 开发者全功能工具箱'; $s.IconLocation = '%s,0'; $s.Save();`, safeLnk, safeExe, safeDir, safeExe)

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("生成桌面快捷方式失败: %s (%w)", strings.TrimSpace(string(out)), err)
	}

	return nil
}
