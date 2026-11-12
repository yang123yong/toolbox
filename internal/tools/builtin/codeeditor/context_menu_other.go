//go:build !windows

package codeeditor

func CheckContextMenuRegistered() bool { return false }
func RegisterContextMenu() error       { return nil }
func UnregisterContextMenu() error     { return nil }

