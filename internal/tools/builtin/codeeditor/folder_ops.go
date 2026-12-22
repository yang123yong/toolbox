package codeeditor

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// MaxDirectoryEntries 单次列目录返回的最大条目数，防止超大目录一次性返回导致 IPC 与渲染卡顿
const MaxDirectoryEntries = 2000

type DirectoryEntry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size,omitempty"`
}

type ListDirectoryResult struct {
	Path      string           `json:"path"`
	Name      string           `json:"name"`
	Entries   []DirectoryEntry `json:"entries"`
	Truncated bool             `json:"truncated"`
}

func (t *Tool) selectFolder(ctx context.Context, defaultDir string) (map[string]string, error) {
	var selected string
	var err error

	if ctx != nil {
		selected, err = wailsRuntime.OpenDirectoryDialog(ctx, wailsRuntime.OpenDialogOptions{
			DefaultDirectory: strings.TrimSpace(defaultDir),
			Title:            "选择要打开的文件夹",
		})
	}

	if err != nil || selected == "" {
		return map[string]string{"dirPath": ""}, nil
	}

	absSelected, _ := filepath.Abs(selected)
	return map[string]string{"dirPath": absSelected}, nil
}

func (t *Tool) listDirectory(dirPath string) (*ListDirectoryResult, error) {
	cleanPath := filepath.Clean(strings.TrimSpace(dirPath))
	if cleanPath == "" || cleanPath == "." {
		return nil, fmt.Errorf("文件夹路径不能为空")
	}

	info, err := os.Stat(cleanPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("文件夹不存在: %s", cleanPath)
		}
		return nil, fmt.Errorf("读取文件夹信息失败: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("目标路径不是文件夹: %s", cleanPath)
	}

	rawEntries, err := os.ReadDir(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("读取文件夹失败: %w", err)
	}

	entries := make([]DirectoryEntry, 0, len(rawEntries))
	for _, entry := range rawEntries {
		item := DirectoryEntry{
			Name:  entry.Name(),
			Path:  filepath.Join(cleanPath, entry.Name()),
			IsDir: entry.IsDir(),
		}
		if !item.IsDir {
			if fileInfo, infoErr := entry.Info(); infoErr == nil {
				item.Size = fileInfo.Size()
			}
		}
		entries = append(entries, item)
	}

	// 文件夹在前、文件在后，同类按名称不区分大小写排序
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		li, lj := strings.ToLower(entries[i].Name), strings.ToLower(entries[j].Name)
		if li != lj {
			return li < lj
		}
		return entries[i].Name < entries[j].Name
	})

	truncated := false
	if len(entries) > MaxDirectoryEntries {
		entries = entries[:MaxDirectoryEntries]
		truncated = true
	}

	name := filepath.Base(cleanPath)
	if name == "." || name == string(filepath.Separator) || name == "" {
		name = cleanPath
	}

	return &ListDirectoryResult{
		Path:      cleanPath,
		Name:      name,
		Entries:   entries,
		Truncated: truncated,
	}, nil
}
