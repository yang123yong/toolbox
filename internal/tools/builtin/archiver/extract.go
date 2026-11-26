package archiver

import (
	"archive/tar"
	"archive/zip"
	"compress/bzip2"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path"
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
	// 拦截含驱动器盘符的路径（如 C:\evil）
	if vol := filepath.VolumeName(internalPath); vol != "" {
		return "", fmt.Errorf("检测到 Zip-Slip 越权驱动器路径攻击: %s", internalPath)
	}

	// 去除前导驱动器符、斜杠及空字符
	cleaned := cleanArchivePath(internalPath)
	if cleaned == "" || cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("检测到 Zip-Slip 越权路径穿越攻击: %s", internalPath)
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

// normalizeExtractMode 确保解压出的文件对当前用户至少可读可写（避免部分 Windows ZIP 权限位为 0 导致只读无法打开）
func normalizeExtractMode(mode os.FileMode) os.FileMode {
	perm := mode.Perm()
	if perm == 0 {
		return 0644
	}
	return perm | 0600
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
		decodedName := decodeZipEntryName(f)
		cleanName := cleanArchivePath(decodedName)
		if cleanName == "" {
			continue
		}

		// 若指定了挑选文件，则判断是否匹配选中的文件或其父目录
		if len(filter) > 0 && !isSelected(cleanName, filter) && !isSelected(cleanArchivePath(f.Name), filter) {
			continue
		}

		destPath, err := sanitizeExtractPath(targetDir, cleanName)
		if err != nil {
			return extracted, skipped, err
		}

		if f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/") || strings.HasSuffix(decodedName, "/") {
			if err := os.MkdirAll(destPath, 0755); err != nil {
				return extracted, skipped, fmt.Errorf("创建目录失败 [%s]: %w", destPath, err)
			}
			continue
		}
		if f.Mode()&os.ModeSymlink != 0 {
			return extracted, skipped, fmt.Errorf("检测到不允许的符号链接条目 [%s]，已阻断解压", cleanName)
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

		outFile, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, normalizeExtractMode(f.Mode()))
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

		decodedName := decodeTarEntryName(header.Name)
		cleanName := cleanArchivePath(decodedName)
		if cleanName == "" {
			continue
		}

		if len(filter) > 0 && !isSelected(cleanName, filter) && !isSelected(cleanArchivePath(header.Name), filter) {
			continue
		}

		destPath, err := sanitizeExtractPath(targetDir, cleanName)
		if err != nil {
			return extracted, skipped, err
		}

		if header.Typeflag == tar.TypeDir || strings.HasSuffix(header.Name, "/") || strings.HasSuffix(decodedName, "/") {
			if err := os.MkdirAll(destPath, 0755); err != nil {
				return extracted, skipped, fmt.Errorf("创建目录失败 [%s]: %w", destPath, err)
			}
			continue
		}
		if header.Typeflag == tar.TypeSymlink || header.Typeflag == tar.TypeLink ||
			header.Typeflag == tar.TypeChar || header.Typeflag == tar.TypeBlock || header.Typeflag == tar.TypeFifo {
			return extracted, skipped, fmt.Errorf("检测到不允许的归档链接或特殊设备条目 [%s]，已阻断解压", cleanName)
		}

		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return extracted, skipped, fmt.Errorf("创建父目录失败: %w", err)
		}

		if _, err := os.Stat(destPath); err == nil && !overwrite {
			skipped++
			continue
		}

		outFile, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, normalizeExtractMode(os.FileMode(header.Mode)))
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

