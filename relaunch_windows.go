//go:build windows

package main

import (
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

func relaunchElevated(startupTool string) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("获取可执行文件路径失败: %w", err)
	}

	verb, err := windows.UTF16PtrFromString("runas")
	if err != nil {
		return err
	}
	path, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}

	var args *uint16
	if startupTool != "" {
		args, err = windows.UTF16PtrFromString("--tool=" + startupTool)
		if err != nil {
			return err
		}
	}

	err = windows.ShellExecute(0, verb, path, args, nil, windows.SW_NORMAL)
	if err != nil {
		return fmt.Errorf("请求管理员权限启动失败: %w", err)
	}

	os.Exit(0)
	return nil
}
