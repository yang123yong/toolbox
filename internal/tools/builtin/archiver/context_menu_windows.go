//go:build windows

package archiver

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

var archiveExts = []string{".zip", ".tar", ".gz", ".tgz", ".bz2", ".tbz2"}

const (
	regFileCompressKey = `Software\Classes\*\shell\ToolboxCompress`
	regDirCompressKey  = `Software\Classes\Directory\shell\ToolboxCompress`
	compressTitle      = "使用 Toolbox 压缩..."
	openTitle          = "使用 Toolbox 浏览压缩包"
	extractTitle       = "使用 Toolbox 解压文件..."
)

// CheckContextMenuRegistered 检查当前是否已注册到 Windows 资源管理器右键菜单
func CheckContextMenuRegistered() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, regFileCompressKey+`\command`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	val, _, err := k.GetStringValue("")
	return err == nil && val != ""
}

// RegisterContextMenu 注册压缩与解压菜单项到 Windows 资源管理器右键菜单 (HKCU，无需管理员权限)
func RegisterContextMenu() error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("获取可执行文件路径失败: %w", err)
	}
	exePath, _ = filepath.Abs(exePath)
	iconVal := fmt.Sprintf(`"%s",0`, exePath)

	// 1. 注册通用文件压缩菜单项: HKCU\Software\Classes\*\shell\ToolboxCompress
	if err := registerCommandKey(regFileCompressKey, compressTitle, iconVal, fmt.Sprintf(`"%s" --tool=archiver --action=compress "%%1"`, exePath)); err != nil {
		return err
	}

	// 2. 注册文件夹压缩菜单项: HKCU\Software\Classes\Directory\shell\ToolboxCompress
	if err := registerCommandKey(regDirCompressKey, compressTitle, iconVal, fmt.Sprintf(`"%s" --tool=archiver --action=compress "%%1"`, exePath)); err != nil {
		return err
	}

	// 3. 注册压缩包关联菜单项: HKCU\Software\Classes\SystemFileAssociations\<ext>\shell\...
	for _, ext := range archiveExts {
		baseOpen := fmt.Sprintf(`Software\Classes\SystemFileAssociations\%s\shell\ToolboxOpenArchive`, ext)
		if err := registerCommandKey(baseOpen, openTitle, iconVal, fmt.Sprintf(`"%s" --tool=archiver --action=open "%%1"`, exePath)); err != nil {
			return err
		}

		baseExtract := fmt.Sprintf(`Software\Classes\SystemFileAssociations\%s\shell\ToolboxExtract`, ext)
		if err := registerCommandKey(baseExtract, extractTitle, iconVal, fmt.Sprintf(`"%s" --tool=archiver --action=extract "%%1"`, exePath)); err != nil {
			return err
		}
	}

	return nil
}

func registerCommandKey(baseKeyPath, title, icon, commandStr string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, baseKeyPath, registry.ALL_ACCESS)
	if err != nil {
		return fmt.Errorf("创建注册表项 %s 失败: %w", baseKeyPath, err)
	}
	defer key.Close()

	if err := key.SetStringValue("", title); err != nil {
		return err
	}
	if icon != "" {
		if err := key.SetStringValue("Icon", icon); err != nil {
			return err
		}
	}

	cmdKey, _, err := registry.CreateKey(registry.CURRENT_USER, baseKeyPath+`\command`, registry.ALL_ACCESS)
	if err != nil {
		return fmt.Errorf("创建注册表 command 项失败: %w", err)
	}
	defer cmdKey.Close()

	return cmdKey.SetStringValue("", commandStr)
}

// UnregisterContextMenu 从 Windows 资源管理器右键菜单中移除全部相关项
func UnregisterContextMenu() error {
	// 1. 删除文件压缩项
	_ = deleteRegistryKeyTree(registry.CURRENT_USER, regFileCompressKey)

	// 2. 删除目录压缩项
	_ = deleteRegistryKeyTree(registry.CURRENT_USER, regDirCompressKey)

	// 3. 删除压缩包关联项
	for _, ext := range archiveExts {
		baseOpen := fmt.Sprintf(`Software\Classes\SystemFileAssociations\%s\shell\ToolboxOpenArchive`, ext)
		_ = deleteRegistryKeyTree(registry.CURRENT_USER, baseOpen)

		baseExtract := fmt.Sprintf(`Software\Classes\SystemFileAssociations\%s\shell\ToolboxExtract`, ext)
		_ = deleteRegistryKeyTree(registry.CURRENT_USER, baseExtract)
	}

	return nil
}

func deleteRegistryKeyTree(root registry.Key, path string) error {
	k, err := registry.OpenKey(root, path, registry.ALL_ACCESS)
	if err != nil {
		return nil
	}
	subkeys, err := k.ReadSubKeyNames(-1)
	k.Close()

	if err == nil {
		for _, sub := range subkeys {
			_ = deleteRegistryKeyTree(root, path+`\`+sub)
		}
	}
	return registry.DeleteKey(root, path)
}

