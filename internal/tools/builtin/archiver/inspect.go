package archiver

import (
	"archive/tar"
	"archive/zip"
	"compress/bzip2"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path"
	"sort"
	"strings"
	"time"
)

// InspectArchive 检查并列出压缩包内的所有文件与目录
func InspectArchive(archivePath string) (*InspectResult, error) {
	info, err := os.Stat(archivePath)
	if err != nil {
		return nil, fmt.Errorf("无法访问归档文件: %w", err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("指定路径是一个目录而非归档文件: %s", archivePath)
	}

	format := detectFormat(archivePath)
	switch format {
	case "zip":
		return inspectZip(archivePath, info)
	case "tar", "tar.gz", "tar.bz2":
		return inspectTar(archivePath, info, format)
	default:
		return nil, fmt.Errorf("不支持的压缩格式: %s (当前支持 .zip, .tar, .tar.gz, .tgz, .tar.bz2, .tbz2)", format)
	}
}

// detectFormat 根据扩展名嗅探压缩格式
func detectFormat(filePath string) string {
	lower := strings.ToLower(filePath)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		return "zip"
	case strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
		return "tar.gz"
	case strings.HasSuffix(lower, ".tar.bz2"), strings.HasSuffix(lower, ".tbz2"):
		return "tar.bz2"
	case strings.HasSuffix(lower, ".tar"):
		return "tar"
	default:
		return "unknown"
	}
}

// inspectZip 检视 ZIP 归档文件
func inspectZip(archivePath string, fi os.FileInfo) (*InspectResult, error) {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return nil, fmt.Errorf("打开 ZIP 归档失败: %w", err)
	}
	defer zr.Close()

	var entries []ArchiveEntry
	var totalUncompressed int64
	var totalCompressed int64
	dirSet := make(map[string]bool)

	for _, f := range zr.File {
		decodedName := decodeZipEntryName(f)
		cleanPath := cleanArchivePath(decodedName)
		if cleanPath == "" || cleanPath == "." {
			continue
		}

		isDir := f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/") || strings.HasSuffix(decodedName, "/")
		if isDir {
			cleanPath = strings.TrimSuffix(cleanPath, "/")
			dirSet[cleanPath] = true
		} else {
			// 自动提取隐式父级目录
			ensureParentDirs(cleanPath, dirSet)
		}

		parent := path.Dir(cleanPath)
		if parent == "." {
			parent = ""
		}

		crcStr := ""
		if !isDir && f.CRC32 != 0 {
			crcStr = fmt.Sprintf("%08X", f.CRC32)
		}

		modTime := f.Modified.Format("2006-01-02 15:04:05")

		uncompressed := int64(f.UncompressedSize64)
		compressed := int64(f.CompressedSize64)
		if !isDir {
			totalUncompressed += uncompressed
			totalCompressed += compressed
		}

		entries = append(entries, ArchiveEntry{
			Path:       cleanPath,
			Name:       path.Base(cleanPath),
			ParentDir:  parent,
			IsDir:      isDir,
			Size:       uncompressed,
			PackedSize: compressed,
			ModTime:    modTime,
			CRC32:      crcStr,
		})
	}

	// 补全由于打压缩包时未显式声明的中间目录
	entries = appendMissingDirs(entries, dirSet)

	// 按目录在前、文件名排序
	sortEntries(entries)

	var fileCount, dirCount int
	for _, e := range entries {
		if e.IsDir {
			dirCount++
		} else {
			fileCount++
		}
	}

	ratio := calculateRatio(totalCompressed, totalUncompressed)

	return &InspectResult{
		ArchivePath:      archivePath,
		Format:           "ZIP",
		TotalFiles:       fileCount,
		TotalDirs:        dirCount,
		UncompressedSize: totalUncompressed,
		CompressedSize:   fi.Size(),
		Ratio:            ratio,
		Entries:          entries,
	}, nil
}

