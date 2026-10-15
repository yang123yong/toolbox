package quicknotepad

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// exportZip 打包导出随手记为 Zip。
func (t *Tool) exportZip() (any, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)

	err := filepath.WalkDir(t.baseDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || path == t.baseDir {
			return nil
		}
		rel, err := filepath.Rel(t.baseDir, path)
		if err != nil {
			return nil
		}
		if strings.HasPrefix(filepath.Base(path), ".") {
			return nil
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
		content, _ := os.ReadFile(path)
		_, err = w.Write(content)
		return err
	})

	if err != nil {
		return nil, fmt.Errorf("生成压缩包失败: %w", err)
	}

	_ = zw.Close()
	b64Str := base64.StdEncoding.EncodeToString(buf.Bytes())

	return map[string]string{
		"filename": fmt.Sprintf("quicknotepad_export_%s.zip", time.Now().Format("20060102_150405")),
		"base64":   b64Str,
	}, nil
}

// importFile 导入外部文件。
func (t *Tool) importFile(parentID string, name string, content string) (StorageData, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	cleanName := sanitizeFilename(name)
	if !strings.Contains(cleanName, ".") {
		cleanName += ".txt"
	}

	relDir := ""
	if parentID != "" {
		relDir = parentID
	}

	targetRel := filepath.Join(relDir, cleanName)
	targetAbs := filepath.Join(t.baseDir, targetRel)

	_ = os.MkdirAll(filepath.Dir(targetAbs), 0755)
	_ = os.WriteFile(targetAbs, []byte(content), 0644)

	return t.scanAndBuildTree(filepath.ToSlash(targetRel))
}

// openStorageFolder 在 Windows 文件资源管理器中定位并打开存储文件或目录。
func (t *Tool) openStorageFolder(nodeID string) (any, error) {
	absBase, err := filepath.Abs(t.baseDir)
	if err != nil {
		absBase = t.baseDir
	}
	_ = os.MkdirAll(absBase, 0755)

	targetPath := absBase
	if nodeID != "" {
		rel := filepath.FromSlash(nodeID)
		candidate := filepath.Join(absBase, rel)
		if _, err := os.Stat(candidate); err == nil {
			targetPath = candidate
		}
	}

	var cmd *exec.Cmd
	if targetPath != absBase {
		cmd = exec.Command("explorer", "/select,", targetPath)
	} else {
		cmd = exec.Command("explorer", targetPath)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("打开本地目录失败: %w", err)
	}
	return map[string]string{"path": targetPath}, nil
}
