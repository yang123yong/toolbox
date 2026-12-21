package sshclient

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pkg/sftp"
)

func startTestSFTPServer(t *testing.T, root string) *sftp.Client {
	t.Helper()
	serverConn, clientConn := net.Pipe()
	srv, err := sftp.NewServer(serverConn, sftp.WithServerWorkingDirectory(root))
	if err != nil {
		t.Fatalf("创建测试 SFTP 服务端失败: %v", err)
	}
	go func() { _ = srv.Serve() }()
	client, err := sftp.NewClientPipe(clientConn, clientConn)
	if err != nil {
		_ = srv.Close()
		_ = serverConn.Close()
		_ = clientConn.Close()
		t.Fatalf("创建测试 SFTP 客户端失败: %v", err)
	}
	t.Cleanup(func() {
		_ = client.Close()
		_ = srv.Close()
		_ = serverConn.Close()
		_ = clientConn.Close()
	})
	return client
}

func TestCopyRemoteToLocal(t *testing.T) {
	data := bytes.Repeat([]byte("0123456789abcdef"), 12*1024) // 192KB，跨多个分块
	var dst bytes.Buffer
	var calls []int64
	transferred, err := copyRemoteToLocal(context.Background(), bytes.NewReader(data), &dst, int64(len(data)), func(got, total int64) {
		if total != int64(len(data)) {
			t.Errorf("进度回调 total 异常: %d", total)
		}
		calls = append(calls, got)
	})
	if err != nil {
		t.Fatalf("复制失败: %v", err)
	}
	if transferred != int64(len(data)) {
		t.Fatalf("写入字节数异常: %d", transferred)
	}
	if !bytes.Equal(dst.Bytes(), data) {
		t.Fatal("复制结果与原数据不一致")
	}
	if len(calls) < 2 || calls[0] != 0 || calls[len(calls)-1] != int64(len(data)) {
		t.Fatalf("进度回调序列异常: %v", calls)
	}
}

func TestCopyRemoteToLocalCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	reader := &cancelOnSecondRead{data: bytes.Repeat([]byte("x"), 4096), cancel: cancel}
	var dst bytes.Buffer
	transferred, err := copyRemoteToLocal(ctx, reader, &dst, 8192, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("取消后应返回 context.Canceled，实际: %v", err)
	}
	if transferred != 4096 || dst.Len() != 4096 {
		t.Fatalf("取消前已写入数据应保留，实际 transferred=%d len=%d", transferred, dst.Len())
	}

	// 已取消的上下文应在读取前直接中止
	canceledCtx, cancel2 := context.WithCancel(context.Background())
	cancel2()
	got, err := copyRemoteToLocal(canceledCtx, bytes.NewReader([]byte("abc")), &dst, 3, nil)
	if !errors.Is(err, context.Canceled) || got != 0 {
		t.Fatalf("已取消上下文应立即中止，实际 got=%d err=%v", got, err)
	}
}

func TestCopyRemoteToLocalUsesWriterTo(t *testing.T) {
	// 验证优先走源端 WriteTo（*sftp.File 依赖该路径启用并发分块读取）
	used := false
	src := &writerToReader{data: bytes.Repeat([]byte("abc"), 1000), used: &used}
	var dst bytes.Buffer
	written, err := copyRemoteToLocal(context.Background(), src, &dst, int64(len(src.data)), nil)
	if err != nil {
		t.Fatalf("复制失败: %v", err)
	}
	if !used {
		t.Fatal("应优先调用源端 WriteTo 以启用并发读取")
	}
	if written != int64(len(src.data)) || !bytes.Equal(dst.Bytes(), src.data) {
		t.Fatalf("复制结果异常: written=%d len=%d", written, dst.Len())
	}
}

func TestCopyRemoteToLocalWriteError(t *testing.T) {
	_, err := copyRemoteToLocal(context.Background(), bytes.NewReader([]byte("hello")), failingWriter{}, 5, nil)
	if err == nil || !strings.Contains(err.Error(), "写入失败") {
		t.Fatalf("写入失败应返回错误，实际: %v", err)
	}
}