// ExtractSingleFileToTemp 将压缩包中的单个文件解压到系统临时目录，供代码编辑器直接打开
func ExtractSingleFileToTemp(archivePath, internalPath string) (*SingleExtractResult, error) {
	cleanTarget := cleanArchivePath(internalPath)
	if cleanTarget == "" || cleanTarget == "." {
		return nil, fmt.Errorf("无效的内部文件路径: %s", internalPath)
	}

	// 生成基于压缩包路径哈希的独立临时目录，避免重名冲突
	hashBytes := sha256.Sum256([]byte(archivePath))
	hashStr := fmt.Sprintf("%x", hashBytes[:6])
	tempDir := filepath.Join(os.TempDir(), "toolbox_preview", hashStr)
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return nil, fmt.Errorf("创建临时解压目录失败: %w", err)
	}

	destPath, err := sanitizeExtractPath(tempDir, cleanTarget)
	if err != nil {
		return nil, err
	}

	format := detectFormat(archivePath)
	switch format {
	case "zip":
		zr, err := zip.OpenReader(archivePath)
		if err != nil {
			return nil, fmt.Errorf("打开 ZIP 归档失败: %w", err)
		}
		defer zr.Close()

		for _, f := range zr.File {
			decodedName := decodeZipEntryName(f)
			if cleanArchivePath(decodedName) == cleanTarget || cleanArchivePath(f.Name) == cleanTarget {
				if f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/") || strings.HasSuffix(decodedName, "/") {
					return nil, fmt.Errorf("所选条目是目录，不支持直接作为代码文件打开")
				}
				if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
					return nil, fmt.Errorf("创建父目录失败: %w", err)
				}
				rc, err := f.Open()
				if err != nil {
					return nil, fmt.Errorf("读取压缩包条目失败: %w", err)
				}
				defer rc.Close()

				outFile, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, normalizeExtractMode(f.Mode()))
				if err != nil {
					return nil, fmt.Errorf("创建临时文件失败: %w", err)
				}
				size, copyErr := io.Copy(outFile, rc)
				outFile.Close()
				if copyErr != nil {
					return nil, fmt.Errorf("写入临时文件失败: %w", copyErr)
				}
				_ = os.Chtimes(destPath, f.Modified, f.Modified)
				return &SingleExtractResult{
					FilePath: destPath,
					FileName: path.Base(cleanTarget),
					Size:     size,
				}, nil
			}
		}

	case "tar", "tar.gz", "tar.bz2":
		file, err := os.Open(archivePath)
		if err != nil {
			return nil, fmt.Errorf("打开归档文件失败: %w", err)
		}
		defer file.Close()

		var reader io.Reader = file
		if format == "tar.gz" {
			gr, err := gzip.NewReader(file)
			if err != nil {
				return nil, fmt.Errorf("解压 GZIP 数据流失败: %w", err)
			}
			defer gr.Close()
			reader = gr
		} else if format == "tar.bz2" {
			reader = bzip2.NewReader(file)
		}

		tr := tar.NewReader(reader)
		for {
			header, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, fmt.Errorf("读取 TAR 节点失败: %w", err)
			}
			decodedName := decodeTarEntryName(header.Name)
			if cleanArchivePath(decodedName) == cleanTarget || cleanArchivePath(header.Name) == cleanTarget {
				if header.Typeflag == tar.TypeDir || strings.HasSuffix(header.Name, "/") || strings.HasSuffix(decodedName, "/") {
					return nil, fmt.Errorf("所选条目是目录，不支持直接作为代码文件打开")
				}
				if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
					return nil, fmt.Errorf("创建父目录失败: %w", err)
				}
				outFile, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, normalizeExtractMode(os.FileMode(header.Mode)))
				if err != nil {
					return nil, fmt.Errorf("创建临时文件失败: %w", err)
				}
				size, copyErr := io.Copy(outFile, tr)
				outFile.Close()
				if copyErr != nil {
					return nil, fmt.Errorf("写入临时文件失败: %w", copyErr)
				}
				_ = os.Chtimes(destPath, header.ModTime, header.ModTime)
				return &SingleExtractResult{
					FilePath: destPath,
					FileName: path.Base(cleanTarget),
					Size:     size,
				}, nil
			}
		}
	}

	return nil, fmt.Errorf("未在压缩包中找到文件: %s", internalPath)
}
