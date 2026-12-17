package quicknotepad

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"toolbox/internal/userstore"
)

func (t *Tool) getTrashDir() string {
	if t.trashDir != "" {
		return t.trashDir
	}
	if t.baseDir != "" {
		return filepath.Join(filepath.Dir(t.baseDir), "quicknotepad_trash")
	}
	return filepath.Join("data", "quicknotepad_trash")
}

// scanTrashDir 扫描回收站。
func (t *Tool) scanTrashDir() ([]Node, error) {
	trashNodes := make([]Node, 0)
	entries, err := os.ReadDir(t.getTrashDir())
	if err != nil {
		return nil, err
	}

	for _, e := range entries {
		if e.Type()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("回收站含不允许的链接: %s", e.Name())
		}
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		info, err := e.Info()
		modTime := time.Now().Format("2006-01-02 15:04:05")
		if err == nil {
			modTime = info.ModTime().Format("2006-01-02 15:04:05")
		}

		nodeType := "file"
		if e.IsDir() {
			nodeType = "folder"
		}

		trashNodes = append(trashNodes, Node{
			ID:        e.Name(),
			Type:      nodeType,
			Name:      e.Name(),
			InTrash:   true,
			CreatedAt: modTime,
			UpdatedAt: modTime,
		})
	}

	return trashNodes, nil
}

// restoreFromTrash 还原回收站中的项。
func (t *Tool) restoreFromTrash(trashID string) (StorageData, error) {

	if filepath.Base(trashID) != trashID {
		return StorageData{}, fmt.Errorf("回收站项目无效")
	}
	srcPath, err := userstore.Resolve(t.getTrashDir(), trashID, false)
	if err != nil {
		return StorageData{}, err
	}
	originalName := trashID
	if idx := strings.Index(trashID, "_"); idx != -1 {
		originalName = trashID[idx+1:]
	}

	if !validName(originalName) {
		return StorageData{}, fmt.Errorf("还原文件名无效")
	}
	targetPath, err := userstore.Resolve(t.baseDir, originalName, false)
	if err != nil {
		return StorageData{}, err
	}
	if _, err = os.Stat(targetPath); !os.IsNotExist(err) {
		return StorageData{}, fmt.Errorf("同名笔记已存在，请先重命名或移走后再还原")
	}
	if err = os.Rename(srcPath, targetPath); err != nil {
		return StorageData{}, err
	}

	return t.scanAndBuildTree(originalName)
}

// emptyTrash 清空回收站。
func (t *Tool) emptyTrash() (any, error) {

	if err := os.RemoveAll(t.getTrashDir()); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(t.getTrashDir(), 0700); err != nil {
		return nil, err
	}

	return map[string]bool{"success": true}, nil
}

// hardDeleteNode 彻底从磁盘删除节点（不经过回收站）。
func (t *Tool) hardDeleteNode(nodeID string) (StorageData, error) {

	targetPath, err := userstore.Resolve(t.baseDir, nodeID, false)
	if err != nil {
		return StorageData{}, err
	}
	if err = os.RemoveAll(targetPath); err != nil {
		return StorageData{}, err
	}

	delete(t.expandedStates, nodeID)
	delete(t.pinnedStates, nodeID)

	return t.scanAndBuildTree("")
}
