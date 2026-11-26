//go:build !windows

package codeeditor

import "errors"

func CheckContextMenuRegistered() bool { return false }
func RegisterContextMenu() error       { return errors.New("仅 Windows 系统支持资源管理器右键菜单注册") }
func UnregisterContextMenu() error     { return errors.New("仅 Windows 系统支持资源管理器右键菜单注册") }

