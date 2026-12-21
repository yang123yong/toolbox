package quicknotepad

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runNotepadAction(t *testing.T, tool *Tool, p Payload) (any, error) {
	t.Helper()
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	return tool.Run(context.Background(), string(raw))
}

func TestQuickNotepad_NewUpdateInfoAndErrors(t *testing.T) {
	tool := New()
	if tool.baseDir == "" || tool.trashDir == "" || tool.stateFile == "" {
		t.Fatalf("New 未初始化存储路径: %+v", tool)
	}
	if !strings.Contains(tool.baseDir, "quicknotepad") || !strings.Contains(tool.trashDir, "quicknotepad_trash") {
		t.Fatalf("New 存储路径异常: base=%q trash=%q", tool.baseDir, tool.trashDir)
	}
	if tool.initErr != nil {
		t.Logf("当前环境 userstore.Dir 初始化错误（仅记录）: %v", tool.initErr)
	}

	info := tool.Info()
	if info.ID != ToolID || info.DocPath == "" || info.Name == "" || info.Category == "" {
		t.Fatalf("Info 元数据异常: %+v", info)
	}

	root := filepath.Join(t.TempDir(), "store-root")
	tool.UpdateStorageDir(root)
	if tool.baseDir != filepath.Join(root, "quicknotepad") ||
		tool.trashDir != filepath.Join(root, "quicknotepad_trash") ||
		tool.stateFile != filepath.Join(root, "quicknotepad_state.json") {
		t.Fatalf("UpdateStorageDir 未更新路径: %+v", tool)
	}

	if _, err := tool.Run(context.Background(), "  "); err == nil {
		t.Fatal("空 payload 应报错")
	}
	if _, err := tool.Run(context.Background(), "{bad"); err == nil {
		t.Fatal("非法 JSON 应报错")
	}
	if _, err := runNotepadAction(t, tool, Payload{Action: "unknown"}); err == nil || !strings.Contains(err.Error(), "不支持的操作") {
		t.Fatalf("未知操作应报错，实际: %v", err)
	}

	broken := &Tool{initErr: os.ErrPermission, baseDir: filepath.Join(t.TempDir(), "notes")}
	if _, err := broken.Run(context.Background(), `{"action":"load"}`); err == nil || !strings.Contains(err.Error(), "初始化用户数据目录失败") {
		t.Fatalf("initErr 应阻止运行，实际: %v", err)
	}
}

func TestQuickNotepad_FilenameHelpers(t *testing.T) {
	if got := sanitizeFilename(` a\b/c:d*e?f"g<h>i|j `); got != "a_b_c_d_e_f_g_h_i_j" {
		t.Fatalf("sanitizeFilename = %q", got)
	}
	if got := sanitizeFilename("  hello.md  "); got != "hello.md" {
		t.Fatalf("sanitizeFilename 保留普通名称失败: %q", got)
	}

	invalid := []string{"", ".", "..", "name.", "name ", "a/b", "a\\b", "CON", "con.txt", "PRN", "AUX.md", "NUL", "COM1", "lpt9.log", "bad:name", "tab\tname"}
	for _, name := range invalid {
		if validName(name) {
			t.Errorf("validName(%q) 应为 false", name)
		}
	}
	valid := []string{"note.txt", "随手记.md", "a.b.c", "folder-1", "COM10", "console.txt"}
	for _, name := range valid {
		if !validName(name) {
			t.Errorf("validName(%q) 应为 true", name)
		}
	}
}

