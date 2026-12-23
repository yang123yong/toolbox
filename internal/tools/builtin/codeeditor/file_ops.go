package codeeditor

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const MaxEditableFileSize = 50 * 1024 * 1024 // 50 MiB 保护上限

type OpenFileResult struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	Ext        string `json:"ext"`
	Content    string `json:"content"`
	Encoding   string `json:"encoding"`
	LineEnding string `json:"lineEnding"`
	Size       int64  `json:"size"`
	ModTime    string `json:"modTime"`
	ReadOnly   bool   `json:"readOnly"`
	IsBinary   bool   `json:"isBinary"`
	TotalLines int    `json:"totalLines"`
}

type SaveFileResult struct {
	Path       string `json:"path"`
	Size       int64  `json:"size"`
	ModTime    string `json:"modTime"`
	Encoding   string `json:"encoding"`
	LineEnding string `json:"lineEnding"`
}

func (t *Tool) openFile(filePath string) (*OpenFileResult, error) {
	cleanPath := filepath.Clean(strings.TrimSpace(filePath))
	if cleanPath == "" || cleanPath == "." {
		return nil, fmt.Errorf("文件路径不能为空")
	}

	info, err := os.Stat(cleanPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("文件不存在: %s", cleanPath)
		}
		return nil, fmt.Errorf("读取文件信息失败: %w", err)
	}

	if info.IsDir() {
		return nil, fmt.Errorf("目标路径为目录，请选择具体文件: %s", cleanPath)
	}

	if info.Size() > MaxEditableFileSize {
		return nil, fmt.Errorf("文件大小超过上限 (%.1f MB > 50 MB)，为防界面假死已拒绝加载", float64(info.Size())/(1024*1024))
	}

	raw, err := os.ReadFile(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}

	isBin := isBinaryContent(raw)
	content, detectedEncoding, _ := detectEncodingAndDecode(raw)
	// 换行符基于解码后的 UTF-8 文本统计，避免 UTF-16 的 0x00 字节导致 CRLF 被误判为 LF
	lineEnding := detectLineEnding([]byte(content))

	// 计算行数
	lineCount := strings.Count(content, "\n") + 1
	if len(content) == 0 {
		lineCount = 1
	}

	// 检查是否只读
	readOnly := false
	if file, err := os.OpenFile(cleanPath, os.O_WRONLY, 0666); err != nil {
		readOnly = true
	} else {
		_ = file.Close()
	}

	ext := strings.ToLower(filepath.Ext(cleanPath))

	return &OpenFileResult{
		Path:       cleanPath,
		Name:       filepath.Base(cleanPath),
		Ext:        ext,
		Content:    content,
		Encoding:   detectedEncoding,
		LineEnding: lineEnding,
		Size:       info.Size(),
		ModTime:    info.ModTime().Format("2006-01-02 15:04:05"),
		ReadOnly:   readOnly,
		IsBinary:   isBin,
		TotalLines: lineCount,
	}, nil
}

