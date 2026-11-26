package archiver

import (
	"context"
	"path/filepath"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// SelectArchiveFileDialog 弹出选择压缩包对话框
func (t *Tool) selectArchiveFile(ctx context.Context, defaultDir string) (map[string]string, error) {
	var selected string
	var err error

	if ctx != nil {
		selected, err = wailsRuntime.OpenFileDialog(ctx, wailsRuntime.OpenDialogOptions{
			DefaultDirectory: defaultDir,
			Title:            "选择压缩归档文件",
			Filters: []wailsRuntime.FileFilter{
				{DisplayName: "所有支持的压缩包 (*.zip;*.tar.gz;*.tgz;*.tar.bz2;*.tar)", Pattern: "*.zip;*.tar.gz;*.tgz;*.tar.bz2;*.tar"},
				{DisplayName: "ZIP 压缩包 (*.zip)", Pattern: "*.zip"},
				{DisplayName: "GZ / TAR 归档 (*.tar.gz;*.tgz;*.tar)", Pattern: "*.tar.gz;*.tgz;*.tar"},
				{DisplayName: "BZIP2 归档 (*.tar.bz2;*.tbz2)", Pattern: "*.tar.bz2;*.tbz2"},
				{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
			},
		})
	}

	if err != nil || selected == "" {
		return map[string]string{"filePath": ""}, nil
	}

	absSelected, _ := filepath.Abs(selected)
	return map[string]string{"filePath": absSelected}, nil
}

// selectDestDir 弹出选择解压目录对话框
func (t *Tool) selectDestDir(ctx context.Context, defaultDir string) (map[string]string, error) {
	var selected string
	var err error

	if ctx != nil {
		selected, err = wailsRuntime.OpenDirectoryDialog(ctx, wailsRuntime.OpenDialogOptions{
			DefaultDirectory: defaultDir,
			Title:            "选择解压目标文件夹",
		})
	}

	if err != nil || selected == "" {
		return map[string]string{"dirPath": ""}, nil
	}

	absSelected, _ := filepath.Abs(selected)
	return map[string]string{"dirPath": absSelected}, nil
}

// selectCompressSources 弹出选择待压缩文件或多文件对话框
func (t *Tool) selectCompressSources(ctx context.Context, defaultDir string) (map[string]interface{}, error) {
	var selected []string
	var err error

	if ctx != nil {
		selected, err = wailsRuntime.OpenMultipleFilesDialog(ctx, wailsRuntime.OpenDialogOptions{
			DefaultDirectory: defaultDir,
			Title:            "选择要打包压缩的文件（可多选）",
			Filters: []wailsRuntime.FileFilter{
				{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
			},
		})
	}

	if err != nil || len(selected) == 0 {
		return map[string]interface{}{"paths": []string{}}, nil
	}

	var absPaths []string
	for _, p := range selected {
		abs, _ := filepath.Abs(p)
		absPaths = append(absPaths, abs)
	}

	return map[string]interface{}{"paths": absPaths}, nil
}

// selectCompressDir 弹出选择待压缩文件夹对话框
func (t *Tool) selectCompressDir(ctx context.Context, defaultDir string) (map[string]string, error) {
	var selected string
	var err error

	if ctx != nil {
		selected, err = wailsRuntime.OpenDirectoryDialog(ctx, wailsRuntime.OpenDialogOptions{
			DefaultDirectory: defaultDir,
			Title:            "选择要打包压缩的文件夹",
		})
	}

	if err != nil || selected == "" {
		return map[string]string{"dirPath": ""}, nil
	}

	absSelected, _ := filepath.Abs(selected)
	return map[string]string{"dirPath": absSelected}, nil
}

// selectSaveArchive 弹出另存为新压缩包路径对话框
func (t *Tool) selectSaveArchive(ctx context.Context, defaultDir, defaultName, format string) (map[string]string, error) {
	var selected string
	var err error

	var filters []wailsRuntime.FileFilter
	switch format {
	case "tar.gz":
		filters = []wailsRuntime.FileFilter{
			{DisplayName: "TAR.GZ 归档 (*.tar.gz;*.tgz)", Pattern: "*.tar.gz;*.tgz"},
			{DisplayName: "ZIP 压缩包 (*.zip)", Pattern: "*.zip"},
			{DisplayName: "TAR 归档 (*.tar)", Pattern: "*.tar"},
		}
	case "tar":
		filters = []wailsRuntime.FileFilter{
			{DisplayName: "TAR 归档 (*.tar)", Pattern: "*.tar"},
			{DisplayName: "ZIP 压缩包 (*.zip)", Pattern: "*.zip"},
			{DisplayName: "TAR.GZ 归档 (*.tar.gz)", Pattern: "*.tar.gz"},
		}
	default:
		filters = []wailsRuntime.FileFilter{
			{DisplayName: "ZIP 压缩包 (*.zip)", Pattern: "*.zip"},
			{DisplayName: "TAR.GZ 归档 (*.tar.gz)", Pattern: "*.tar.gz"},
			{DisplayName: "TAR 归档 (*.tar)", Pattern: "*.tar"},
		}
	}
	filters = append(filters, wailsRuntime.FileFilter{DisplayName: "所有文件 (*.*)", Pattern: "*.*"})

	if ctx != nil {
		selected, err = wailsRuntime.SaveFileDialog(ctx, wailsRuntime.SaveDialogOptions{
			DefaultDirectory: defaultDir,
			DefaultFilename:  defaultName,
			Title:            "另存为压缩包",
			Filters:          filters,
		})
	}

	if err != nil || selected == "" {
		return map[string]string{"filePath": ""}, nil
	}

	absSelected, _ := filepath.Abs(selected)
	return map[string]string{"filePath": absSelected}, nil
}
