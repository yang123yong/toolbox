package archiver

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/bzip2"
	"compress/gzip"
	"context"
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

const (
	maxTextPreviewBytes  = 256 * 1024      // 文本内联预览上限 256 KB，避免超大单节点文本阻塞 WebView 渲染与 IPC
	maxImagePreviewBytes = 5 * 1024 * 1024 // 图片内联预览上限 5 MB
)

type previewCtxReader struct {
	ctx context.Context
	r   io.Reader
}

func (pr *previewCtxReader) Read(p []byte) (int, error) {
	if pr.ctx != nil {
		if err := pr.ctx.Err(); err != nil {
			return 0, err
		}
	}
	return pr.r.Read(p)
}

// ReadPreview 从压缩包中读取单个文件的预览内容（不解压落盘，内存流式读取）
func ReadPreview(archivePath, internalPath string) (*PreviewResult, error) {
	return ReadPreviewWithContext(context.Background(), archivePath, internalPath)
}

// ReadPreviewWithContext 支持上下文取消的压缩包单文件流式预览读取
func ReadPreviewWithContext(ctx context.Context, archivePath, internalPath string) (*PreviewResult, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	format := detectFormat(archivePath)
	cleanTarget := cleanArchivePath(internalPath)
	ext := strings.ToLower(path.Ext(cleanTarget))
	isImage := isImageExtension(ext)

	limit := int64(maxTextPreviewBytes)
	if isImage {
		limit = int64(maxImagePreviewBytes)
	}

	var data []byte
	var oversizeFast bool
	var err error

	switch format {
	case "zip":
		data, oversizeFast, err = readZipEntry(ctx, archivePath, cleanTarget, limit, isImage)
	case "tar", "tar.gz", "tar.bz2":
		data, oversizeFast, err = readTarEntry(ctx, archivePath, cleanTarget, format, limit, isImage)
	default:
		return nil, fmt.Errorf("不支持的压缩格式: %s", format)
	}

	if err != nil {
		return nil, err
	}

	// 检查是否超出最大预览上限
	truncated := oversizeFast || int64(len(data)) > limit
	if int64(len(data)) > limit {
		data = data[:limit]
	}

	mimeType := detectMimeType(cleanTarget, data)

	if isImage {
		if truncated {
			return &PreviewResult{
				Path:         cleanTarget,
				IsText:       false,
				IsImage:      false,
				MimeType:     mimeType,
				Content:      "",
				Size:         int64(len(data)),
				PreviewLimit: limit,
				Truncated:    true,
			}, nil
		}
		b64 := base64.StdEncoding.EncodeToString(data)
		dataURI := fmt.Sprintf("data:%s;base64,%s", mimeType, b64)
		return &PreviewResult{
			Path:         cleanTarget,
			IsText:       false,
			IsImage:      true,
			MimeType:     mimeType,
			Content:      dataURI,
			Size:         int64(len(data)),
			PreviewLimit: limit,
			Truncated:    false,
		}, nil
	}

	// 检查是否为文本
	isText := isTextContent(data, ext)
	if !isText {
		return &PreviewResult{
			Path:         cleanTarget,
			IsText:       false,
			IsImage:      false,
			MimeType:     mimeType,
			Content:      "",
			Size:         int64(len(data)),
			PreviewLimit: limit,
			Truncated:    truncated,
		}, nil
	}

	if truncated {
		data = trimIncompleteUTF8Tail(data)
	}

	// 智能 UTF-8 / GBK 文本解码
	text := decodeText(data)

	return &PreviewResult{
		Path:         cleanTarget,
		IsText:       true,
		IsImage:      false,
		MimeType:     mimeType,
		Content:      text,
		Size:         int64(len(data)),
		PreviewLimit: limit,
		Truncated:    truncated,
	}, nil
}

// readZipEntry 从 ZIP 中读取单个条目字节（带长度上限与取消控制）
func readZipEntry(ctx context.Context, archivePath, target string, limit int64, skipIfOversize bool) ([]byte, bool, error) {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return nil, false, fmt.Errorf("打开 ZIP 归档失败: %w", err)
	}
	defer zr.Close()

	for _, f := range zr.File {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, false, err
			}
		}
		if cleanArchivePath(decodeZipEntryName(f)) == target || cleanArchivePath(f.Name) == target {
			if f.Flags&0x1 != 0 {
				return nil, false, fmt.Errorf("该文件已被密码加密，暂不支持在线预览")
			}
			if skipIfOversize && f.UncompressedSize64 > uint64(limit) {
				return nil, true, nil
			}
			rc, err := f.Open()
			if err != nil {
				return nil, false, fmt.Errorf("打开条目失败: %w", err)
			}
			data, readErr := io.ReadAll(io.LimitReader(&previewCtxReader{ctx: ctx, r: rc}, limit+1))
			_ = rc.Close()
			return data, false, readErr
		}
	}
	return nil, false, fmt.Errorf("未在压缩包中找到文件: %s", target)
}

// readTarEntry 从 TAR 中读取单个条目字节（带长度上限与取消控制）
func readTarEntry(ctx context.Context, archivePath, target, format string, limit int64, skipIfOversize bool) ([]byte, bool, error) {
	file, err := os.Open(archivePath)
	if err != nil {
		return nil, false, fmt.Errorf("打开归档文件失败: %w", err)
	}
	defer file.Close()

	var reader io.Reader = &previewCtxReader{ctx: ctx, r: file}
	if format == "tar.gz" {
		gr, err := gzip.NewReader(reader)
		if err != nil {
			return nil, false, fmt.Errorf("解压 GZIP 数据流失败: %w", err)
		}
		defer gr.Close()
		reader = &previewCtxReader{ctx: ctx, r: gr}
	} else if format == "tar.bz2" {
		reader = &previewCtxReader{ctx: ctx, r: bzip2.NewReader(reader)}
	}

	tr := tar.NewReader(reader)
	for {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, false, err
			}
		}
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, false, fmt.Errorf("读取 TAR 条目失败: %w", err)
		}

		if cleanArchivePath(decodeTarEntryName(header.Name)) == target || cleanArchivePath(header.Name) == target {
			if skipIfOversize && header.Size > limit {
				return nil, true, nil
			}
			data, readErr := io.ReadAll(io.LimitReader(&previewCtxReader{ctx: ctx, r: tr}, limit+1))
			return data, false, readErr
		}
	}

	return nil, false, fmt.Errorf("未在压缩包中找到文件: %s", target)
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

// trimIncompleteUTF8Tail 裁剪截断字节流末尾可能被腰斩的 UTF-8 多字节尾随序列（最多回退 3 字节）
func trimIncompleteUTF8Tail(data []byte) []byte {
	n := len(data)
	for trim := 1; trim <= 3 && trim <= n; trim++ {
		tailStart := n - trim
		b := data[tailStart]
		if b < 0x80 {
			break
		}
		if b >= 0xC0 {
			if !utf8.FullRune(data[tailStart:]) {
				return data[:tailStart]
			}
			break
		}
	}
	return data
}

func decodeText(data []byte) string {
	if utf8.Valid(data) {
		return string(data)
	}

	// 尝试 GB18030 / GBK 解码
	reader := transform.NewReader(bytes.NewReader(data), simplifiedchinese.GB18030.NewDecoder())
	decoded, err := io.ReadAll(reader)
	if err == nil && utf8.Valid(decoded) {
		return string(decoded)
	}

	return strings.ToValidUTF8(string(data), "\uFFFD")
}
