//go:build !windows

package userstore

import "errors"

func Protect(data []byte) ([]byte, error) { return nil, errors.New("此平台尚未配置系统凭据存储，凭据未写入磁盘") }
func Unprotect(data []byte) ([]byte, error) { return nil, errors.New("此平台无法读取 Windows 保护的凭据") }