func TestDownloadPercent(t *testing.T) {
	cases := []struct {
		transferred, total int64
		want               int
	}{
		{0, 0, 100},
		{0, 100, 0},
		{50, 100, 50},
		{100, 100, 100},
		{200, 100, 100},
		{1, 3, 33},
		{-1, 100, 0},
	}
	for _, c := range cases {
		if got := downloadPercent(c.transferred, c.total); got != c.want {
			t.Errorf("downloadPercent(%d, %d) = %d，期望 %d", c.transferred, c.total, got, c.want)
		}
	}
}

func TestDownloadRemoteFileStreaming(t *testing.T) {
	root := t.TempDir()
	payload := bytes.Repeat([]byte("abcdefgh"), 32*1024) // 256KB
	if err := os.WriteFile(filepath.Join(root, "sample.bin"), payload, 0600); err != nil {
		t.Fatalf("写入测试远程文件失败: %v", err)
	}
	if err := os.Mkdir(filepath.Join(root, "subdir"), 0755); err != nil {
		t.Fatalf("创建测试目录失败: %v", err)
	}
	client := startTestSFTPServer(t, root)

	localDir := t.TempDir()
	localPath := filepath.Join(localDir, "downloaded.bin")
	var lastTransferred, lastTotal int64
	written, err := downloadRemoteFile(context.Background(), client, "sample.bin", localPath, int64(len(payload)), func(got, total int64) {
		lastTransferred, lastTotal = got, total
	})
	if err != nil {
		t.Fatalf("流式下载失败: %v", err)
	}
	if written != int64(len(payload)) || lastTransferred != int64(len(payload)) || lastTotal != int64(len(payload)) {
		t.Fatalf("下载进度或字节数异常: written=%d last=%d/%d", written, lastTransferred, lastTotal)
	}
	got, err := os.ReadFile(localPath)
	if err != nil {
		t.Fatalf("读取本地文件失败: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatal("本地文件内容与远程不一致")
	}
	entries, err := os.ReadDir(localDir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "downloaded.bin" {
		t.Fatalf("不应残留临时文件: %v %v", entries, err)
	}

	// 空文件下载
	emptyRemote := filepath.Join(root, "empty.txt")
	if err := os.WriteFile(emptyRemote, nil, 0600); err != nil {
		t.Fatalf("写入空文件失败: %v", err)
	}
	emptyLocal := filepath.Join(localDir, "empty.txt")
	written, err = downloadRemoteFile(context.Background(), client, "empty.txt", emptyLocal, 0, nil)
	if err != nil || written != 0 {
		t.Fatalf("空文件下载异常: written=%d err=%v", written, err)
	}
	if info, err := os.Stat(emptyLocal); err != nil || info.Size() != 0 {
		t.Fatalf("空文件应存在且大小为 0: %v %v", info, err)
	}
}

func TestDownloadRemoteFileCancelKeepsExistingFile(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "big.bin"), bytes.Repeat([]byte("z"), 128*1024), 0600); err != nil {
		t.Fatalf("写入测试文件失败: %v", err)
	}
	client := startTestSFTPServer(t, root)

	localDir := t.TempDir()
	localPath := filepath.Join(localDir, "target.bin")
	if err := os.WriteFile(localPath, []byte("old-content"), 0600); err != nil {
		t.Fatalf("写入已有目标文件失败: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := downloadRemoteFile(ctx, client, "big.bin", localPath, 128*1024, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("取消下载应返回 context.Canceled，实际: %v", err)
	}
	got, err := os.ReadFile(localPath)
	if err != nil || string(got) != "old-content" {
		t.Fatalf("取消下载不应破坏已有目标文件: %q %v", got, err)
	}
	entries, err := os.ReadDir(localDir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "target.bin" {
		t.Fatalf("取消后不应残留临时文件: %v %v", entries, err)
	}
}

func TestSFTPDownloadToLocalValidation(t *testing.T) {
	tool := New()
	ctx := context.Background()

	if _, err := tool.sftpDownloadToLocal(nil, "missing", "/a"); err == nil {
		t.Fatal("空上下文应报错")
	}
	if _, err := tool.sftpDownloadToLocal(ctx, "missing", "/a"); err == nil {
		t.Fatal("会话不存在应报错")
	}

	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "file.txt"), []byte("data"), 0600); err != nil {
		t.Fatalf("写入测试文件失败: %v", err)
	}
	if err := os.Mkdir(filepath.Join(root, "subdir"), 0755); err != nil {
		t.Fatalf("创建测试目录失败: %v", err)
	}
	client := startTestSFTPServer(t, root)
	tool.mu.Lock()
	tool.sessions["s1"] = &SSHSession{ID: "s1", SFTPClient: client}
	tool.mu.Unlock()

	if _, err := tool.sftpDownloadToLocal(ctx, "s1", "  "); err == nil || !strings.Contains(err.Error(), "不能为空") {
		t.Fatalf("空路径应报错，实际: %v", err)
	}
	if _, err := tool.sftpDownloadToLocal(ctx, "s1", "subdir"); err == nil || !strings.Contains(err.Error(), "目录") {
		t.Fatalf("目录下载应被拒绝，实际: %v", err)
	}
	if _, err := tool.sftpDownloadToLocal(ctx, "s1", "missing.txt"); err == nil || !strings.Contains(err.Error(), "获取文件属性失败") {
		t.Fatalf("不存在文件应报错，实际: %v", err)
	}
}

