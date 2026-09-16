package quicknotepad

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestQuickNotepadToolRealFilesystem(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "quicknotepad_test_*")
	if err != nil {
		t.Fatalf("创建临时目录失败: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	testBaseDir := filepath.Join(tmpDir, "quicknotepad")
	testStateFile := filepath.Join(tmpDir, "state.json")

	tool := &Tool{
		baseDir:   testBaseDir,
		stateFile: testStateFile,
	}

	// 1. 测试 load (首次加载自动在磁盘生成 quicknotepad/新建目录/随手笔记.txt)
	res, err := tool.Run(context.Background(), `{"action":"load"}`)
	if err != nil {
		t.Fatalf("load 失败: %v", err)
	}
	data, ok := res.(StorageData)
	if !ok || len(data.Nodes) == 0 {
		t.Fatalf("load 返回数据格式错误: %+v", res)
	}

	// 验证磁盘根目录下真实建立了随手笔记文件与新建目录
	if _, err := os.Stat(filepath.Join(testBaseDir, "随手笔记.txt")); os.IsNotExist(err) {
		t.Fatalf("磁盘真实文件未创建")
	}

	// 2. 测试 save-all 在磁盘真实创建文件夹与文件
	payload := `{"action":"save-all", "activeId":"工作笔记/部署说明.txt", "nodes":[{"id":"folder-1","parentId":"","type":"folder","name":"工作笔记"},{"id":"file-1","parentId":"folder-1","type":"file","name":"部署说明.txt","content":"echo hello world"}]}`
	saveRes, err := tool.Run(context.Background(), payload)
	if err != nil {
		t.Fatalf("save-all 失败: %v", err)
	}
	savedData := saveRes.(StorageData)
	if len(savedData.Nodes) != 2 {
		t.Fatalf("save-all 结果异常: %+v", savedData)
	}

	// 验证磁盘上的真实结构：quicknotepad/工作笔记/部署说明.txt
	realFilePath := filepath.Join(testBaseDir, "工作笔记", "部署说明.txt")
	contentBytes, err := os.ReadFile(realFilePath)
	if err != nil || string(contentBytes) != "echo hello world" {
		t.Fatalf("磁盘真实文件写入内容不匹配, err: %v, content: %s", err, string(contentBytes))
	}

	// 3. 重新 load 验证直接从磁盘读取目录树
	loadRes, err := tool.Run(context.Background(), `{"action":"load"}`)
	if err != nil {
		t.Fatalf("重新 load 失败: %v", err)
	}
	loadedData := loadRes.(StorageData)
	if loadedData.ActiveID != "工作笔记/部署说明.txt" || len(loadedData.Nodes) != 2 {
		t.Fatalf("磁盘读取数据与保存不符: %+v", loadedData)
	}

	// 4. 测试 open-folder 操作
	folderRes, err := tool.Run(context.Background(), `{"action":"open-folder", "id":"工作笔记/部署说明.txt"}`)
	if err != nil {
		t.Fatalf("open-folder 失败: %v", err)
	}
	if folderRes == nil {
		t.Fatalf("open-folder 未返回目录结果")
	}
}
