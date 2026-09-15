//go:build windows

package netip

import "syscall"

// hiddenSysProcAttr 让子进程不弹出控制台窗口（Windows 需要，否则会闪黑框）。
func hiddenSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true}
}
