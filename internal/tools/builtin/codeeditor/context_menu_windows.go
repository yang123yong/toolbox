//go:build windows

package codeeditor

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

const (
	regSubKeyBase = `Software\Classes\*\shell\ToolboxCodeEditor`
	menuTitle     = "使用 Toolbox 代码编辑器打开"
)

// CheckContextMenuRegistered 检查当前是否已注册到 Windows 资源管理器右键菜单
func CheckContextMenuRegistered() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, regSubKeyBase+`\command`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	val, _, err := k.GetStringValue("")
	return err == nil && val != ""
}

// RegisterContextMenu 注册到 Windows 资源管理器右键菜单 (HKCU，无需管理员权限)
func RegisterContextMenu() error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("获取可执行文件路径失败: %w", err)
	}
	exePath, _ = filepath.Abs(exePath)

	// 创建根项 HKCU\Software\Classes\*\shell\ToolboxCodeEditor
	key, _, err := registry.CreateKey(registry.CURRENT_USER, regSubKeyBase, registry.ALL_ACCESS)
	if err != nil {
		return fmt.Errorf("创建注册表项失败: %w", err)
	}
	defer key.Close()

	if err := key.SetStringValue("", menuTitle); err != nil {
		return err
	}
	if err := key.SetStringValue("Icon", fmt.Sprintf(`"%s",0`, exePath)); err != nil {
		return err
	}

	// 创建 command 子项 HKCU\Software\Classes\*\shell\ToolboxCodeEditor\command
	cmdKey, _, err := registry.CreateKey(registry.CURRENT_USER, regSubKeyBase+`\command`, registry.ALL_ACCESS)
	if err != nil {
		return fmt.Errorf("创建注册表 command 项失败: %w", err)
	}
	defer cmdKey.Close()

	cmdVal := fmt.Sprintf(`"%s" "%%1"`, exePath)
	return cmdKey.SetStringValue("", cmdVal)
}

// UnregisterContextMenu 从 Windows 资源管理器右键菜单中移除
func UnregisterContextMenu() error {
	_ = registry.DeleteKey(registry.CURRENT_USER, regSubKeyBase+`\command`)
	return registry.DeleteKey(registry.CURRENT_USER, regSubKeyBase)
}

