package archiver

import (
	"archive/tar"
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
		"root.txt":             "Hello from root file!",
		"docs/readme.md":       "# Documentation\nThis is a readme.",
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

func TestGBKZipEncodingAndExtractTemp(t *testing.T) {
	tempDir := t.TempDir()
	zipPath := filepath.Join(tempDir, "0903gbk_archive.zip")

	// 1. 手动写入带有 GBK 编码目录名的 ZIP 包
	outFile, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("创建 ZIP 失败: %v", err)
	}

	zw := zip.NewWriter(outFile)
	// GBK 编码: "0903数据库/mes_boot.sql"
	// "数": 0xca 0xfd, "据": 0xbe 0xdd, "库": 0xbf 0xe2
	gbkName := "0903\xca\xfd\xbe\xdd\xbf\xe2/mes_boot.sql"
	h := &zip.FileHeader{
		Name:    gbkName,
		Method:  zip.Deflate,
		NonUTF8: true,
	}
	w, err := zw.CreateHeader(h)
	if err != nil {
		t.Fatalf("创建 GBK 条目失败: %v", err)
	}
	sqlContent := "CREATE TABLE `sys_user` (`id` int(11) NOT NULL);"
	if _, err := w.Write([]byte(sqlContent)); err != nil {
		t.Fatalf("写入内容失败: %v", err)
	}
	zw.Close()
	outFile.Close()

	// 2. 测试 InspectArchive 正确解码为 UTF-8 "0903数据库/mes_boot.sql"
	inspectRes, err := InspectArchive(zipPath)
	if err != nil {
		t.Fatalf("InspectArchive 失败: %v", err)
	}

	var foundDecodedEntry bool
	for _, e := range inspectRes.Entries {
		if strings.Contains(e.Path, "0903数据库/mes_boot.sql") {
			foundDecodedEntry = true
			if strings.Contains(e.Path, "\ufffd") {
				t.Fatalf("路径中包含 UTF-8 替换符乱码: %s", e.Path)
			}
		}
	}
	if !foundDecodedEntry {
		t.Fatalf("未成功将 GBK 路径解码为 0903数据库/mes_boot.sql, 实际条目: %+v", inspectRes.Entries)
	}

	// 3. 测试 ReadPreview 通过解码后的路径能准确读取
	prevRes, err := ReadPreview(zipPath, "0903数据库/mes_boot.sql")
	if err != nil {
		t.Fatalf("ReadPreview 无法找到解码后的文件: %v", err)
	}
	if prevRes.Content != sqlContent {
		t.Fatalf("ReadPreview 内容不匹配: %s", prevRes.Content)
	}

	// 4. 测试 ExtractSingleFileToTemp 临时解压为独立文件（供代码编辑器打开）
	singleRes, err := ExtractSingleFileToTemp(zipPath, "0903数据库/mes_boot.sql")
	if err != nil {
		t.Fatalf("ExtractSingleFileToTemp 失败: %v", err)
	}
	if singleRes.FileName != "mes_boot.sql" {
		t.Errorf("期望文件名 mes_boot.sql, 实际: %s", singleRes.FileName)
	}
	diskContent, err := os.ReadFile(singleRes.FilePath)
	if err != nil || string(diskContent) != sqlContent {
		t.Fatalf("临时解压文件内容错误: %v, content: %s", err, string(diskContent))
	}

	// 5. 测试 ActionExtractTemp 经由 Tool.Run 正常分发
	tool := New()
	runPayload, _ := json.Marshal(Payload{
		Action:       ActionExtractTemp,
		ArchivePath:  zipPath,
		InternalPath: "0903数据库/mes_boot.sql",
	})
	resAny, err := tool.Run(context.Background(), string(runPayload))
	if err != nil {
		t.Fatalf("ActionExtractTemp Run 调度失败: %v", err)
	}
	resObj, ok := resAny.(*SingleExtractResult)
	if !ok || resObj.FilePath == "" {
		t.Fatalf("调度返回类型不正确: %+v", resAny)
	}
}

func TestHardeningSymlinkBlockSelfCompressAndExactPreview(t *testing.T) {
	tempDir := t.TempDir()

	// 1. TAR 符号链接条目必须被拒绝，防止沙箱逃逸
	tarPath := filepath.Join(tempDir, "symlink.tar")
	tf, err := os.Create(tarPath)
	if err != nil {
		t.Fatalf("create tar failed: %v", err)
	}
	tw := tar.NewWriter(tf)
	if err := tw.WriteHeader(&tar.Header{
		Name:     "evil_link",
		Typeflag: tar.TypeSymlink,
		Linkname: "../secret.txt",
		Mode:     0777,
	}); err != nil {
		t.Fatalf("write tar symlink header failed: %v", err)
	}
	_ = tw.Close()
	_ = tf.Close()

	if _, err := ExtractArchive(tarPath, filepath.Join(tempDir, "out"), nil, true); err == nil {
		t.Fatal("expected tar symlink entry to be blocked")
	}

	// 2. 压缩包自我包含防护
	srcFile := filepath.Join(tempDir, "sample.zip")
	_ = os.WriteFile(srcFile, []byte("abc"), 0644)
	if _, err := CompressArchive(CompressOptions{
		ArchivePath: srcFile,
		SourcePaths: []string{srcFile},
		Format:      "zip",
	}); err == nil {
		t.Fatal("expected self-inclusion compression error")
	}

	// 3. ReadPreview 截断检测：小文件不应误判 truncated=true
	smallZip := filepath.Join(tempDir, "small.zip")
	zf, _ := os.Create(smallZip)
	zw := zip.NewWriter(zf)
	fw, _ := zw.Create("exact.txt")
	_, _ = fw.Write([]byte("exact content"))
	_ = zw.Close()
	_ = zf.Close()

	prev, err := ReadPreview(smallZip, "exact.txt")
	if err != nil || prev.Truncated || prev.Content != "exact content" {
		t.Fatalf("unexpected preview result: %+v err=%v", prev, err)
	}

	// 4. 大 SQL/文本文件应被快速安全截断至 256KB 且保持 UTF-8 边界完整，不被锁死
	bigZip := filepath.Join(tempDir, "big_sql.zip")
	bf, _ := os.Create(bigZip)
	bw := zip.NewWriter(bf)
	sfw, _ := bw.Create("0903数据库/mes_boot.sql")
	row := "INSERT INTO `t` VALUES ('中文测试内容');\n"
	bigSQL := strings.Repeat(row, (6*1024*1024)/len(row)+1)
	_, _ = sfw.Write([]byte(bigSQL))
	_ = bw.Close()
	_ = bf.Close()

	bigPrev, err := ReadPreviewWithContext(context.Background(), bigZip, "0903数据库/mes_boot.sql")
	if err != nil {
		t.Fatalf("large SQL preview failed: %v", err)
	}
	if !bigPrev.IsText || !bigPrev.Truncated {
		t.Fatalf("expected truncated text preview, got isText=%v truncated=%v", bigPrev.IsText, bigPrev.Truncated)
	}
	if int64(len(bigPrev.Content)) > maxTextPreviewBytes {
		t.Fatalf("preview content exceeds cap: %d > %d", len(bigPrev.Content), maxTextPreviewBytes)
	}
	if strings.Contains(bigPrev.Content, "\uFFFD") {
		t.Fatalf("truncated UTF-8 preview should not split multi-byte Chinese rune")
	}

	// 5. 上下文取消应能中断预览读取
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ReadPreviewWithContext(cancelCtx, bigZip, "0903数据库/mes_boot.sql"); err == nil {
		t.Fatal("expected error when preview context is canceled")
	}
}
