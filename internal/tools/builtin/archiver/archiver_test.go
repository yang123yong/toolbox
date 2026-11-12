package archiver

import (
	"archive/zip"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInspectAndExtractZip(t *testing.T) {
	tempDir := t.TempDir()
	zipPath := filepath.Join(tempDir, "test_archive.zip")

	// 1. 创建测试 ZIP 压缩包
	outFile, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("创建 ZIP 失败: %v", err)
	}

	zw := zip.NewWriter(outFile)
	files := map[string]string{
		"root.txt":            "Hello from root file!",
		"docs/readme.md":      "# Documentation\nThis is a readme.",
		"docs/sub/config.json": `{"version":"1.0.0"}`,
	}

	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("创建 ZIP 条目失败: %v", err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("写入 ZIP 条目失败: %v", err)
		}
	}
	zw.Close()
	outFile.Close()

	// 2. 测试 InspectArchive
	inspectRes, err := InspectArchive(zipPath)
	if err != nil {
		t.Fatalf("InspectArchive 失败: %v", err)
	}

	if inspectRes.TotalFiles != 3 {
		t.Errorf("期望文件数 3, 实际: %d", inspectRes.TotalFiles)
	}
	if inspectRes.Format != "ZIP" {
		t.Errorf("期望格式 ZIP, 实际: %s", inspectRes.Format)
	}

	// 验证包含自动补全的目录节点
	var foundDocs, foundDocsSub bool
	for _, e := range inspectRes.Entries {
		if e.Path == "docs" && e.IsDir {
			foundDocs = true
		}
		if e.Path == "docs/sub" && e.IsDir {
			foundDocsSub = true
		}
	}
	if !foundDocs || !foundDocsSub {
		t.Errorf("未正确生成父级目录结构节点: foundDocs=%v, foundDocsSub=%v", foundDocs, foundDocsSub)
	}

	// 3. 测试 ReadPreview
	previewRes, err := ReadPreview(zipPath, "root.txt")
	if err != nil {
		t.Fatalf("ReadPreview 失败: %v", err)
	}
	if !previewRes.IsText {
		t.Errorf("期望文本类型, 实际: %v", previewRes.IsText)
	}
	if previewRes.Content != "Hello from root file!" {
		t.Errorf("预览内容不匹配: %s", previewRes.Content)
	}

	// 4. 测试 ExtractArchive 全部解压
	extractDir := filepath.Join(tempDir, "extracted")
	extractRes, err := ExtractArchive(zipPath, extractDir, nil, true)
	if err != nil {
		t.Fatalf("ExtractArchive 失败: %v", err)
	}
	if extractRes.ExtractedCount != 3 {
		t.Errorf("期望解压文件数 3, 实际: %d", extractRes.ExtractedCount)
	}

	// 校验解压出的文件真实性
	readmeContent, err := os.ReadFile(filepath.Join(extractDir, "docs", "readme.md"))
	if err != nil {
		t.Fatalf("读取解压出的文件失败: %v", err)
	}
	if string(readmeContent) != "# Documentation\nThis is a readme." {
		t.Errorf("解压出的文件内容不一致: %s", string(readmeContent))
	}

	// 5. 测试选择性解压
	selectDir := filepath.Join(tempDir, "selected_extract")
	selectRes, err := ExtractArchive(zipPath, selectDir, []string{"root.txt"}, true)
	if err != nil {
		t.Fatalf("选择性解压失败: %v", err)
	}
	if selectRes.ExtractedCount != 1 {
		t.Errorf("期望选择性解压文件数 1, 实际: %d", selectRes.ExtractedCount)
	}
}