func (t *Tool) saveFile(filePath, content, encoding, lineEnding string, create bool) (*SaveFileResult, error) {
	cleanPath := filepath.Clean(strings.TrimSpace(filePath))
	if cleanPath == "" || cleanPath == "." {
		return nil, fmt.Errorf("保存路径不能为空")
	}

	// 如果文件不存在且未允许创建
	if _, err := os.Stat(cleanPath); os.IsNotExist(err) && !create {
		return nil, fmt.Errorf("目标文件不存在且未勾选新建: %s", cleanPath)
	}

	// 确保父目录存在
	parentDir := filepath.Dir(cleanPath)
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		return nil, fmt.Errorf("创建父目录失败: %w", err)
	}

	// 1. 应用换行符
	formattedContent := applyLineEnding(content, lineEnding)

	// 2. 编码转换
	data, err := encodeToTargetEncoding(formattedContent, encoding)
	if err != nil {
		return nil, err
	}

	// 3. 安全原子写入（先写同目录下临时文件再重命名，避免掉电或写入中途导致原文件损坏）
	writeMode := os.FileMode(0644)
	if existingInfo, statErr := os.Stat(cleanPath); statErr == nil {
		writeMode = existingInfo.Mode().Perm()
	}
	tmpFile, err := os.CreateTemp(parentDir, ".toolbox-save-*.tmp")
	if err != nil {
		// 降级为直接写入
		if err := os.WriteFile(cleanPath, data, writeMode); err != nil {
			return nil, fmt.Errorf("写入文件失败: %w", err)
		}
	} else {
		tmpPath := tmpFile.Name()
		if _, err := tmpFile.Write(data); err != nil {
			_ = tmpFile.Close()
			_ = os.Remove(tmpPath)
			return nil, fmt.Errorf("写入临时文件失败: %w", err)
		}
		_ = tmpFile.Close()
		_ = os.Chmod(tmpPath, writeMode)

		if err := os.Rename(tmpPath, cleanPath); err != nil {
			// Windows 上如果目标文件已存在或跨权限，尝试覆盖写
			_ = os.Remove(tmpPath)
			if err := os.WriteFile(cleanPath, data, writeMode); err != nil {
				return nil, fmt.Errorf("覆盖保存文件失败: %w", err)
			}
		}
	}

	info, statErr := os.Stat(cleanPath)
	var modTime string
	var size int64 = int64(len(data))
	if statErr == nil {
		modTime = info.ModTime().Format("2006-01-02 15:04:05")
		size = info.Size()
	} else {
		modTime = time.Now().Format("2006-01-02 15:04:05")
	}

	return &SaveFileResult{
		Path:       cleanPath,
		Size:       size,
		ModTime:    modTime,
		Encoding:   encoding,
		LineEnding: lineEnding,
	}, nil
}

func (t *Tool) selectFile(ctx context.Context, defaultPath string) (map[string]string, error) {
	var selected string
	var err error

	defaultDir := ""
	if defaultPath != "" {
		defaultDir = filepath.Dir(defaultPath)
	}

	if ctx != nil {
		selected, err = wailsRuntime.OpenFileDialog(ctx, wailsRuntime.OpenDialogOptions{
			DefaultDirectory: defaultDir,
			Title:            "选择要打开的代码或文本文件",
			Filters: []wailsRuntime.FileFilter{
				{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
				{DisplayName: "源代码文件 (*.go;*.js;*.ts;*.py;*.java;*.c;*.cpp)", Pattern: "*.go;*.js;*.ts;*.py;*.java;*.c;*.cpp"},
				{DisplayName: "文本与数据 (*.txt;*.md;*.json;*.xml;*.yaml;*.sql;*.log;*.ini)", Pattern: "*.txt;*.md;*.json;*.xml;*.yaml;*.sql;*.log;*.ini"},
			},
		})
	}

	if err != nil || selected == "" {
		return map[string]string{"filePath": ""}, nil
	}

	absSelected, _ := filepath.Abs(selected)
	return map[string]string{"filePath": absSelected}, nil
}

func (t *Tool) selectSavePath(ctx context.Context, defaultDir, defaultName string) (map[string]string, error) {
	var selected string
	var err error

	if ctx != nil {
		selected, err = wailsRuntime.SaveFileDialog(ctx, wailsRuntime.SaveDialogOptions{
			DefaultDirectory: defaultDir,
			DefaultFilename:  defaultName,
			Title:            "另存为文件",
			Filters: []wailsRuntime.FileFilter{
				{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
				{DisplayName: "文本文件 (*.txt)", Pattern: "*.txt"},
				{DisplayName: "Markdown 文档 (*.md)", Pattern: "*.md"},
				{DisplayName: "JSON 文件 (*.json)", Pattern: "*.json"},
			},
		})
	}

	if err != nil || selected == "" {
		return map[string]string{"filePath": ""}, nil
	}

	absSelected, _ := filepath.Abs(selected)
	return map[string]string{"filePath": absSelected}, nil
}
