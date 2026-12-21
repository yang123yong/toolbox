// Package sshclient: SFTP 远程文件系统浏览、读写、流式上传下载与管理
package sshclient

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	posixpath "path"
	"path/filepath"
	"strings"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// sftpUploadDir 调用原生系统文件夹选择框，并在后台将整目录递归流式上传至 SFTP 目标路径
func (t *Tool) sftpUploadDir(ctx context.Context, sessionID string, remoteDir string) (map[string]any, error) {
	if ctx == nil {
		return nil, errors.New("上下文无效")
	}
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	selected, err := wailsRuntime.OpenDirectoryDialog(ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择要上传的文件夹",
	})
	if err != nil {
		return nil, fmt.Errorf("选择文件夹失败: %w", err)
	}
	if selected == "" {
		return map[string]any{"cancelled": true}, nil
	}

	type itemToUpload struct {
		localPath string
		relPath   string
		isDir     bool
	}

	var items []itemToUpload
	baseFolder := filepath.Base(selected)

	err = filepath.Walk(selected, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(selected, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		uploadRel := filepath.ToSlash(filepath.Join(baseFolder, rel))
		items = append(items, itemToUpload{
			localPath: path,
			relPath:   uploadRel,
			isDir:     info.IsDir(),
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("扫描本地文件夹失败: %w", err)
	}

	// 空目录兜底支持
	if len(items) == 0 {
		items = append(items, itemToUpload{
			localPath: selected,
			relPath:   baseFolder,
			isDir:     true,
		})
	}

	cleanRemoteDir := strings.ReplaceAll(remoteDir, "\\", "/")
	if cleanRemoteDir == "" || cleanRemoteDir == "." {
		cleanRemoteDir = "."
	}

	uploadCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	t.mu.Lock()
	t.uploadCancels[sessionID] = cancel
	t.mu.Unlock()

	defer func() {
		t.mu.Lock()
		delete(t.uploadCancels, sessionID)
		t.mu.Unlock()
	}()

	total := len(items)
	successCount := 0
	failCount := 0

	emitProgress := func(current int, currentName string, percent int, active bool) {
		wailsRuntime.EventsEmit(ctx, "sftp:upload-progress:"+sessionID, map[string]any{
			"active":      active,
			"current":     current,
			"total":       total,
			"currentName": currentName,
			"percent":     percent,
		})
	}

	emitProgress(0, "正在连接并准备上传...", 0, true)

	for i, item := range items {
		select {
		case <-uploadCtx.Done():
			emitProgress(i, "已取消上传", int((float64(i)/float64(total))*100), false)
			return map[string]any{
				"success":      false,
				"cancelled":    true,
				"total":        total,
				"successCount": successCount,
				"failCount":    failCount,
			}, nil
		default:
		}

		targetRemotePath := posixpath.Join(cleanRemoteDir, item.relPath)
		percent := int((float64(i+1) / float64(total)) * 100)
		emitProgress(i+1, item.relPath, percent, true)

		if item.isDir {
			if err := client.MkdirAll(targetRemotePath); err != nil {
				failCount++
			} else {
				successCount++
			}
			continue
		}

		parentDir := posixpath.Dir(targetRemotePath)
		if parentDir != "" && parentDir != "." && parentDir != "/" {
			_ = client.MkdirAll(parentDir)
		}

		func() {
			localFile, err := os.Open(item.localPath)
			if err != nil {
				failCount++
				return
			}
			defer localFile.Close()

			remoteFile, err := client.OpenFile(targetRemotePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
			if err != nil {
				failCount++
				return
			}
			defer remoteFile.Close()

			if _, err := io.Copy(remoteFile, localFile); err != nil {
				failCount++
			} else {
				successCount++
			}
		}()
	}

	emitProgress(total, "全部上传完成", 100, false)

	return map[string]any{
		"success":      true,
		"cancelled":    false,
		"total":        total,
		"successCount": successCount,
		"failCount":    failCount,
	}, nil
}

// sftpUploadFiles 调用原生系统多文件选择框，并在后台流式上传至 SFTP 目标路径
func (t *Tool) sftpUploadFiles(ctx context.Context, sessionID string, remoteDir string) (map[string]any, error) {
	if ctx == nil {
		return nil, errors.New("上下文无效")
	}
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	selectedFiles, err := wailsRuntime.OpenMultipleFilesDialog(ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择要上传的文件",
	})
	if err != nil {
		return nil, fmt.Errorf("选择文件失败: %w", err)
	}
	if len(selectedFiles) == 0 {
		return map[string]any{"cancelled": true}, nil
	}

	cleanRemoteDir := strings.ReplaceAll(remoteDir, "\\", "/")
	if cleanRemoteDir == "" || cleanRemoteDir == "." {
		cleanRemoteDir = "."
	}

	uploadCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	t.mu.Lock()
	t.uploadCancels[sessionID] = cancel
	t.mu.Unlock()

	defer func() {
		t.mu.Lock()
		delete(t.uploadCancels, sessionID)
		t.mu.Unlock()
	}()

	total := len(selectedFiles)
	successCount := 0
	failCount := 0

	emitProgress := func(current int, currentName string, percent int, active bool) {
		wailsRuntime.EventsEmit(ctx, "sftp:upload-progress:"+sessionID, map[string]any{
			"active":      active,
			"current":     current,
			"total":       total,
			"currentName": currentName,
			"percent":     percent,
		})
	}

	emitProgress(0, "正在连接并准备上传...", 0, true)

	for i, localPath := range selectedFiles {
		select {
		case <-uploadCtx.Done():
			emitProgress(i, "已取消上传", int((float64(i)/float64(total))*100), false)
			return map[string]any{
				"success":      false,
				"cancelled":    true,
				"total":        total,
				"successCount": successCount,
				"failCount":    failCount,
			}, nil
		default:
		}

		fileName := filepath.Base(localPath)
		targetRemotePath := posixpath.Join(cleanRemoteDir, fileName)
		percent := int((float64(i+1) / float64(total)) * 100)
		emitProgress(i+1, fileName, percent, true)

		parentDir := posixpath.Dir(targetRemotePath)
		if parentDir != "" && parentDir != "." && parentDir != "/" {
			_ = client.MkdirAll(parentDir)
		}

		func() {
			localFile, err := os.Open(localPath)
			if err != nil {
				failCount++
				return
			}
			defer localFile.Close()

			remoteFile, err := client.OpenFile(targetRemotePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
			if err != nil {
				failCount++
				return
			}
			defer remoteFile.Close()

			if _, err := io.Copy(remoteFile, localFile); err != nil {
				failCount++
			} else {
				successCount++
			}
		}()
	}

	emitProgress(total, "全部上传完成", 100, false)

	return map[string]any{
		"success":      true,
		"cancelled":    false,
		"total":        total,
		"successCount": successCount,
		"failCount":    failCount,
	}, nil
}
