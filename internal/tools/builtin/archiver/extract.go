package archiver

import (
	"archive/tar"
	"archive/zip"
	"compress/bzip2"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ExtractArchive 解压归档文件到指定目录，包含防御 Zip-Slip 路径逃逸检测
func ExtractArchive(archivePath, targetDir string, selectedFiles []string, overwrite bool) (*ExtractResult, error) {
	start := time.Now()

	// 确保目标解压目录存在
	cleanTarget, err := filepath.Abs(targetDir)
	if err != nil {
		return nil, fmt.Errorf("解析解压目标目录绝对路径失败: %w", err)
	}
	if err := os.MkdirAll(cleanTarget, 0755); err != nil {
		return nil, fmt.Errorf("创建解压目标目录失败: %w", err)
	}

	filterMap := make(map[string]bool)
	for _, f := range selectedFiles {
		filterMap[cleanArchivePath(f)] = true
	}

	format := detectFormat(archivePath)
	var extractedCount, skippedCount int

	switch format {
	case "zip":
		extractedCount, skippedCount, err = extractZip(archivePath, cleanTarget, filterMap, overwrite)
	case "tar", "tar.gz", "tar.bz2":
		extractedCount, skippedCount, err = extractTar(archivePath, cleanTarget, filterMap, overwrite, format)
	default:
		return nil, fmt.Errorf("不支持的解压格式: %s", format)
	}

	if err != nil {
		return nil, err
	}

	return &ExtractResult{
		ExtractedCount: extractedCount,
		SkippedCount:   skippedCount,
		TargetDir:      cleanTarget,
		DurationMs:     time.Since(start).Milliseconds(),
	}, nil
}

// sanitizeExtractPath 防御 Zip-Slip 漏洞：严格确保解压出的路径必须位于 targetDir 内部
func sanitizeExtractPath(targetDir, internalPath string) (string, error) {
	// 去除前导驱动器符、斜杠及空字符
	cleaned := cleanArchivePath(internalPath)
	if cleaned == "" || cleaned == "." {
		return "", fmt.Errorf("非法内部文件路径: %s", internalPath)
	}

	destPath := filepath.Join(targetDir, filepath.FromSlash(cleaned))
	destPath = filepath.Clean(destPath)

	targetPrefix := filepath.Clean(targetDir)
	if !strings.HasSuffix(targetPrefix, string(filepath.Separator)) {
		targetPrefix += string(filepath.Separator)
	}

	if !strings.HasPrefix(destPath, targetPrefix) && destPath != filepath.Clean(targetDir) {
		return "", fmt.Errorf("检测到 Zip-Slip 越权路径穿越攻击: %s", internalPath)
	}

	return destPath, nil
}

// extractZip 解压 ZIP 文件
func extractZip(archivePath, targetDir string, filter map[string]bool, overwrite bool) (int, int, error) {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return 0, 0, fmt.Errorf("打开 ZIP 归档失败: %w", err)
	}
	defer zr.Close()

	var extracted, skipped int

	for _, f := range zr.File {
		cleanName := cleanArchivePath(f.Name)
		if cleanName == "" {
			continue
		}

		// 若指定了挑选文件，则判断是否匹配选中的文件或其父目录
		if len(filter) > 0 && !isSelected(cleanName, filter) {
			continue
		}

		destPath, err := sanitizeExtractPath(targetDir, cleanName)
		if err != nil {
			return extracted, skipped, err
		}

		if f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/") {
			if err := os.MkdirAll(destPath, 0755); err != nil {
				return extracted, skipped, fmt.Errorf("创建目录失败 [%s]: %w", destPath, err)
			}
			continue
		}

		// 确保其父目录存在
		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return extracted, skipped, fmt.Errorf("创建父目录失败: %w", err)
		}

		// 检查目标文件是否已存在
		if _, err := os.Stat(destPath); err == nil && !overwrite {
			skipped++
			continue
		}

		rc, err := f.Open()
		if err != nil {
			return extracted, skipped, fmt.Errorf("读取压缩包条目失败 [%s]: %w", f.Name, err)
		}

		outFile, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode()&0777)
		if err != nil {
			rc.Close()
			return extracted, skipped, fmt.Errorf("写入文件失败 [%s]: %w", destPath, err)
		}

		_, copyErr := io.Copy(outFile, rc)
		rc.Close()
		outFile.Close()
		if copyErr != nil {
			return extracted, skipped, fmt.Errorf("解压流复制失败 [%s]: %w", destPath, copyErr)
		}

		// 还原修改时间
		_ = os.Chtimes(destPath, f.Modified, f.Modified)
		extracted++
	}

	return extracted, skipped, nil
}

// extractTar 解压 TAR / TAR.GZ / TAR.BZ2 文件
func extractTar(archivePath, targetDir string, filter map[string]bool, overwrite bool, format string) (int, int, error) {
	file, err := os.Open(archivePath)
	if err != nil {
		return 0, 0, fmt.Errorf("打开归档文件失败: %w", err)
	}
	defer file.Close()

	var reader io.Reader = file
	if format == "tar.gz" {
		gr, err := gzip.NewReader(file)
		if err != nil {
			return 0, 0, fmt.Errorf("解压 GZIP 数据流失败: %w", err)
		}
		defer gr.Close()
		reader = gr
	} else if format == "tar.bz2" {
		reader = bzip2.NewReader(file)
	}

	tr := tar.NewReader(reader)
	var extracted, skipped int

	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return extracted, skipped, fmt.Errorf("读取 TAR 节点失败: %w", err)
		}

		cleanName := cleanArchivePath(header.Name)
		if cleanName == "" {
			continue
		}

		if len(filter) > 0 && !isSelected(cleanName, filter) {
			continue
		}

		destPath, err := sanitizeExtractPath(targetDir, cleanName)
		if err != nil {
			return extracted, skipped, err
		}

		if header.Typeflag == tar.TypeDir || strings.HasSuffix(header.Name, "/") {
			if err := os.MkdirAll(destPath, 0755); err != nil {
				return extracted, skipped, fmt.Errorf("创建目录失败 [%s]: %w", destPath, err)
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return extracted, skipped, fmt.Errorf("创建父目录失败: %w", err)
		}

		if _, err := os.Stat(destPath); err == nil && !overwrite {
			skipped++
			continue
		}

		outFile, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, os.FileMode(header.Mode)&0777)
		if err != nil {
			return extracted, skipped, fmt.Errorf("写入文件失败 [%s]: %w", destPath, err)
		}

		_, copyErr := io.Copy(outFile, tr)
		outFile.Close()
		if copyErr != nil {
			return extracted, skipped, fmt.Errorf("解压流复制失败 [%s]: %w", destPath, copyErr)
		}

		_ = os.Chtimes(destPath, header.ModTime, header.ModTime)
		extracted++
	}

	return extracted, skipped, nil
}

// isSelected 判断条目是否被选中，支持目录前缀包含匹配
func isSelected(cleanPath string, filter map[string]bool) bool {
	if filter[cleanPath] {
		return true
	}
	for sel := range filter {
		if strings.HasPrefix(cleanPath, sel+"/") {
			return true
		}
	}
	return false
}

