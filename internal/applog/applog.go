// Package applog 提供桌面应用使用的轻量文件日志。
//
// 设计目标：
//   - 零外部依赖，基于标准库 log/slog；
//   - 日志写入用户数据目录下的 logs/toolbox.log，按大小轮转，默认保留 3 份历史文件；
//   - 未初始化时退化为静默丢弃，不阻断单元测试或命令行子流程；
//   - 只记录诊断所需的最小信息，调用方不得写入密码、令牌、私钥等敏感载荷。
package applog

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
)

const (
	// DefaultMaxBytes 单个日志文件的轮转阈值（2 MiB）。
	DefaultMaxBytes int64 = 2 << 20
	// DefaultMaxBackups 轮转后保留的历史日志份数（toolbox.log.1 ~ .3）。
	DefaultMaxBackups = 3
	// FileName 默认日志文件名。
	FileName = "toolbox.log"
)

var (
	stateMu sync.RWMutex
	current = slog.New(slog.NewTextHandler(io.Discard, nil))
	writer  *rotatingWriter
)

// Init 初始化全局文件日志，日志目录为 dir。
// 重复调用会替换当前日志文件并关闭旧文件句柄。
func Init(dir string) error {
	if dir == "" {
		return fmt.Errorf("applog: 日志目录不能为空")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("applog: 创建日志目录失败: %w", err)
	}

	w := &rotatingWriter{
		dir:        dir,
		name:       FileName,
		maxBytes:   DefaultMaxBytes,
		maxBackups: DefaultMaxBackups,
	}
	if err := w.open(); err != nil {
		return fmt.Errorf("applog: 打开日志文件失败: %w", err)
	}

	logger := slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: slog.LevelInfo}))

	stateMu.Lock()
	old := writer
	writer = w
	current = logger
	stateMu.Unlock()

	if old != nil {
		_ = old.Close()
	}
	return nil
}

// Path 返回当前日志文件路径；未初始化时返回空字符串。
func Path() string {
	stateMu.RLock()
	defer stateMu.RUnlock()
	if writer == nil {
		return ""
	}
	return writer.path()
}

// Close 关闭当前日志文件并恢复为静默丢弃，通常在应用退出时调用。
func Close() error {
	stateMu.Lock()
	w := writer
	writer = nil
	current = slog.New(slog.NewTextHandler(io.Discard, nil))
	stateMu.Unlock()

	if w != nil {
		return w.Close()
	}
	return nil
}

// Info 记录普通运行信息。
func Info(msg string, args ...any) {
	stateMu.RLock()
	l := current
	stateMu.RUnlock()
	l.Info(msg, args...)
}

// Warn 记录可恢复的异常或降级行为。
func Warn(msg string, args ...any) {
	stateMu.RLock()
	l := current
	stateMu.RUnlock()
	l.Warn(msg, args...)
}

// Error 记录影响功能的错误。
func Error(msg string, args ...any) {
	stateMu.RLock()
	l := current
	stateMu.RUnlock()
	l.Error(msg, args...)
}

// rotatingWriter 是按大小轮转的日志写入器，并发安全。
type rotatingWriter struct {
	mu         sync.Mutex
	dir        string
	name       string
	maxBytes   int64
	maxBackups int
	file       *os.File
	size       int64
}

func (w *rotatingWriter) path() string {
	return filepath.Join(w.dir, w.name)
}

func (w *rotatingWriter) backupPath(index int) string {
	return filepath.Join(w.dir, fmt.Sprintf("%s.%d", w.name, index))
}

func (w *rotatingWriter) open() error {
	f, err := os.OpenFile(w.path(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if info, statErr := f.Stat(); statErr == nil {
		w.size = info.Size()
	} else {
		w.size = 0
	}
	w.file = f
	return nil
}

func (w *rotatingWriter) rotate() error {
	if w.file != nil {
		_ = w.file.Close()
		w.file = nil
	}
	// 从最旧的历史文件开始依次后移：.2 -> .3、.1 -> .2，最后当前文件 -> .1
	for i := w.maxBackups - 1; i >= 1; i-- {
		oldPath := w.backupPath(i)
		if _, err := os.Stat(oldPath); err != nil {
			continue
		}
		newPath := w.backupPath(i + 1)
		_ = os.Remove(newPath)
		_ = os.Rename(oldPath, newPath)
	}
	if w.maxBackups > 0 {
		_ = os.Remove(w.backupPath(1))
		_ = os.Rename(w.path(), w.backupPath(1))
	} else {
		_ = os.Remove(w.path())
	}
	w.size = 0
	return w.open()
}

func (w *rotatingWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.file == nil {
		if err := w.open(); err != nil {
			return 0, err
		}
	}
	if w.size > 0 && w.maxBytes > 0 && w.size+int64(len(p)) > w.maxBytes {
		if err := w.rotate(); err != nil {
			return 0, err
		}
	}
	n, err := w.file.Write(p)
	w.size += int64(n)
	return n, err
}

func (w *rotatingWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	err := w.file.Close()
	w.file = nil
	return err
}
