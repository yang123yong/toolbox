package archiver

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func writeTarArchive(t *testing.T, tarPath string, files map[string][]byte) {
	t.Helper()
	f, err := os.Create(tarPath)
	if err != nil {
		t.Fatalf("创建 TAR 失败: %v", err)
	}
	tw := tar.NewWriter(f)
	for name, data := range files {
		hdr := &tar.Header{
			Name:    name,
			Mode:    0644,
			Size:    int64(len(data)),
			ModTime: time.Now(),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("写入 TAR 头失败: %v", err)
		}
		if _, err := tw.Write(data); err != nil {
			t.Fatalf("写入 TAR 数据失败: %v", err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("关闭 TAR 失败: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("关闭文件失败: %v", err)
	}
}

func writeTarGzArchive(t *testing.T, tgzPath string, files map[string][]byte) {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	for name, data := range files {
		hdr := &tar.Header{Name: name, Mode: 0644, Size: int64(len(data)), ModTime: time.Now()}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("写入 TAR.GZ 头失败: %v", err)
		}
		if _, err := tw.Write(data); err != nil {
			t.Fatalf("写入 TAR.GZ 数据失败: %v", err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("关闭 TAR 失败: %v", err)
	}
	if err := gw.Close(); err != nil {
		t.Fatalf("关闭 GZIP 失败: %v", err)
	}
	if err := os.WriteFile(tgzPath, buf.Bytes(), 0644); err != nil {
		t.Fatalf("写入 TAR.GZ 文件失败: %v", err)
	}
}

func TestTarInspectExtractAndPreview(t *testing.T) {
	dir := t.TempDir()
	tarPath := filepath.Join(dir, "sample.tar")
	gbkText, err := simplifiedchinese.GBK.NewEncoder().Bytes([]byte("中文内容"))
	if err != nil {
		t.Fatalf("GBK 编码失败: %v", err)
	}
	pngData := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 0}
	writeTarArchive(t, tarPath, map[string][]byte{
		"docs/readme.md":  []byte("# Hello TAR\n"),
		"docs/gbk.txt":    gbkText,
		"assets/logo.png": pngData,
		"data/blob.bin":   {0, 1, 2, 3},
	})

	res, err := InspectArchive(tarPath)
	if err != nil {
		t.Fatalf("InspectArchive(tar) 失败: %v", err)
	}
	if res.Format != "TAR" || res.TotalFiles != 4 {
		t.Fatalf("TAR 检视结果异常: %+v", res)
	}

	// 文本预览
	prev, err := ReadPreview(tarPath, "docs/readme.md")
	if err != nil {
		t.Fatalf("TAR 文本预览失败: %v", err)
	}
	if !prev.IsText || !strings.Contains(prev.Content, "Hello TAR") || prev.MimeType != "text/markdown" {
		t.Fatalf("TAR 文本预览内容异常: %+v", prev)
	}

	// GBK 文本预览自动解码
	prev, err = ReadPreview(tarPath, "docs/gbk.txt")
	if err != nil {
		t.Fatalf("GBK 文本预览失败: %v", err)
	}
	if !prev.IsText || prev.Content != "中文内容" {
		t.Fatalf("GBK 文本预览解码异常: %+v", prev)
	}

	// 图片预览返回 data URI
	prev, err = ReadPreview(tarPath, "assets/logo.png")
	if err != nil {
		t.Fatalf("图片预览失败: %v", err)
	}
	if !prev.IsImage || !strings.HasPrefix(prev.Content, "data:image/png;base64,") {
		t.Fatalf("图片预览结果异常: %+v", prev)
	}

	// 二进制文件预览
	prev, err = ReadPreview(tarPath, "data/blob.bin")
	if err != nil {
		t.Fatalf("二进制预览失败: %v", err)
	}
	if prev.IsText || prev.IsImage {
		t.Fatalf("二进制文件不应识别为文本/图片: %+v", prev)
	}

	// 不存在的条目
	if _, err := ReadPreview(tarPath, "not-found.txt"); err == nil {
		t.Fatal("预览不存在条目应报错")
	}

	// 已取消的上下文
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ReadPreviewWithContext(ctx, tarPath, "docs/readme.md"); !errors.Is(err, context.Canceled) {
		t.Fatalf("取消上下文应返回 context.Canceled，实际: %v", err)
	}

	// 解压 TAR
	outDir := filepath.Join(dir, "out")
	ext, err := ExtractArchive(tarPath, outDir, nil, true)
	if err != nil {
		t.Fatalf("解压 TAR 失败: %v", err)
	}
	if ext.ExtractedCount != 4 {
		t.Fatalf("解压 TAR 文件数异常: %+v", ext)
	}
	if data, err := os.ReadFile(filepath.Join(outDir, "docs", "readme.md")); err != nil || string(data) != "# Hello TAR\n" {
		t.Fatalf("解压 TAR 内容异常: %q / %v", string(data), err)
	}
}

func TestTarGzInspectAndPreview(t *testing.T) {
	dir := t.TempDir()
	tgzPath := filepath.Join(dir, "sample.tar.gz")
	writeTarGzArchive(t, tgzPath, map[string][]byte{
		"nested/app.go": []byte("package main\n"),
	})

	res, err := InspectArchive(tgzPath)
	if err != nil {
		t.Fatalf("InspectArchive(tar.gz) 失败: %v", err)
	}
	if res.Format != "TAR.GZ" || res.TotalFiles != 1 {
		t.Fatalf("TAR.GZ 检视结果异常: %+v", res)
	}

	prev, err := ReadPreview(tgzPath, "nested/app.go")
	if err != nil {
		t.Fatalf("TAR.GZ 预览失败: %v", err)
	}
	if !prev.IsText || !strings.Contains(prev.Content, "package main") {
		t.Fatalf("TAR.GZ 预览内容异常: %+v", prev)
	}

	if _, err := ReadPreview(filepath.Join(dir, "missing.tar.gz"), "a.txt"); err == nil {
		t.Fatal("打开不存在归档应报错")
	}
}

func TestCompressUncompressedTarRoundTrip(t *testing.T) {
	dir := t.TempDir()
	srcDir := filepath.Join(dir, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatalf("创建源目录失败: %v", err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "a.txt"), []byte("tar content"), 0644); err != nil {
		t.Fatalf("写入源文件失败: %v", err)
	}
	tarOut := filepath.Join(dir, "out.tar")
	comp, err := CompressArchive(CompressOptions{
		ArchivePath:      tarOut,
		SourcePaths:      []string{srcDir},
		Format:           "tar",
		CompressionLevel: "store",
	})
	if err != nil {
		t.Fatalf("CompressArchive(tar) 失败: %v", err)
	}
	if comp.TotalFiles != 1 {
		t.Fatalf("TAR 压缩文件数异常: %+v", comp)
	}
	ins, err := InspectArchive(tarOut)
	if err != nil {
		t.Fatalf("检视生成的 TAR 失败: %v", err)
	}
	if ins.TotalFiles != 1 || ins.Format != "TAR" {
		t.Fatalf("生成 TAR 检视结果异常: %+v", ins)
	}
	if _, err := CompressArchive(CompressOptions{ArchivePath: filepath.Join(dir, "bad.rar"), SourcePaths: []string{srcDir}, Format: "rar"}); err == nil {
		t.Fatal("不支持的压缩格式应报错")
	}
}

func TestPreviewUnsupportedAndToolRunErrors(t *testing.T) {
	dir := t.TempDir()
	unknownPath := filepath.Join(dir, "sample.rar")
	if err := os.WriteFile(unknownPath, []byte("rar"), 0644); err != nil {
		t.Fatalf("写入文件失败: %v", err)
	}
	if _, err := ReadPreview(unknownPath, "a.txt"); err == nil {
		t.Fatal("不支持的预览格式应报错")
	}
	if _, err := InspectArchive(unknownPath); err == nil {
		t.Fatal("不支持的检视格式应报错")
	}
	if _, err := InspectArchive(dir); err == nil {
		t.Fatal("对目录检视应报错")
	}

	tool := New()
	ctx := context.Background()
	if _, err := tool.Run(ctx, "{bad"); err == nil {
		t.Fatal("非法 JSON 应报错")
	}
	if _, err := tool.Run(ctx, ""); err == nil {
		t.Fatal("空 action 应报错")
	}
	if _, err := tool.Run(ctx, `{"action":"unknown"}`); err == nil {
		t.Fatal("未知 action 应报错")
	}

	cases := []Payload{
		{Action: ActionInspect},
		{Action: ActionExtract, ArchivePath: "a.zip"},
		{Action: ActionExtract, TargetDir: "out"},
		{Action: ActionExtractTemp, ArchivePath: "a.zip"},
		{Action: ActionCompress, ArchivePath: "out.zip"},
		{Action: ActionCompress, SourcePaths: []string{"src"}},
		{Action: ActionReadPreview, ArchivePath: "a.zip"},
		{Action: ActionReadPreview, PreviewPath: "a.txt"},
	}
	for _, p := range cases {
		raw, _ := json.Marshal(p)
		if _, err := tool.Run(ctx, string(raw)); err == nil {
			t.Fatalf("参数缺失应报错: %+v", p)
		}
	}

	// 预览动作经 Run 分发
	tarPath := filepath.Join(dir, "run.tar")
	writeTarArchive(t, tarPath, map[string][]byte{"a.txt": []byte("ok")})
	raw, _ := json.Marshal(Payload{Action: ActionReadPreview, ArchivePath: tarPath, PreviewPath: "a.txt"})
	res, err := tool.Run(ctx, string(raw))
	if err != nil {
		t.Fatalf("Run read-preview 失败: %v", err)
	}
	prev, ok := res.(*PreviewResult)
	if !ok || !prev.IsText || prev.Content != "ok" {
		t.Fatalf("Run read-preview 返回异常: %#v", res)
	}

	// 无上下文时对话框动作安全返回空路径
	for _, fn := range []func() error{
		func() error { _, err := tool.selectArchiveFile(nil, ""); return err },
		func() error { _, err := tool.selectDestDir(nil, ""); return err },
		func() error { _, err := tool.selectCompressSources(nil, ""); return err },
		func() error { _, err := tool.selectCompressDir(nil, ""); return err },
		func() error { _, err := tool.selectSaveArchive(nil, "", "", "tar.gz"); return err },
	} {
		if err := fn(); err != nil {
			t.Fatalf("无上下文对话框不应报错: %v", err)
		}
	}
}
