package codeeditor

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestCodeEditor_ListDirectorySortsDirsFirst(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "zeta"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "AlphaDir"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "beta.txt"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Another.md"), []byte("abc"), 0644); err != nil {
		t.Fatal(err)
	}

	tool := New()
	payload, _ := json.Marshal(Payload{Action: ActionListDirectory, DirPath: dir})
	res, err := tool.Run(context.Background(), string(payload))
	if err != nil {
		t.Fatalf("list-directory 失败: %v", err)
	}
	result, ok := res.(*ListDirectoryResult)
	if !ok {
		t.Fatalf("返回类型异常: %T", res)
	}
	if result.Path != dir || result.Name != filepath.Base(dir) || result.Truncated {
		t.Fatalf("目录元信息异常: %+v", result)
	}

	wantNames := []string{"AlphaDir", "zeta", "Another.md", "beta.txt"}
	if len(result.Entries) != len(wantNames) {
		t.Fatalf("条目数量异常: got %d, want %d", len(result.Entries), len(wantNames))
	}
	for i, want := range wantNames {
		if result.Entries[i].Name != want {
			t.Fatalf("第 %d 项排序异常: got %q, want %q", i, result.Entries[i].Name, want)
		}
	}
	if !result.Entries[0].IsDir || !result.Entries[1].IsDir || result.Entries[2].IsDir || result.Entries[3].IsDir {
		t.Fatalf("IsDir 标记异常: %+v", result.Entries)
	}
	if result.Entries[3].Size != 5 {
		t.Fatalf("文件大小异常: %+v", result.Entries[3])
	}
	if result.Entries[0].Path != filepath.Join(dir, "AlphaDir") {
		t.Fatalf("子项路径异常: %q", result.Entries[0].Path)
	}
}

func TestCodeEditor_ListDirectoryErrors(t *testing.T) {
	tool := New()
	dir := t.TempDir()
	filePath := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(filePath, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := tool.listDirectory("  "); err == nil {
		t.Fatal("空路径应报错")
	}
	if _, err := tool.listDirectory(filepath.Join(dir, "missing-dir")); err == nil {
		t.Fatal("不存在的文件夹应报错")
	}
	if _, err := tool.listDirectory(filePath); err == nil {
		t.Fatal("传入文件路径应报错")
	}
}

func TestCodeEditor_ListDirectoryTruncatesLargeDirectory(t *testing.T) {
	dir := t.TempDir()
	total := MaxDirectoryEntries + 5
	for i := 0; i < total; i++ {
		name := fmt.Sprintf("f%04d.txt", i)
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}

	tool := New()
	result, err := tool.listDirectory(dir)
	if err != nil {
		t.Fatalf("listDirectory 失败: %v", err)
	}
	if len(result.Entries) != MaxDirectoryEntries {
		t.Fatalf("截断后条目数异常: got %d, want %d", len(result.Entries), MaxDirectoryEntries)
	}
	if !result.Truncated {
		t.Fatal("应标记 truncated = true")
	}
}

func TestCodeEditor_SelectFolderWithoutContext(t *testing.T) {
	tool := New()
	res, err := tool.selectFolder(nil, "")
	if err != nil {
		t.Fatalf("selectFolder 无上下文不应报错: %v", err)
	}
	if res["dirPath"] != "" {
		t.Fatalf("selectFolder 无上下文返回值异常: %#v", res)
	}
}
