// Package sshclient: SFTP 远程文件系统浏览、读写、流式上传下载与管理
package sshclient

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	posixpath "path"
	"strings"
	"unicode/utf8"

	"github.com/pkg/sftp"
)

// defaultPreviewMaxBytes 远程文件在线预览的默认字节上限（超过即截断并禁用保存）
const defaultPreviewMaxBytes = 3 * 1024 * 1024

// getSFTPClient 获取或复用当前 SSH 会话上的 SFTP 客户端
func (t *Tool) getSFTPClient(sessionID string) (*sftp.Client, error) {
	t.mu.RLock()
	sess, ok := t.sessions[sessionID]
	t.mu.RUnlock()

	if !ok || sess == nil || sess.isSessionClosed() {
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
		maxBytes = defaultPreviewMaxBytes // 默认最大 3MB 预览（与前端请求值一致）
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
	if truncated && !isBinary {
		data = trimIncompleteUTF8Tail(data)
	}
	var content string
	if isBinary {
		content = base64.StdEncoding.EncodeToString(data)
	} else {
		content = string(data)
	}

	return map[string]any{
		"path":      cleanPath,
		"size":      stat.Size(),
		"maxBytes":  maxBytes,
		"isBinary":  isBinary,
		"content":   content,
		"truncated": truncated,
	}, nil
}

// trimIncompleteUTF8Tail 截断预览时回收末尾被切断的 UTF-8 多字节字符，避免末尾出现乱码
func trimIncompleteUTF8Tail(data []byte) []byte {
	if len(data) == 0 || utf8.Valid(data) {
		return data
	}
	// UTF-8 单字符最长 4 字节，末尾最多回看 3 个字节寻找起始字节
	limit := len(data) - 3
	if limit < 0 {
		limit = 0
	}
	for i := len(data) - 1; i >= limit; i-- {
		b := data[i]
		if b < utf8.RuneSelf {
			// 末尾是完整 ASCII，说明不存在被切断的尾部字符
			return data
		}
		if utf8.RuneStart(b) {
			if utf8.FullRune(data[i:]) {
				return data
			}
			return data[:i]
		}
	}
	return data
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
