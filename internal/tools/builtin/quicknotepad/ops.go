package quicknotepad

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"toolbox/internal/userstore"
)

// exportZip 打包导出随手记为 Zip。
func (t *Tool) exportZip() (any, error) {

	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)

	err := filepath.WalkDir(t.baseDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == t.baseDir {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("不能导出链接: %s", d.Name())
		}
		rel, err := filepath.Rel(t.baseDir, path)
		if err != nil {
			return err
		}

		relSlash := filepath.ToSlash(rel)
		if d.IsDir() {
			_, err = zw.Create(relSlash + "/")
			return err
		}

		w, err := zw.Create(relSlash)
		if err != nil {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		_, err = w.Write(content)
		return err
	})

	if err != nil {
		return nil, fmt.Errorf("生成压缩包失败: %w", err)
	}

	if err = zw.Close(); err != nil {
		return nil, err
	}
	b64Str := base64.StdEncoding.EncodeToString(buf.Bytes())

	return map[string]string{
		"filename": fmt.Sprintf("quicknotepad_export_%s.zip", time.Now().Format("20060102_150405")),
		"base64":   b64Str,
	}, nil
}

// importFile 导入外部文件。
func (t *Tool) importFile(parentID string, name string, content string) (StorageData, error) {

	cleanName := sanitizeFilename(name)
	if !validName(cleanName) {
		return StorageData{}, fmt.Errorf("导入文件名无效")
	}
	if !strings.Contains(cleanName, ".") {
		cleanName += ".txt"
	}

	relDir := ""
	if parentID != "" {
		relDir = parentID
	}

	targetRel := filepath.Join(relDir, cleanName)
	targetAbs, err := userstore.Resolve(t.baseDir, targetRel, false)
	if err != nil {
		return StorageData{}, err
	}
	if _, err = os.Stat(targetAbs); !os.IsNotExist(err) {
		return StorageData{}, fmt.Errorf("同名笔记已存在，请先重命名再导入")
	}
	if len(content) > 8*1024*1024 {
		return StorageData{}, fmt.Errorf("单个笔记不能超过 8 MiB")
	}
	if err = userstore.WriteFile(targetAbs, []byte(content), 0600); err != nil {
		return StorageData{}, err
	}

	return t.scanAndBuildTree(filepath.ToSlash(targetRel))
}

// openStorageFolder 在系统文件管理器中定位并打开存储文件或目录。
func (t *Tool) openStorageFolder(nodeID string) (any, error) {
	absBase, err := userstore.Resolve(t.baseDir, "", true)
	if err != nil {
		return nil, err
	}

	targetPath := absBase
	if nodeID != "" {
		candidate, err := userstore.Resolve(absBase, nodeID, false)
		if err != nil {
			return nil, err
		}
		if _, err := os.Stat(candidate); err == nil {
			targetPath = candidate
		}
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		if targetPath != absBase {
			cmd = exec.Command("explorer.exe", "/select,", targetPath)
		} else {
			cmd = exec.Command("explorer.exe", targetPath)
		}
	case "darwin":
		if targetPath != absBase {
			cmd = exec.Command("open", "-R", targetPath)
		} else {
			cmd = exec.Command("open", targetPath)
		}
	default:
		openDir := targetPath
		if info, statErr := os.Stat(targetPath); statErr == nil && !info.IsDir() {
			openDir = filepath.Dir(targetPath)
		}
		cmd = exec.Command("xdg-open", openDir)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("打开本地目录失败: %w", err)
	}
	return map[string]string{"path": targetPath}, nil
}
