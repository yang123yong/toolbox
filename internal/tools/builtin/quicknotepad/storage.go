package quicknotepad

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// loadData 扫描磁盘 quicknotepad 目录与回收站，生成数据。
func (t *Tool) loadData() (StorageData, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.scanAndBuildTree("")
}

// scanAndBuildTree 扫描磁盘目录树。
func (t *Tool) scanAndBuildTree(preferredActiveID string) (StorageData, error) {
	// 迁移旧版目录
	oldBaseDir := "quicknotepad"
	if fi, err := os.Stat(oldBaseDir); err == nil && fi.IsDir() && oldBaseDir != t.baseDir {
		if _, err := os.Stat(t.baseDir); os.IsNotExist(err) {
			_ = os.MkdirAll("data", 0755)
			_ = os.Rename(oldBaseDir, t.baseDir)
		}
	}

	_ = os.MkdirAll(t.baseDir, 0755)
	_ = os.MkdirAll(t.getTrashDir(), 0755)

	// 迁移旧版嵌套随手笔记.txt
	nestedNote := filepath.Join(t.baseDir, "新建目录", "随手笔记.txt")
	rootNote := filepath.Join(t.baseDir, "随手笔记.txt")
	if _, err := os.Stat(nestedNote); err == nil {
		if _, err := os.Stat(rootNote); os.IsNotExist(err) {
			_ = os.Rename(nestedNote, rootNote)
		} else {
			_ = os.Remove(nestedNote)
		}
	}

	if t.isDirEmpty(t.baseDir) {
		t.initDefaultOnDisk()
	}

	// 恢复状态
	stateActiveID := t.readStateData()

	nodes := make([]Node, 0)
	err := filepath.WalkDir(t.baseDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || path == t.baseDir {
			return nil
		}

		rel, err := filepath.Rel(t.baseDir, path)
		if err != nil {
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		baseName := filepath.Base(path)

		if strings.HasPrefix(baseName, ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		parentRel := filepath.ToSlash(filepath.Dir(rel))
		if parentRel == "." {
			parentRel = ""
		}

		info, err := d.Info()
		modTime := time.Now().Format("2006-01-02 15:04:05")
		if err == nil {
			modTime = info.ModTime().Format("2006-01-02 15:04:05")
		}

		isPinned := t.pinnedStates[relSlash] || t.pinnedStates[baseName]

		if d.IsDir() {
			if t.expandedStates == nil {
				t.expandedStates = make(map[string]bool)
			}
			isExpanded := true
			if val, ok := t.expandedStates[relSlash]; ok {
				isExpanded = val
			} else if val, ok := t.expandedStates[baseName]; ok {
				isExpanded = val
			} else {
				t.expandedStates[relSlash] = true
			}

			nodes = append(nodes, Node{
				ID:        relSlash,
				ParentID:  parentRel,
				Type:      "folder",
				Name:      baseName,
				Expanded:  isExpanded,
				Pinned:    isPinned,
				CreatedAt: modTime,
				UpdatedAt: modTime,
			})
		} else {
			contentBytes, _ := os.ReadFile(path)
			nodes = append(nodes, Node{
				ID:        relSlash,
				ParentID:  parentRel,
				Type:      "file",
				Name:      baseName,
				Content:   string(contentBytes),
				Pinned:    isPinned,
				CreatedAt: modTime,
				UpdatedAt: modTime,
			})
		}
		return nil
	})

	// 扫描回收站
	trashNodes := t.scanTrashDir()

	if len(nodes) == 0 {
		t.initDefaultOnDisk()
		return t.scanAndBuildTree(preferredActiveID)
	}

	activeID := preferredActiveID
	if activeID == "" {
		activeID = stateActiveID
	}

	validActive := false
	for _, n := range nodes {
		if n.Type == "file" && n.ID == activeID {
			validActive = true
			break
		}
	}
	if !validActive {
		for _, n := range nodes {
			if n.Type == "file" {
				activeID = n.ID
				break
			}
		}
	}

	return StorageData{
		ActiveID: activeID,
		OpenTabs: t.openTabs,
		Nodes:    nodes,
		Trash:    trashNodes,
	}, err
}

// saveData 保存并同步节点结构到磁盘。
func (t *Tool) saveData(activeID string, openTabs []string, nodes []Node) (StorageData, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	_ = os.MkdirAll(t.baseDir, 0755)

	if len(nodes) == 0 {
		t.initDefaultOnDisk()
		return t.scanAndBuildTree(activeID)
	}

	if t.expandedStates == nil {
		t.expandedStates = make(map[string]bool)
	}
	if t.pinnedStates == nil {
		t.pinnedStates = make(map[string]bool)
	}

	t.openTabs = openTabs
	nodeMap := make(map[string]Node)
	normalNodes := make([]Node, 0)
	trashNodes := make([]Node, 0)

	for _, n := range nodes {
		if n.InTrash {
			trashNodes = append(trashNodes, n)
			continue
		}
		normalNodes = append(normalNodes, n)
		nodeMap[n.ID] = n
		if n.Type == "folder" {
			t.expandedStates[n.ID] = n.Expanded
		}
		if n.Pinned {
			t.pinnedStates[n.ID] = true
		} else {
			delete(t.pinnedStates, n.ID)
		}
	}

	// 计算磁盘相对路径
	relPathMap := make(map[string]string)
	var buildRelPath func(id string) string
	buildRelPath = func(id string) string {
		if p, ok := relPathMap[id]; ok {
			return p
		}
		node, ok := nodeMap[id]
		if !ok {
			return ""
		}
		cleanName := sanitizeFilename(node.Name)
		if node.ParentID == "" {
			relPathMap[id] = cleanName
			return cleanName
		}
		parentPath := buildRelPath(node.ParentID)
		if parentPath == "" {
			relPathMap[id] = cleanName
			return cleanName
		}
		fullRel := parentPath + "/" + cleanName
		relPathMap[id] = fullRel
		return fullRel
	}

	for _, n := range normalNodes {
		buildRelPath(n.ID)
	}

	for id, relPath := range relPathMap {
		node := nodeMap[id]
		if node.Type == "folder" {
			t.expandedStates[relPath] = node.Expanded
		}
		if node.Pinned {
			t.pinnedStates[relPath] = true
		}
	}

	expectedAbsPaths := make(map[string]bool)
	absBase, err := filepath.Abs(t.baseDir)
	if err != nil {
		absBase = t.baseDir
	}

	for id, relPath := range relPathMap {
		node := nodeMap[id]
		absPath := filepath.Join(absBase, filepath.FromSlash(relPath))
		expectedAbsPaths[absPath] = true

		if node.Type == "folder" {
			_ = os.MkdirAll(absPath, 0755)
		} else if node.Type == "file" {
			_ = os.MkdirAll(filepath.Dir(absPath), 0755)

			oldContent, readErr := os.ReadFile(absPath)
			newContentBytes := []byte(node.Content)
			if readErr != nil || string(oldContent) != node.Content {
				_ = os.WriteFile(absPath, newContentBytes, 0644)
			}
		}
	}

	// 将被废弃的节点移动至回收站，而不是直接硬删除
	_ = filepath.WalkDir(t.baseDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || path == t.baseDir {
			return nil
		}
		absPath, _ := filepath.Abs(path)
		baseName := filepath.Base(path)
		if strings.HasPrefix(baseName, ".") {
			return nil
		}
		if !expectedAbsPaths[absPath] {
			targetTrash := filepath.Join(t.getTrashDir(), fmt.Sprintf("%d_%s", time.Now().UnixNano(), baseName))
			_ = os.Rename(absPath, targetTrash)
		}
		return nil
	})

	var newActiveRel string
	if activeID != "" {
		newActiveRel = relPathMap[activeID]
	}

	t.writeStateData(newActiveRel)
	return t.scanAndBuildTree(newActiveRel)
}

