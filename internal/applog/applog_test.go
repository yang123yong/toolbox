package applog

import (
	"os"
	"strings"
	"testing"
)

func TestRotatingWriterRotatesAndKeepsBackups(t *testing.T) {
	dir := t.TempDir()
	w := &rotatingWriter{dir: dir, name: FileName, maxBytes: 64, maxBackups: 2}
	if err := w.open(); err != nil {
		t.Fatalf("open: %v", err)
	}
	defer w.Close()

	line := strings.Repeat("a", 30) + "\n"
	for i := 0; i < 6; i++ {
		if _, err := w.Write([]byte(line)); err != nil {
			t.Fatalf("write %d: %v", i, err)
		}
	}

	// 至少产生一个历史备份
	if _, err := os.Stat(w.backupPath(1)); err != nil {
		t.Fatalf("期望存在轮转备份 %s: %v", w.backupPath(1), err)
	}
	// maxBackups=2 时不应出现 .3
	if _, err := os.Stat(w.backupPath(3)); !os.IsNotExist(err) {
		t.Fatalf("超出保留份数的备份不应存在: %s", w.backupPath(3))
	}
	// 当前文件不超过阈值（允许单条日志本身超限的情况，这里单条 31 字节）
	info, err := os.Stat(w.path())
	if err != nil {
		t.Fatalf("stat current: %v", err)
	}
	if info.Size() > w.maxBytes {
		t.Fatalf("当前日志文件超过阈值: %d > %d", info.Size(), w.maxBytes)
	}
}

func TestInitAndLogToFile(t *testing.T) {
	dir := t.TempDir()
	if err := Init(dir); err != nil {
		t.Fatalf("Init: %v", err)
	}
	Info("测试信息", "tool", "json-formatter")
	Warn("测试告警")
	Error("测试错误", "code", 42)

	path := Path()
	if path == "" {
		t.Fatal("初始化后 Path 不应为空")
	}
	if err := Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取日志失败: %v", err)
	}
	content := string(data)
	for _, want := range []string{"测试信息", "tool=json-formatter", "测试告警", "测试错误", "code=42"} {
		if !strings.Contains(content, want) {
			t.Fatalf("日志缺少 %q，实际内容:\n%s", want, content)
		}
	}
}

func TestUninitializedLoggerIsSilentNoop(t *testing.T) {
	if err := Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	Info("静默")
	Warn("静默")
	Error("静默")
	if Path() != "" {
		t.Fatalf("未初始化时 Path 应为空，实际 %q", Path())
	}
}
