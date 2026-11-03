//go:build !windows

package main

// HasDesktopShortcut 检查桌面快捷方式（非 Windows 平台默认跳过）
func (a *App) HasDesktopShortcut() bool {
	return true
}

// CreateDesktopShortcut 创建桌面快捷方式（非 Windows 平台空实现）
func (a *App) CreateDesktopShortcut() error {
	return nil
}