func TestSFTPDownloadToLocalRunDispatch(t *testing.T) {
	tool := New()
	ctx := context.Background()
	if _, err := tool.Run(ctx, `{"action":"sftp_download_to_local","sessionId":"missing","path":"/a"}`); err == nil {
		t.Fatal("sftp_download_to_local 会话不存在应报错")
	}
	res, err := tool.Run(ctx, `{"action":"sftp_cancel_download","sessionId":"missing"}`)
	if err != nil {
		t.Fatalf("sftp_cancel_download 不应报错: %v", err)
	}
	m, ok := res.(map[string]any)
	if !ok || m["success"] != true {
		t.Fatalf("sftp_cancel_download 返回值异常: %#v", res)
	}
}

func TestSFTPCancelDownload(t *testing.T) {
	tool := New()
	if res, err := tool.sftpCancelDownload("missing"); err != nil || res["success"] != true {
		t.Fatalf("取消不存在下载不应报错: %v %v", res, err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	tool.mu.Lock()
	tool.downloadCancels["s1"] = cancel
	tool.mu.Unlock()
	if res, err := tool.sftpCancelDownload("s1"); err != nil || res["success"] != true {
		t.Fatalf("取消下载失败: %v %v", res, err)
	}
	if ctx.Err() != context.Canceled {
		t.Fatal("取消下载应触发上下文取消")
	}
	tool.mu.RLock()
	_, stillThere := tool.downloadCancels["s1"]
	tool.mu.RUnlock()
	if stillThere {
		t.Fatal("取消后应清理 downloadCancels 记录")
	}
}

type cancelOnSecondRead struct {
	data   []byte
	cancel context.CancelFunc
	reads  int
}

func (r *cancelOnSecondRead) Read(p []byte) (int, error) {
	r.reads++
	if r.reads == 1 {
		return copy(p, r.data), nil
	}
	r.cancel()
	return 0, context.Canceled
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("写入失败")
}

type writerToReader struct {
	data []byte
	used *bool
}

func (r *writerToReader) Read([]byte) (int, error) {
	return 0, errors.New("不应走顺序 Read")
}

func (r *writerToReader) WriteTo(w io.Writer) (int64, error) {
	*r.used = true
	n, err := w.Write(r.data)
	return int64(n), err
}
