//go:build !windows

package archiver

// CheckContextMenuRegistered 在非 Windows 平台始终返回 false
func CheckContextMenuRegistered() bool { return false }

// RegisterContextMenu 在非 Windows 平台为空实现
func RegisterContextMenu() error { return nil }

// UnregisterContextMenu 在非 Windows 平台为空实现
func UnregisterContextMenu() error { return nil }