// inspectTar 检视 TAR / TAR.GZ / TAR.BZ2 归档文件
func inspectTar(archivePath string, fi os.FileInfo, format string) (*InspectResult, error) {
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
	var entries []ArchiveEntry
	var totalUncompressed int64
	dirSet := make(map[string]bool)

	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("读取 TAR 头部失败: %w", err)
		}

		decodedName := decodeTarEntryName(header.Name)
		cleanPath := cleanArchivePath(decodedName)
		if cleanPath == "" || cleanPath == "." {
			continue
		}

		isDir := header.Typeflag == tar.TypeDir || strings.HasSuffix(header.Name, "/") || strings.HasSuffix(decodedName, "/")
		if isDir {
			cleanPath = strings.TrimSuffix(cleanPath, "/")
			dirSet[cleanPath] = true
		} else {
			ensureParentDirs(cleanPath, dirSet)
			totalUncompressed += header.Size
		}

		parent := path.Dir(cleanPath)
		if parent == "." {
			parent = ""
		}

		modTime := header.ModTime.Format("2006-01-02 15:04:05")

		entries = append(entries, ArchiveEntry{
			Path:       cleanPath,
			Name:       path.Base(cleanPath),
			ParentDir:  parent,
			IsDir:      isDir,
			Size:       header.Size,
			PackedSize: header.Size, // TAR 未单独记录各文件压缩后大小
			ModTime:    modTime,
			CRC32:      "",
		})
	}

	entries = appendMissingDirs(entries, dirSet)
	sortEntries(entries)

	var fileCount, dirCount int
	for _, e := range entries {
		if e.IsDir {
			dirCount++
		} else {
			fileCount++
		}
	}

	ratio := calculateRatio(fi.Size(), totalUncompressed)

	return &InspectResult{
		ArchivePath:      archivePath,
		Format:           strings.ToUpper(format),
		TotalFiles:       fileCount,
		TotalDirs:        dirCount,
		UncompressedSize: totalUncompressed,
		CompressedSize:   fi.Size(),
		Ratio:            ratio,
		Entries:          entries,
	}, nil
}

// cleanArchivePath 统一规范压缩包内路径，消除斜杠歧义
func cleanArchivePath(raw string) string {
	raw = strings.ReplaceAll(raw, "\\", "/")
	raw = path.Clean(raw)
	raw = strings.TrimPrefix(raw, "/")
	return raw
}

// ensureParentDirs 递归记录所有祖先目录
func ensureParentDirs(filePath string, dirSet map[string]bool) {
	dir := path.Dir(filePath)
	for dir != "" && dir != "." {
		dirSet[dir] = true
		dir = path.Dir(dir)
	}
}

// appendMissingDirs 补齐缺失的目录对象
func appendMissingDirs(entries []ArchiveEntry, dirSet map[string]bool) []ArchiveEntry {
	existing := make(map[string]bool)
	for _, e := range entries {
		existing[e.Path] = true
	}

	nowStr := time.Now().Format("2006-01-02 15:04:05")
	for d := range dirSet {
		if !existing[d] {
			parent := path.Dir(d)
			if parent == "." {
				parent = ""
			}
			entries = append(entries, ArchiveEntry{
				Path:       d,
				Name:       path.Base(d),
				ParentDir:  parent,
				IsDir:      true,
				Size:       0,
				PackedSize: 0,
				ModTime:    nowStr,
				CRC32:      "",
			})
			existing[d] = true
		}
	}
	return entries
}

// sortEntries 排序规则：目录在前，同类型按名称字典序
func sortEntries(entries []ArchiveEntry) {
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir // 目录排在前面
		}
		return entries[i].Path < entries[j].Path
	})
}

// calculateRatio 计算压缩比或节约空间比例
func calculateRatio(compressed, uncompressed int64) string {
	if uncompressed <= 0 || compressed <= 0 {
		return "0.0%"
	}
	ratio := (1.0 - float64(compressed)/float64(uncompressed)) * 100.0
	if ratio < 0 {
		ratio = 0
	}
	return fmt.Sprintf("%.1f%%", ratio)
}