// initDefaultOnDisk 初始化默认根节点文件与目录。
func (t *Tool) initDefaultOnDisk() {
	rootFile := filepath.Join(t.baseDir, "随手笔记.txt")
	defaultDir := filepath.Join(t.baseDir, "新建目录")
	_ = os.MkdirAll(defaultDir, 0755)
	if _, err := os.Stat(rootFile); os.IsNotExist(err) {
		_ = os.WriteFile(rootFile, []byte("# 随手笔记 / 开发者笔记本\n\n- 在此快速记录代码片段、命令行或临时思路...\n- 支持 Markdown 渲染与实时分屏预览\n- 支持多标签切换与文件树管理"), 0644)
	}
}

// isDirEmpty 检查目录是否为空。
func (t *Tool) isDirEmpty(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		return true
	}
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), ".") {
			return false
		}
	}
	return true
}

// readStateData 读取记住的 activeID、openTabs 与状态。
func (t *Tool) readStateData() string {
	raw, err := os.ReadFile(t.stateFile)
	if err != nil {
		return ""
	}
	var s StateData
	if err := json.Unmarshal(raw, &s); err == nil {
		if s.ExpandedStates != nil {
			if t.expandedStates == nil {
				t.expandedStates = make(map[string]bool)
			}
			for k, v := range s.ExpandedStates {
				t.expandedStates[k] = v
			}
		}
		if s.PinnedStates != nil {
			if t.pinnedStates == nil {
				t.pinnedStates = make(map[string]bool)
			}
			for k, v := range s.PinnedStates {
				t.pinnedStates[k] = v
			}
		}
		if s.OpenTabs != nil {
			t.openTabs = s.OpenTabs
		}
		return s.ActiveID
	}
	return ""
}

// writeStateData 写入 activeID、openTabs 与状态。
func (t *Tool) writeStateData(activeID string) {
	dir := filepath.Dir(t.stateFile)
	_ = os.MkdirAll(dir, 0755)
	raw, _ := json.Marshal(StateData{
		ActiveID:       activeID,
		OpenTabs:       t.openTabs,
		ExpandedStates: t.expandedStates,
		PinnedStates:   t.pinnedStates,
	})
	_ = os.WriteFile(t.stateFile, raw, 0644)
}

// sanitizeFilename 过滤文件名中的非法字符。
func sanitizeFilename(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "未命名"
	}
	invalidChars := []string{"\\", "/", ":", "*", "?", "\"", "<", ">", "|"}
	for _, c := range invalidChars {
		name = strings.ReplaceAll(name, c, "_")
	}
	return name
}