func TestZipSlipDefense(t *testing.T) {
	tempDir := t.TempDir()
	maliciousZipPath := filepath.Join(tempDir, "malicious.zip")

	// 构造恶意的包含 ../ 路径逃逸的 ZIP
	outFile, err := os.Create(maliciousZipPath)
	if err != nil {
		t.Fatalf("创建文件失败: %v", err)
	}
	zw := zip.NewWriter(outFile)

	// 恶意路径：尝试穿透到父级目录
	w, err := zw.Create("../../../evil_hacked.txt")
	if err != nil {
		t.Fatalf("创建条目失败: %v", err)
	}
	_, _ = w.Write([]byte("pwned"))
	zw.Close()
	outFile.Close()

	// 尝试解压到安全隔离沙箱目录
	targetDir := filepath.Join(tempDir, "safe_target")
	_, err = ExtractArchive(maliciousZipPath, targetDir, nil, true)

	if err == nil {
		t.Fatalf("Zip-Slip 攻击防御失败！预期拦截恶意路径穿透，但未报错")
	}

	if !strings.Contains(err.Error(), "Zip-Slip") {
		t.Errorf("未按预期提示 Zip-Slip 越权攻击错误: %v", err)
	}

	// 确认父级目录绝无恶意写入的文件
	escapedFile := filepath.Join(tempDir, "evil_hacked.txt")
	if _, statErr := os.Stat(escapedFile); statErr == nil {
		t.Fatalf("安全灾难：检测到恶意文件成功逃逸并写入了磁盘！路径: %s", escapedFile)
	}
}

func TestCompressArchiveFlow(t *testing.T) {
	tempDir := t.TempDir()

	// 准备待压缩的一批文件与目录
	srcDir := filepath.Join(tempDir, "source_folder")
	_ = os.MkdirAll(filepath.Join(srcDir, "sub_dir"), 0755)

	_ = os.WriteFile(filepath.Join(srcDir, "a.txt"), []byte("Content of A"), 0644)
	_ = os.WriteFile(filepath.Join(srcDir, "b.log"), []byte("Log lines in B"), 0644)
	_ = os.WriteFile(filepath.Join(srcDir, "sub_dir", "c.json"), []byte(`{"c":true}`), 0644)

	// 1. 打包为 ZIP
	zipOut := filepath.Join(tempDir, "output.zip")
	compRes, err := CompressArchive(CompressOptions{
		ArchivePath:      zipOut,
		SourcePaths:      []string{srcDir},
		Format:           "zip",
		CompressionLevel: "best",
	})
	if err != nil {
		t.Fatalf("CompressArchive (zip) 失败: %v", err)
	}
	if compRes.TotalFiles != 3 {
		t.Errorf("期望打包 3 个文件, 实际: %d", compRes.TotalFiles)
	}

	// 检查压缩出的 zip
	insRes, err := InspectArchive(zipOut)
	if err != nil {
		t.Fatalf("InspectArchive 生成的 zip 失败: %v", err)
	}
	if insRes.TotalFiles != 3 {
		t.Errorf("检视打包文件数期望 3, 实际: %d", insRes.TotalFiles)
	}

	// 2. 打包为 TAR.GZ
	tarGzOut := filepath.Join(tempDir, "output.tar.gz")
	compTarRes, err := CompressArchive(CompressOptions{
		ArchivePath:      tarGzOut,
		SourcePaths:      []string{srcDir},
		Format:           "tar.gz",
		CompressionLevel: "fast",
	})
	if err != nil {
		t.Fatalf("CompressArchive (tar.gz) 失败: %v", err)
	}
	if compTarRes.TotalFiles != 3 {
		t.Errorf("期望打包 3 个文件, 实际: %d", compTarRes.TotalFiles)
	}

	// 解压该 tar.gz 测试
	tarExtractDir := filepath.Join(tempDir, "extracted_tar")
	extTarRes, err := ExtractArchive(tarGzOut, tarExtractDir, nil, true)
	if err != nil {
		t.Fatalf("解压 tar.gz 失败: %v", err)
	}
	if extTarRes.ExtractedCount != 3 {
		t.Errorf("tar.gz 解压文件数期望 3, 实际: %d", extTarRes.ExtractedCount)
	}
}

func TestToolRunDispatch(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 验证 Info 元数据
	info := tool.Info()
	if info.ID != ToolID {
		t.Errorf("期望 ToolID %s, 实际: %s", ToolID, info.ID)
	}

	// 测试缺失参数的 Run 异常拦截
	payloadBytes, _ := json.Marshal(Payload{
		Action: ActionInspect,
	})
	_, err := tool.Run(ctx, string(payloadBytes))
	if err == nil {
		t.Fatalf("预期在缺失 archivePath 时报错，但成功返回")
	}
}
