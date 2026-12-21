// Package sshclient: SFTP 流式下载到本地（原生保存对话框、进度事件、可取消）
package sshclient

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	posixpath "path"
	"path/filepath"
	"time"

	"github.com/pkg/sftp"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	// downloadChunkSize 顺序读取回退路径的复制块大小（*sftp.File 会走并发 WriteTo 路径）
	downloadChunkSize = 64 * 1024
	// downloadProgressInterval 进度事件最小发送间隔，避免大文件高频事件刷屏
	downloadProgressInterval = 100 * time.Millisecond
)

// progressWriter 包装本地写入器：在写入时检查取消并限频回报进度，同时不实现 ReaderFrom，
// 从而让 io.Copy 优先使用源端的 WriterTo（如 *sftp.File.WriteTo 的并发分块读取）
type progressWriter struct {
	ctx         context.Context
	dst         io.Writer
	total       int64
	transferred int64
	lastEmit    time.Time
	onProgress  func(transferred, total int64)
}

func (w *progressWriter) report(force bool) {
	if w.onProgress == nil {
		return
	}
	now := time.Now()
	if !force && !w.lastEmit.IsZero() && now.Sub(w.lastEmit) < downloadProgressInterval {
		return
	}
	w.lastEmit = now
	w.onProgress(w.transferred, w.total)
}

func (w *progressWriter) Write(p []byte) (int, error) {
	if err := w.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := w.dst.Write(p)
	if n > 0 {
		w.transferred += int64(n)
		w.report(false)
	}
	return n, err
}

// copyRemoteToLocal 流式复制远程数据到本地写入器，按时间间隔限频回报进度，ctx 取消时立即中止。
// 通过 io.Copy 触发 *sftp.File.WriteTo 的并发分块读取（pkg/sftp 默认最多 64 个在途请求），
// 显著提升高延迟链路的大文件吞吐；普通 io.Reader 自动退化为顺序读取。
func copyRemoteToLocal(ctx context.Context, src io.Reader, dst io.Writer, total int64, onProgress func(transferred, total int64)) (int64, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	pw := &progressWriter{
		ctx:        ctx,
		dst:        dst,
		total:      total,
		onProgress: onProgress,
	}
	pw.report(true)
	written, err := io.CopyBuffer(pw, src, make([]byte, downloadChunkSize))
	if err != nil {
		return pw.transferred, err
	}
	if err := ctx.Err(); err != nil {
		return pw.transferred, err
	}
	pw.transferred = written
	pw.report(true)
	return written, nil
}

// downloadRemoteFile 将远程文件流式写入本地临时文件，全部完成后原子替换目标路径；
// 中途取消或失败时清理临时文件，不破坏目标位置已有文件
func downloadRemoteFile(ctx context.Context, client *sftp.Client, remotePath, localPath string, total int64, onProgress func(transferred, total int64)) (int64, error) {
	remoteFile, err := client.Open(remotePath)
	if err != nil {
		return 0, fmt.Errorf("打开远程文件失败: %w", err)
	}
	defer remoteFile.Close()

	tmpFile, err := os.CreateTemp(filepath.Dir(localPath), ".toolbox-download-*")
	if err != nil {
		return 0, fmt.Errorf("创建本地临时文件失败: %w", err)
	}
	tmpPath := tmpFile.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmpPath)
		}
	}()

	written, copyErr := copyRemoteToLocal(ctx, remoteFile, tmpFile, total, onProgress)
	closeErr := tmpFile.Close()
	if copyErr != nil {
		return written, copyErr
	}
	if closeErr != nil {
		return written, fmt.Errorf("写入本地文件失败: %w", closeErr)
	}
	if err := os.Rename(tmpPath, localPath); err != nil {
		return written, fmt.Errorf("保存本地文件失败: %w", err)
	}
	committed = true
	return written, nil
}

func downloadPercent(transferred, total int64) int {
	if total <= 0 {
		return 100
	}
	percent := int(transferred * 100 / total)
	if percent < 0 {
		return 0
	}
	if percent > 100 {
		return 100
	}
	return percent
}

// sftpDownloadToLocal 弹出原生保存对话框，并将远程文件流式写入本地文件（无 50MB 限制，不经过 Base64）
func (t *Tool) sftpDownloadToLocal(ctx context.Context, sessionID string, path string) (map[string]any, error) {
	if ctx == nil {
		return nil, errors.New("上下文无效")
	}
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	cleanPath := normalizeRemotePath(path)
	if cleanPath == "" {
		return nil, errors.New("文件路径不能为空")
	}

	stat, err := client.Stat(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("获取文件属性失败: %w", err)
	}
	if stat.IsDir() {
		return nil, errors.New("目标是目录而非文件，暂不支持直接下载文件夹")
	}

	filename := stat.Name()
	if filename == "" || filename == "." || filename == "/" {
		filename = posixpath.Base(cleanPath)
	}
	total := stat.Size()

	selected, err := wailsRuntime.SaveFileDialog(ctx, wailsRuntime.SaveDialogOptions{
		Title:           "保存远程文件到本地",
		DefaultFilename: filename,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("选择保存路径失败: %w", err)
	}
	if selected == "" {
		return map[string]any{"cancelled": true}, nil
	}

	absSelected, err := filepath.Abs(selected)
	if err != nil {
		absSelected = selected
	}

	downloadCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	t.mu.Lock()
	t.downloadCancels[sessionID] = cancel
	t.mu.Unlock()
	defer func() {
		t.mu.Lock()
		delete(t.downloadCancels, sessionID)
		t.mu.Unlock()
	}()

	emitProgress := func(active bool, transferred, totalBytes int64) {
		wailsRuntime.EventsEmit(ctx, "sftp:download-progress:"+sessionID, map[string]any{
			"active":      active,
			"filename":    filename,
			"transferred": transferred,
			"total":       totalBytes,
			"percent":     downloadPercent(transferred, totalBytes),
		})
	}

	emitProgress(true, 0, total)

	var lastTransferred int64
	written, err := downloadRemoteFile(downloadCtx, client, cleanPath, absSelected, total, func(transferred, totalBytes int64) {
		lastTransferred = transferred
		emitProgress(true, transferred, totalBytes)
	})
	if err != nil {
		emitProgress(false, lastTransferred, total)
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || downloadCtx.Err() != nil {
			return map[string]any{
				"success":   false,
				"cancelled": true,
				"filename":  filename,
				"localPath": absSelected,
			}, nil
		}
		return nil, err
	}

	emitProgress(false, written, total)
	return map[string]any{
		"success":   true,
		"cancelled": false,
		"filename":  filename,
		"localPath": absSelected,
		"size":      written,
	}, nil
}

// sftpCancelDownload 取消当前会话进行中的流式下载
func (t *Tool) sftpCancelDownload(sessionID string) (map[string]any, error) {
	t.mu.Lock()
	cancel, ok := t.downloadCancels[sessionID]
	if ok && cancel != nil {
		cancel()
		delete(t.downloadCancels, sessionID)
	}
	t.mu.Unlock()
	return map[string]any{"success": true}, nil
}
