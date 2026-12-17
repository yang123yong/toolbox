package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"toolbox/internal/applog"
)

func TestReadTailLines(t *testing.T) {
	writeFile := func(t *testing.T, content string) *os.File {
		t.Helper()
		p := filepath.Join(t.TempDir(), "test.log")
		if err := os.WriteFile(p, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = f.Close() })
		return f
	}

	tests := []struct {
		name     string
		content  string
		maxLines int
		maxBytes int64
		want     string
	}{
		{name: "空文件", content: "", maxLines: 5, maxBytes: 1024, want: ""},
		{name: "行数不足", content: "a\nb\n", maxLines: 5, maxBytes: 1024, want: "a\nb"},
		{name: "只保留末尾行", content: "1\n2\n3\n4\n5\n", maxLines: 2, maxBytes: 1024, want: "4\n5"},
		{name: "CRLF 行尾", content: "a\r\nb\r\n", maxLines: 5, maxBytes: 1024, want: "a\nb"},
		{name: "无结尾换行", content: "a\nb", maxLines: 5, maxBytes: 1024, want: "a\nb"},
		{name: "超出字节上限时丢弃截断首行", content: "aaaa\nbbbb\ncccc\ndddd\n", maxLines: 10, maxBytes: 12, want: "cccc\ndddd"},
		{name: "多行全部保留", content: "a\nb\n", maxLines: 80, maxBytes: 1024, want: "a\nb"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := writeFile(t, tc.content)
			got, err := readTailLines(f, tc.maxLines, tc.maxBytes)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("readTailLines() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDiagnosticsInfoAndRecentLogs(t *testing.T) {
	_ = applog.Close()
	// 用 defer 而非 t.Cleanup：确保在 t.TempDir 清理目录前释放日志文件句柄（Windows 文件占用限制）。
	defer func() { _ = applog.Close() }()

	app := NewApp("", "", "")
	if info := app.GetDiagnosticsInfo(); info.LogPath != "" || info.LogDir != "" {
		t.Fatalf("未初始化日志时应返回空信息: %+v", info)
	}
	if logs, err := app.ReadRecentLogs(10); err != nil || logs != "" {
		t.Fatalf("未初始化日志时读取应返回空: %q, %v", logs, err)
	}
	if err := app.OpenLogDir(); err == nil {
		t.Fatal("未初始化日志时打开目录应返回错误")
	}

	dir := filepath.Join(t.TempDir(), "logs")
	if err := applog.Init(dir); err != nil {
		t.Fatal(err)
	}
	applog.Info("诊断测试日志", "marker", "first-line")
	applog.Warn("第二条测试日志")

	info := app.GetDiagnosticsInfo()
	wantPath := filepath.Join(dir, applog.FileName)
	if info.LogPath != wantPath || info.LogDir != dir {
		t.Fatalf("日志路径不符: %+v", info)
	}
	if !info.LogExists || info.LogSizeText == "" || info.LogUpdatedAt == "" {
		t.Fatalf("日志状态信息不完整: %+v", info)
	}

	// 模拟一份轮转历史文件，确认统计能识别
	if err := os.WriteFile(wantPath+".1", []byte("old log"), 0600); err != nil {
		t.Fatal(err)
	}
	info = app.GetDiagnosticsInfo()
	if info.RotatedCount != 1 || info.RotatedSize == "" {
		t.Fatalf("轮转日志统计异常: %+v", info)
	}

	logs, err := app.ReadRecentLogs(1)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logs, "第二条测试日志") || strings.Contains(logs, "first-line") {
		t.Fatalf("末尾行读取异常: %q", logs)
	}
	logs, err = app.ReadRecentLogs(50)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logs, "first-line") || !strings.Contains(logs, "第二条测试日志") {
		t.Fatalf("完整日志读取异常: %q", logs)
	}
}
