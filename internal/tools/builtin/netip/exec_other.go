//go:build !windows

package netip

import "syscall"

// hiddenSysProcAttr 非 Windows 平台无控制台窗口概念，返回空属性即可。
func hiddenSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{}
}
