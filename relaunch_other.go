//go:build !windows

package main

import "fmt"

func relaunchElevated(startupTool string) error {
	return fmt.Errorf("当前操作系统不支持 runas 管理员提权操作")
}
