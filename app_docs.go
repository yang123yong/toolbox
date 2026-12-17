package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed all:docs
var embeddedDocs embed.FS

// ReadDoc 读取指定相对路径的使用说明文档内容（限定在 docs 目录下，防止路径逃逸）。
// 优先尝试从本地磁盘读取（方便开发热调），如不存在则从嵌入二进制的 docs 读取（生产打包保证可用）。
func (a *App) ReadDoc(docPath string) (string, error) {
	cleanPath := filepath.ToSlash(filepath.Clean(docPath))
	if cleanPath == "." || strings.HasPrefix(cleanPath, "../") || cleanPath == ".." || !strings.HasPrefix(cleanPath, "docs/") {
		return "", fmt.Errorf("非法文档路径: %s", docPath)
	}

	// 1. 本地磁盘读取
	if data, err := os.ReadFile(cleanPath); err == nil {
		return string(data), nil
	}

	// 2. 嵌入式文件系统读取
	if data, err := embeddedDocs.ReadFile(cleanPath); err == nil {
		return string(data), nil
	}

	return "", fmt.Errorf("未找到文档: %s", docPath)
}

// OpenDocFile 使用系统默认程序在外部打开指定文档
func (a *App) OpenDocFile(docPath string) error {
	cleanPath := filepath.ToSlash(filepath.Clean(docPath))
	if cleanPath == "." || strings.HasPrefix(cleanPath, "../") || cleanPath == ".." || !strings.HasPrefix(cleanPath, "docs/") {
		return fmt.Errorf("非法文档路径: %s", docPath)
	}

	absPath, err := filepath.Abs(cleanPath)
	if err != nil {
		return err
	}
	return openExternalPath(absPath, false)
}