func TestQuickNotepad_ImportExportAndTrashFlow(t *testing.T) {
	tool, loaded := testNotebook(t)
	ctx := context.Background()

	// 导入普通文件（无扩展名自动补 .txt）
	impRes, err := runNotepadAction(t, tool, Payload{Action: ActionImportFile, Name: "hello", Content: "hello world"})
	if err != nil {
		t.Fatalf("import-file 失败: %v", err)
	}
	impData := impRes.(StorageData)
	foundHello := false
	for _, n := range impData.Nodes {
		if n.ID == "hello.txt" {
			foundHello = true
			if n.Content != "hello world" || n.Type != "file" {
				t.Fatalf("导入节点内容异常: %+v", n)
			}
		}
	}
	if !foundHello {
		t.Fatalf("未找到导入的 hello.txt: %+v", impData.Nodes)
	}
	if data, err := os.ReadFile(filepath.Join(tool.baseDir, "hello.txt")); err != nil || string(data) != "hello world" {
		t.Fatalf("导入文件未落盘: %v %q", err, data)
	}

	// 同名导入应拒绝
	if _, err := runNotepadAction(t, tool, Payload{Action: ActionImportFile, Name: "hello", Content: "dup"}); err == nil || !strings.Contains(err.Error(), "同名笔记已存在") {
		t.Fatalf("同名导入应报错，实际: %v", err)
	}
	// 非法名称
	if _, err := runNotepadAction(t, tool, Payload{Action: ActionImportFile, Name: "   ", Content: "x"}); err == nil {
		t.Fatal("空文件名应报错")
	}
	if _, err := runNotepadAction(t, tool, Payload{Action: ActionImportFile, Name: "CON", Content: "x"}); err == nil {
		t.Fatal("保留设备名应报错")
	}
	// 超过 8 MiB
	if _, err := runNotepadAction(t, tool, Payload{Action: ActionImportFile, Name: "big.txt", Content: strings.Repeat("a", 8*1024*1024+1)}); err == nil || !strings.Contains(err.Error(), "8 MiB") {
		t.Fatalf("超大文件应报错，实际: %v", err)
	}

	// 导入到子目录
	subDir := filepath.Join(tool.baseDir, "docs")
	if err := os.MkdirAll(subDir, 0700); err != nil {
		t.Fatal(err)
	}
	subRes, err := runNotepadAction(t, tool, Payload{Action: ActionImportFile, ParentID: "docs", Name: "note.md", Content: "# title"})
	if err != nil {
		t.Fatalf("导入子目录失败: %v", err)
	}
	foundSub := false
	for _, n := range subRes.(StorageData).Nodes {
		if n.ID == "docs/note.md" && n.ParentID == "docs" && n.Content == "# title" {
			foundSub = true
		}
	}
	if !foundSub {
		t.Fatalf("未找到子目录导入节点: %+v", subRes.(StorageData).Nodes)
	}

	// 导出 Zip 并校验内容
	zipRes, err := runNotepadAction(t, tool, Payload{Action: ActionExportZip})
	if err != nil {
		t.Fatalf("export-zip 失败: %v", err)
	}
	zm := zipRes.(map[string]string)
	if !strings.HasPrefix(zm["filename"], "quicknotepad_export_") || !strings.HasSuffix(zm["filename"], ".zip") {
		t.Fatalf("导出文件名异常: %q", zm["filename"])
	}
	rawZip, err := base64.StdEncoding.DecodeString(zm["base64"])
	if err != nil {
		t.Fatalf("导出内容不是合法 base64: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(rawZip), int64(len(rawZip)))
	if err != nil {
		t.Fatalf("导出内容不是合法 zip: %v", err)
	}
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
	}
	if !names["hello.txt"] || !names["docs/note.md"] || !names["docs/"] {
		t.Fatalf("zip 条目缺失: %v", names)
	}

	// 回收站：点文件应被忽略，正常项可扫描
	trashDir := tool.getTrashDir()
	if err := os.MkdirAll(trashDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(trashDir, ".hidden"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(trashDir, "123_restored.txt"), []byte("restored content"), 0600); err != nil {
		t.Fatal(err)
	}
	loadedRes, err := runNotepadAction(t, tool, Payload{Action: ActionLoad})
	if err != nil {
		t.Fatalf("load 失败: %v", err)
	}
	loadData := loadedRes.(StorageData)
	foundTrash := false
	for _, n := range loadData.Trash {
		if n.Name == ".hidden" {
			t.Fatal("回收站点文件不应被扫描")
		}
		if n.ID == "123_restored.txt" && n.InTrash && n.Type == "file" {
			foundTrash = true
		}
	}
	if !foundTrash {
		t.Fatalf("回收站未扫描到目标项: %+v", loadData.Trash)
	}

	// 还原回收站项
	restoredRes, err := runNotepadAction(t, tool, Payload{Action: ActionRestoreTrash, ID: "123_restored.txt"})
	if err != nil {
		t.Fatalf("restore-trash 失败: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(tool.baseDir, "restored.txt")); err != nil || string(data) != "restored content" {
		t.Fatalf("还原文件内容异常: %v %q", err, data)
	}
	restoredData := restoredRes.(StorageData)
	if len(restoredData.Nodes) == 0 {
		t.Fatalf("还原后树不应为空: %+v", restoredData)
	}

	// 还原异常路径：非法 ID / 无效原名 / 同名冲突
	if _, err := tool.restoreFromTrash("a/b"); err == nil || !strings.Contains(err.Error(), "回收站项目无效") {
		t.Fatalf("非法回收站 ID 应报错，实际: %v", err)
	}
	if err := os.WriteFile(filepath.Join(trashDir, "456_"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.restoreFromTrash("456_"); err == nil || !strings.Contains(err.Error(), "还原文件名无效") {
		t.Fatalf("无效原名应报错，实际: %v", err)
	}
	if err := os.WriteFile(filepath.Join(trashDir, "789_hello.txt"), []byte("dup"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.restoreFromTrash("789_hello.txt"); err == nil || !strings.Contains(err.Error(), "同名笔记已存在") {
		t.Fatalf("同名还原应报错，实际: %v", err)
	}

	// 彻底删除：revision 不匹配拒绝，匹配时删除并从展开/置顶状态清理
	if _, err := runNotepadAction(t, tool, Payload{Action: ActionHardDelete, ID: "restored.txt", Revision: "wrong"}); err == nil || !strings.Contains(err.Error(), "笔记已变化") {
		t.Fatalf("revision 不匹配应拒绝删除，实际: %v", err)
	}
	if _, err := runNotepadAction(t, tool, Payload{Action: ActionHardDelete, ID: "restored.txt"}); err == nil {
		t.Fatal("缺少 revision 应拒绝删除")
	}
	tool.expandedStates["restored.txt"] = true
	tool.pinnedStates["restored.txt"] = true
	freshRes, err := runNotepadAction(t, tool, Payload{Action: ActionLoad})
	if err != nil {
		t.Fatalf("hard-delete 前重新加载失败: %v", err)
	}
	freshRev := freshRes.(StorageData).Revision
	delRes, err := runNotepadAction(t, tool, Payload{Action: ActionHardDelete, ID: "restored.txt", Revision: freshRev})
	if err != nil {
		t.Fatalf("hard-delete 失败: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tool.baseDir, "restored.txt")); !os.IsNotExist(err) {
		t.Fatalf("彻底删除后文件仍存在: %v", err)
	}
	if tool.expandedStates["restored.txt"] || tool.pinnedStates["restored.txt"] {
		t.Fatal("彻底删除后应清理展开/置顶状态")
	}
	for _, n := range delRes.(StorageData).Nodes {
		if n.ID == "restored.txt" {
			t.Fatalf("删除后树中仍包含节点: %+v", n)
		}
	}

	// 清空回收站
	emptyRes, err := runNotepadAction(t, tool, Payload{Action: ActionEmptyTrash})
	if err != nil {
		t.Fatalf("empty-trash 失败: %v", err)
	}
	if !emptyRes.(map[string]bool)["success"] {
		t.Fatalf("empty-trash 返回异常: %+v", emptyRes)
	}
	entries, err := os.ReadDir(trashDir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("清空后回收站应为空: entries=%d err=%v", len(entries), err)
	}

	// 打开文件位置：越界路径在启动外部程序前即被拒绝
	if _, err := runNotepadAction(t, tool, Payload{Action: ActionOpenFolder, ID: "../escape"}); err == nil {
		t.Fatal("越界路径应报错")
	}
	_ = ctx
	_ = loaded
}
