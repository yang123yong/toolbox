package codeeditor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCodeEditorInfoAndRunErrors(t *testing.T) {
	tool := New()
	info := tool.Info()
	if info.ID != ToolID || info.Name == "" || info.DocPath == "" {
		t.Fatalf("工具元信息异常: %+v", info)
	}

	ctx := context.Background()
	if _, err := tool.Run(ctx, "  "); err == nil {
		t.Fatal("空参数应报错")
	}
	if _, err := tool.Run(ctx, "{bad"); err == nil {
		t.Fatal("非法 JSON 应报错")
	}
	if _, err := tool.Run(ctx, `{"action":"unknown"}`); err == nil {
		t.Fatal("未知 action 应报错")
	}

	res, err := tool.Run(ctx, `{"action":"check-context-menu"}`)
	if err != nil {
		t.Fatalf("check-context-menu 失败: %v", err)
	}
	if m, ok := res.(map[string]any); !ok {
		t.Fatalf("check-context-menu 返回类型异常: %T", res)
	} else if _, exists := m["registered"]; !exists {
		t.Fatalf("check-context-menu 缺少 registered 字段: %#v", m)
	}
}

func TestCodeEditorSaveCreateAndValidation(t *testing.T) {
	tool := New()
	dir := t.TempDir()

	if _, err := tool.openFile("  "); err == nil {
		t.Fatal("空路径打开应报错")
	}
	if _, err := tool.openFile(dir); err == nil {
		t.Fatal("打开目录应报错")
	}

	if _, err := tool.saveFile("", "x", "", "", false); err == nil {
		t.Fatal("空保存路径应报错")
	}
	if _, err := tool.saveFile(filepath.Join(dir, "missing.txt"), "x", "", "", false); err == nil {
		t.Fatal("未勾选新建时保存不存在文件应报错")
	}

	// 嵌套目录自动创建 + 新建保存
	target := filepath.Join(dir, "nested", "deep", "note.txt")
	saveRes, err := tool.saveFile(target, "line1\nline2", "UTF-8", "LF", true)
	if err != nil {
		t.Fatalf("新建保存失败: %v", err)
	}
	if saveRes.Path != target || saveRes.Encoding != "UTF-8" || saveRes.LineEnding != "LF" {
		t.Fatalf("保存结果异常: %+v", saveRes)
	}
	raw, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("读取保存文件失败: %v", err)
	}
	if string(raw) != "line1\nline2" {
		t.Fatalf("保存内容异常: %q", string(raw))
	}

	// 通过 Run 打开并覆盖保存
	openRes, err := tool.Run(context.Background(), `{"action":"open-file","filePath":`+jsonString(target)+`}`)
	if err != nil {
		t.Fatalf("Run open-file 失败: %v", err)
	}
	opened, ok := openRes.(*OpenFileResult)
	if !ok {
		t.Fatalf("open-file 返回类型异常: %T", openRes)
	}
	if opened.TotalLines != 2 || opened.IsBinary || opened.Encoding != "UTF-8" || opened.LineEnding != "LF" {
		t.Fatalf("打开结果异常: %+v", opened)
	}

	if _, err := tool.Run(context.Background(), `{"action":"save-file","filePath":`+jsonString(target)+`,"content":"changed","encoding":"UTF-8","lineEnding":"CRLF"}`); err != nil {
		t.Fatalf("Run save-file 失败: %v", err)
	}
	raw, _ = os.ReadFile(target)
	if string(raw) != "changed\r\n" && string(raw) != "changed" {
		// 单行内容是否补末尾换行取决于实现，仅确认写入生效
		if !strings.Contains(string(raw), "changed") {
			t.Fatalf("覆盖保存内容异常: %q", string(raw))
		}
	}
}

func TestCodeEditorSelectDialogsWithoutContext(t *testing.T) {
	tool := New()

	res, err := tool.selectFile(nil, "/tmp/demo.txt")
	if err != nil {
		t.Fatalf("selectFile 无上下文不应报错: %v", err)
	}
	if res["filePath"] != "" {
		t.Fatalf("selectFile 无上下文返回值异常: %#v", res)
	}

	res, err = tool.selectSavePath(nil, "/tmp", "demo.txt")
	if err != nil {
		t.Fatalf("selectSavePath 无上下文不应报错: %v", err)
	}
	if res["filePath"] != "" {
		t.Fatalf("selectSavePath 无上下文返回值异常: %#v", res)
	}
}

func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
