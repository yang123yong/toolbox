package archiver

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/bzip2"
	"compress/gzip"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

const maxPreviewBytes = 5 * 1024 * 1024 // 最大预览 5MB

// ReadPreview 从压缩包中读取单个文件的预览内容（不解压落盘，内存流式读取）
func ReadPreview(archivePath, internalPath string) (*PreviewResult, error) {
	format := detectFormat(archivePath)
	cleanTarget := cleanArchivePath(internalPath)

	var data []byte
	var err error

	switch format {
	case "zip":
		data, err = readZipEntry(archivePath, cleanTarget)
	case "tar", "tar.gz", "tar.bz2":
		data, err = readTarEntry(archivePath, cleanTarget, format)
	default:
		return nil, fmt.Errorf("不支持的压缩格式: %s", format)
	}

	if err != nil {
		return nil, err
	}

	// 检查是否超出最大预览上限
	truncated := len(data) > maxPreviewBytes
	if truncated {
		data = data[:maxPreviewBytes]
	}

	ext := strings.ToLower(path.Ext(cleanTarget))
	isImage := isImageExtension(ext)
	mimeType := detectMimeType(cleanTarget, data)

	if isImage {
		if truncated {
			return &PreviewResult{
				Path:      cleanTarget,
				IsText:    false,
				IsImage:   false,
				MimeType:  mimeType,
				Content:   "",
				Size:      int64(len(data)),
				Truncated: true,
			}, nil
		}
		b64 := base64.StdEncoding.EncodeToString(data)
		dataURI := fmt.Sprintf("data:%s;base64,%s", mimeType, b64)
		return &PreviewResult{
			Path:      cleanTarget,
			IsText:    false,
			IsImage:   true,
			MimeType:  mimeType,
			Content:   dataURI,
			Size:      int64(len(data)),
			Truncated: false,
		}, nil
	}

	// 检查是否为文本
	isText := isTextContent(data, ext)
	if !isText {
		return &PreviewResult{
			Path:      cleanTarget,
			IsText:    false,
			IsImage:   false,
			MimeType:  mimeType,
			Content:   "",
			Size:      int64(len(data)),
			Truncated: truncated,
		}, nil
	}

	// 智能 UTF-8 / GBK 文本解码
	text := decodeText(data)

	return &PreviewResult{
		Path:      cleanTarget,
		IsText:    true,
		IsImage:   false,
		MimeType:  mimeType,
		Content:   text,
		Size:      int64(len(data)),
		Truncated: truncated,
	}, nil
}

// readZipEntry 从 ZIP 中读取单个条目字节
func readZipEntry(archivePath, target string) ([]byte, error) {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return nil, fmt.Errorf("打开 ZIP 归档失败: %w", err)
	}
	defer zr.Close()

	for _, f := range zr.File {
		if cleanArchivePath(decodeZipEntryName(f)) == target || cleanArchivePath(f.Name) == target {
			rc, err := f.Open()
			if err != nil {
				return nil, fmt.Errorf("打开条目失败: %w", err)
			}
			defer rc.Close()

			limitReader := io.LimitReader(rc, maxPreviewBytes+1)
			return io.ReadAll(limitReader)
		}
	}
	return nil, fmt.Errorf("未在压缩包中找到文件: %s", target)
}

// readTarEntry 从 TAR 中读取单个条目字节
func readTarEntry(archivePath, target, format string) ([]byte, error) {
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
			return nil, fmt.Errorf("读取 TAR 条目失败: %w", err)
		}

		if cleanArchivePath(decodeTarEntryName(header.Name)) == target || cleanArchivePath(header.Name) == target {
			limitReader := io.LimitReader(tr, maxPreviewBytes+1)
			return io.ReadAll(limitReader)
		}
	}

	return nil, fmt.Errorf("未在压缩包中找到文件: %s", target)
}

func isImageExtension(ext string) bool {
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".svg", ".webp", ".ico", ".bmp":
		return true
	default:
		return false
	}
}

func detectMimeType(fileName string, data []byte) string {
	ext := strings.ToLower(path.Ext(fileName))
	switch ext {
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".ico":
		return "image/x-icon"
	case ".json":
		return "application/json"
	case ".md":
		return "text/markdown"
	case ".html", ".htm":
		return "text/html"
	case ".css":
		return "text/css"
	case ".js":
		return "text/javascript"
	}

	if len(data) > 0 {
		return http.DetectContentType(data)
	}
	return "application/octet-stream"
}

func isTextContent(data []byte, ext string) bool {
	textExts := map[string]bool{
		".txt": true, ".log": true, ".md": true, ".json": true, ".xml": true,
		".html": true, ".htm": true, ".css": true, ".js": true, ".ts": true,
		".jsx": true, ".tsx": true, ".vue": true, ".go": true, ".py": true,
		".java": true, ".c": true, ".cpp": true, ".h": true, ".rs": true,
		".sql": true, ".sh": true, ".bat": true, ".ps1": true, ".yaml": true,
		".yml": true, ".toml": true, ".ini": true, ".conf": true, ".env": true,
	}
	if textExts[ext] {
		return true
	}

	// 嗅探前 512 字节是否包含空字节
	checkLen := len(data)
	if checkLen > 512 {
		checkLen = 512
	}
	for i := 0; i < checkLen; i++ {
		if data[i] == 0 {
			return false
		}
	}
	return true
}

func decodeText(data []byte) string {
	if utf8.Valid(data) {
		return string(data)
	}

	// 尝试 GBK 解码
	reader := transform.NewReader(bytes.NewReader(data), simplifiedchinese.GBK.NewDecoder())
	decoded, err := io.ReadAll(reader)
	if err == nil && utf8.Valid(decoded) {
		return string(decoded)
	}

	return string(data)
}
