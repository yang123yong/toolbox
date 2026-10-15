package quicknotepad

import (
	"os"
	"path/filepath"
	"strings"
	"time"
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
func (t *Tool) scanTrashDir() []Node {
	trashNodes := make([]Node, 0)
	entries, err := os.ReadDir(t.getTrashDir())
	if err != nil {
		return trashNodes
	}

	for _, e := range entries {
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

	return trashNodes
}

// restoreFromTrash 还原回收站中的项。
func (t *Tool) restoreFromTrash(trashID string) (StorageData, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	srcPath := filepath.Join(t.getTrashDir(), trashID)
	originalName := trashID
	if idx := strings.Index(trashID, "_"); idx != -1 {
		originalName = trashID[idx+1:]
	}

	targetPath := filepath.Join(t.baseDir, originalName)
	_ = os.Rename(srcPath, targetPath)

	return t.scanAndBuildTree(originalName)
}

// emptyTrash 清空回收站。
func (t *Tool) emptyTrash() (any, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	_ = os.RemoveAll(t.getTrashDir())
	_ = os.MkdirAll(t.getTrashDir(), 0755)

	return map[string]bool{"success": true}, nil
}

// hardDeleteNode 彻底从磁盘删除节点（不经过回收站）。
func (t *Tool) hardDeleteNode(nodeID string) (StorageData, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	absBase, err := filepath.Abs(t.baseDir)
	if err != nil {
		absBase = t.baseDir
	}

	targetPath := filepath.Join(absBase, filepath.FromSlash(nodeID))
	_ = os.RemoveAll(targetPath)

	delete(t.expandedStates, nodeID)
	delete(t.pinnedStates, nodeID)

	return t.scanAndBuildTree("")
}
