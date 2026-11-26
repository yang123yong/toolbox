// Package sshclient: SFTP 远程文件系统浏览、读写、流式上传下载与管理
package sshclient

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	posixpath "path"
	"path/filepath"
	"strings"

	"github.com/pkg/sftp"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// getSFTPClient 获取或复用当前 SSH 会话上的 SFTP 客户端
func (t *Tool) getSFTPClient(sessionID string) (*sftp.Client, error) {
	t.mu.RLock()
	sess, ok := t.sessions[sessionID]
	t.mu.RUnlock()

	if !ok || sess == nil || sess.isClosed {
		return nil, errors.New("SSH 会话不存在或已断开")
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()

	if sess.SFTPClient != nil {
		return sess.SFTPClient, nil
	}

	sftpClient, err := sftp.NewClient(sess.Client)
	if err != nil {
		return nil, fmt.Errorf("创建 SFTP 客户端失败: %w", err)
	}

	sess.SFTPClient = sftpClient
	return sftpClient, nil
}

func normalizeRemotePath(p string) string {
	cleaned := strings.TrimSpace(strings.ReplaceAll(p, "\\", "/"))
	if cleaned == "" {
		return ""
	}
	return posixpath.Clean(cleaned)
}

// sftpList 列出远程路径文件
func (t *Tool) sftpList(sessionID string, targetPath string) (map[string]any, error) {
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	targetPath = normalizeRemotePath(targetPath)
	if targetPath == "" || targetPath == "~" {
		targetPath = "."
	}

	// 解析真实路径
	realPath, err := client.RealPath(targetPath)
	if err != nil {
		realPath = targetPath
	}

	rawEntries, err := client.ReadDir(realPath)
	if err != nil {
		return nil, fmt.Errorf("读取目录失败: %w", err)
	}

	entries := make([]FileEntry, 0, len(rawEntries))
	for _, f := range rawEntries {
		name := f.Name()
		entryPath := posixpath.Join(realPath, name)
		isSymlink := (f.Mode() & os.ModeSymlink) != 0

		entries = append(entries, FileEntry{
			Name:      name,
			Path:      entryPath,
			Size:      f.Size(),
			Mode:      f.Mode().String(),
			IsDir:     f.IsDir(),
			IsSymlink: isSymlink,
			ModTime:   f.ModTime().Format("2006-01-02 15:04:05"),
			Ext:       stringsToLower(posixpath.Ext(name)),
			Readable:  true,
		})
	}

	return map[string]any{
		"currentPath": realPath,
		"entries":     entries,
	}, nil
}

// sftpRead 读取远程文本文件内容
func (t *Tool) sftpRead(sessionID string, path string, maxBytes int64) (map[string]any, error) {
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	cleanPath := normalizeRemotePath(path)
	if cleanPath == "" {
		return nil, errors.New("文件路径不能为空")
	}

	if maxBytes <= 0 {
		maxBytes = 2 * 1024 * 1024 // 默认最大 2MB 预览
	}

	stat, err := client.Stat(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("获取文件属性失败: %w", err)
	}

	if stat.IsDir() {
		return nil, errors.New("目标是目录而非文件")
	}

	file, err := client.Open(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("打开远程文件失败: %w", err)
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("读取文件内容失败: %w", err)
	}

	truncated := int64(len(data)) > maxBytes || stat.Size() > maxBytes
	if int64(len(data)) > maxBytes {
		data = data[:maxBytes]
	}

	isBinary := isBinaryData(data)
	var content string
	if isBinary {
		content = base64.StdEncoding.EncodeToString(data)
	} else {
		content = string(data)
	}

	return map[string]any{
		"path":      cleanPath,
		"size":      stat.Size(),
		"isBinary":  isBinary,
		"content":   content,
		"truncated": truncated,
	}, nil
}

// sftpWrite 写入保存远程文本或二进制文件 (自动递归确保父目录存在)
func (t *Tool) sftpWrite(sessionID string, remotePath string, content string, isBase64 bool) (map[string]any, error) {
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	var data []byte
	if isBase64 {
		decoded, err := base64.StdEncoding.DecodeString(content)
		if err != nil {
			return nil, fmt.Errorf("Base64 解码失败: %w", err)
		}
		data = decoded
	} else {
		data = []byte(content)
	}

	cleanPath := strings.ReplaceAll(remotePath, "\\", "/")
	// 自动确保目标文件所在的上层目录存在 (支持整个文件夹递归上传)
	parentDir := posixpath.Dir(cleanPath)
	if parentDir != "" && parentDir != "." && parentDir != "/" {
		_ = client.MkdirAll(parentDir)
	}

	file, err := client.OpenFile(cleanPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		return nil, fmt.Errorf("无法创建/打开文件: %w", err)
	}
	defer file.Close()

	if _, err := file.Write(data); err != nil {
		return nil, fmt.Errorf("写入文件失败: %w", err)
	}

	return map[string]any{
		"success": true,
		"size":    len(data),
	}, nil
}

// sftpMkdir 创建远程目录 (支持递归多级创建)
func (t *Tool) sftpMkdir(sessionID string, pathStr string) (map[string]any, error) {
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	cleanPath := strings.ReplaceAll(pathStr, "\\", "/")
	if err := client.MkdirAll(cleanPath); err != nil {
		return nil, fmt.Errorf("创建目录失败: %w", err)
	}

	return map[string]any{"success": true, "path": cleanPath}, nil
}

// sftpRemove 递归删除远程文件或目录 (支持非空目录)
func (t *Tool) sftpRemove(sessionID string, path string, isDir bool) (map[string]any, error) {
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	cleanPath := posixpath.Clean(strings.ReplaceAll(path, "\\", "/"))
	if cleanPath == "" || cleanPath == "." || cleanPath == "/" {
		return nil, errors.New("禁止删除根目录或当前目录")
	}

	if isDir {
		if err := client.RemoveAll(cleanPath); err != nil {
			return nil, fmt.Errorf("删除目录失败: %w", err)
		}
	} else {
		if err := client.Remove(cleanPath); err != nil {
			if errAll := client.RemoveAll(cleanPath); errAll != nil {
				return nil, fmt.Errorf("删除文件失败: %w", err)
			}
		}
	}

	return map[string]any{"success": true}, nil
}

// sftpRename 重命名远程文件/目录
func (t *Tool) sftpRename(sessionID string, oldPath, newPath string) (map[string]any, error) {
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	cleanOld := normalizeRemotePath(oldPath)
	cleanNew := normalizeRemotePath(newPath)
	if cleanOld == "" || cleanNew == "" {
		return nil, errors.New("原路径与新路径均不能为空")
	}

	if err := client.Rename(cleanOld, cleanNew); err != nil {
		return nil, fmt.Errorf("重命名失败: %w", err)
	}

	return map[string]any{"success": true}, nil
}

// sftpDownload 下载文件内容（Base64 形式返回给前端）
func (t *Tool) sftpDownload(sessionID string, path string) (map[string]any, error) {
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	cleanPath := normalizeRemotePath(path)
	if cleanPath == "" {
		return nil, errors.New("文件路径不能为空")
	}

	file, err := client.Open(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("打开远程文件失败: %w", err)
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("获取文件大小失败: %w", err)
	}

	// 限制下载单文件大小 (最高 50MB 内存模式传输)
	if stat.Size() > 50*1024*1024 {
		return nil, errors.New("文件过大（超过 50MB），暂不支持内存下载")
	}

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("读取远程数据失败: %w", err)
	}

	return map[string]any{
		"filename": stat.Name(),
		"size":     stat.Size(),
		"base64":   base64.StdEncoding.EncodeToString(data),
	}, nil
}

// sftpUpload 上传数据到远程文件
func (t *Tool) sftpUpload(sessionID string, path string, content string, isBase64 bool) (map[string]any, error) {
	return t.sftpWrite(sessionID, path, content, isBase64)
}

// sftpCancelUpload 取消当前会话的后台上传
func (t *Tool) sftpCancelUpload(sessionID string) (map[string]any, error) {
	t.mu.Lock()
	cancel, ok := t.uploadCancels[sessionID]
	if ok && cancel != nil {
		cancel()
		delete(t.uploadCancels, sessionID)
	}
	t.mu.Unlock()
	return map[string]any{"success": true}, nil
}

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

func isBinaryData(data []byte) bool {
	checkLen := len(data)
	if checkLen > 512 {
		checkLen = 512
	}
	for i := 0; i < checkLen; i++ {
		if data[i] == 0 {
			return true
		}
	}
	return false
}

func stringsToLower(s string) string {
	b := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		b[i] = c
	}
	return string(b)
}
