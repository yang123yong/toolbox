package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"toolbox/internal/applog"
	"toolbox/internal/userstore"
)

// DiagnosticsInfo 描述后端文件日志的位置、大小与轮转情况，供设置页「诊断」展示。
type DiagnosticsInfo struct {
	LogPath      string `json:"logPath"`
	LogDir       string `json:"logDir"`
	LogExists    bool   `json:"logExists"`
	LogSizeText  string `json:"logSizeText"`
	LogUpdatedAt string `json:"logUpdatedAt"`
	RotatedCount int    `json:"rotatedCount"`
	RotatedSize  string `json:"rotatedSize"`
}

// GetDiagnosticsInfo 返回当前后端日志文件信息；日志未初始化时返回空路径。
func (a *App) GetDiagnosticsInfo() DiagnosticsInfo {
	p := applog.Path()
	if p == "" {
		return DiagnosticsInfo{}
	}
	info := DiagnosticsInfo{
		LogPath:     p,
		LogDir:      filepath.Dir(p),
		LogSizeText: "0 B",
	}
	if st, err := os.Stat(p); err == nil {
		info.LogExists = true
		info.LogSizeText = userstore.FormatBytes(st.Size())
		info.LogUpdatedAt = st.ModTime().Format("2006-01-02 15:04:05")
	}
	var rotatedBytes int64
	for i := 1; i <= applog.DefaultMaxBackups; i++ {
		st, err := os.Stat(fmt.Sprintf("%s.%d", p, i))
		if err != nil {
			continue
		}
		info.RotatedCount++
		rotatedBytes += st.Size()
	}
	if info.RotatedCount > 0 {
		info.RotatedSize = userstore.FormatBytes(rotatedBytes)
	}
	return info
}

// OpenLogDir 在系统文件管理器中打开后端日志目录。
func (a *App) OpenLogDir() error {
	p := applog.Path()
	if p == "" {
		return errors.New("日志文件尚未初始化")
	}
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("创建日志目录失败: %w", err)
	}
	return openExternalPath(dir, true)
}

// ReadRecentLogs 读取后端日志末尾若干行（最多 maxLines 行，且最多读取末尾 128 KiB），
// 供设置页「诊断」直接查看，无需手动打开日志文件。
func (a *App) ReadRecentLogs(maxLines int) (string, error) {
	p := applog.Path()
	if p == "" {
		return "", nil
	}
	if maxLines <= 0 {
		maxLines = 80
	}
	if maxLines > 500 {
		maxLines = 500
	}
	f, err := os.Open(p)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("读取日志文件失败: %w", err)
	}
	defer f.Close()
	return readTailLines(f, maxLines, 128<<10)
}

// readTailLines 从文件末尾读取最多 maxLines 行；文件大于 maxBytes 时只读取末尾 maxBytes 字节，
// 并丢弃截断处的首行残片。
func readTailLines(f *os.File, maxLines int, maxBytes int64) (string, error) {
	if st, err := f.Stat(); err == nil && st.Size() > maxBytes {
		if _, err := f.Seek(st.Size()-maxBytes, io.SeekStart); err != nil {
			return "", err
		}
		reader := bufio.NewReader(f)
		if _, err := reader.ReadString('\n'); err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		return lastLines(reader, maxLines)
	}
	return lastLines(bufio.NewReader(f), maxLines)
}

func lastLines(reader *bufio.Reader, maxLines int) (string, error) {
	if maxLines <= 0 {
		return "", nil
	}
	lines := make([]string, 0, maxLines)
	for {
		line, err := reader.ReadString('\n')
		if line != "" {
			lines = append(lines, strings.TrimRight(line, "\r\n"))
			if len(lines) > maxLines {
				lines = lines[1:]
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
	}
	return strings.Join(lines, "\n"), nil
}
