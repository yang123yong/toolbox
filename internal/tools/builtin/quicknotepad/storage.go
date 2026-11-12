package quicknotepad

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"toolbox/internal/userstore"
)

func (t *Tool) prepareStorage() error {
	if t.expandedStates == nil {
		t.expandedStates = make(map[string]bool)
	}
	if t.pinnedStates == nil {
		t.pinnedStates = make(map[string]bool)
	}
	if _, err := os.Stat(t.baseDir); errors.Is(err, os.ErrNotExist) {
		// A crash between the two directory renames must not create an empty store.
		entries, readErr := os.ReadDir(filepath.Dir(t.baseDir))
		if readErr != nil {
			return readErr
		}
		var candidate string
		var newest time.Time
		for _, entry := range entries {
			if !entry.IsDir() || !strings.HasPrefix(entry.Name(), ".notepad-recovery-") {
				continue
			}
			path := filepath.Join(filepath.Dir(t.baseDir), entry.Name(), "notes")
			info, e := os.Stat(path)
			if e == nil && info.IsDir() && (candidate == "" || info.ModTime().After(newest)) {
				candidate, newest = path, info.ModTime()
			}
		}
		if candidate != "" {
			if _, e := userstore.Resolve(candidate, "", true); e != nil {
				return e
			}
			if e := os.Rename(candidate, t.baseDir); e != nil {
				return fmt.Errorf("恢复上次笔记失败，原文件保留在 %s: %w", candidate, e)
			}
		}
	}
	if _, err := os.Stat(t.baseDir); errors.Is(err, os.ErrNotExist) {
		for _, source := range t.legacyDirs {
			if info, e := os.Stat(source); e == nil && info.IsDir() {
				stage, e := os.MkdirTemp(filepath.Dir(t.baseDir), ".notepad-migrate-")
				if e != nil {
					return e
				}
				defer os.RemoveAll(stage)
				e = copyTree(source, stage)
				if e != nil {
					os.RemoveAll(stage)
					return fmt.Errorf("迁移笔记失败，旧文件已保留: %w", e)
				}
				// Preserve old data; the new user directory becomes the only live store.
				oldParent := filepath.Dir(source)
				if info, e := os.Stat(filepath.Join(oldParent, "quicknotepad_trash")); e == nil && info.IsDir() {
					if e = copyTree(filepath.Join(oldParent, "quicknotepad_trash"), t.getTrashDir()); e != nil {
						return e
					}
				}
				if raw, e := os.ReadFile(filepath.Join(oldParent, "quicknotepad_state.json")); e == nil {
					if e = userstore.WriteFile(t.stateFile, raw, 0600); e != nil {
						return e
					}
				}
				if e = os.Rename(stage, t.baseDir); e != nil {
					os.RemoveAll(stage)
					return e
				}
				break
			}
		}
	} else if err != nil {
		return err
	}
	if err := os.MkdirAll(t.baseDir, 0700); err != nil {
		return err
	}
	if _, err := userstore.Resolve(t.baseDir, "", true); err != nil {
		return err
	}
	if err := os.MkdirAll(t.getTrashDir(), 0700); err != nil {
		return err
	}
	if _, err := userstore.Resolve(t.getTrashDir(), "", true); err != nil {
		return err
	}
	entries, err := os.ReadDir(t.baseDir)
	if err != nil {
		return err
	}
	if len(entries) == 0 && t.loadedRevision == "" {
		// Only initialize a never-used store, not a deliberately emptied notebook.
		if _, err := os.Stat(t.stateFile); errors.Is(err, os.ErrNotExist) {
			return userstore.WriteFile(filepath.Join(t.baseDir, "随手笔记.txt"), []byte("# 随手笔记\n\n在这里记录想法，支持 Markdown 预览。"), 0600)
		}
	}
	return nil
}

func copyTree(source, target string) error {
	return filepath.WalkDir(source, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("不能迁移链接文件: %s", d.Name())
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		dest, err := userstore.Resolve(target, rel, true)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(dest, 0700)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return userstore.WriteFile(dest, data, 0600)
	})
}

func treeRevision(nodes []Node) string {
	type entry struct{ ID, Type, Content string }
	entries := make([]entry, 0, len(nodes))
	for _, n := range nodes {
		entries = append(entries, entry{n.ID, n.Type, n.Content})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
	raw, _ := json.Marshal(entries)
	digest := sha256.Sum256(raw)
	return hex.EncodeToString(digest[:])
}

func (t *Tool) scanNodes() ([]Node, error) {
	nodes := make([]Node, 0)
	total := 0
	err := filepath.WalkDir(t.baseDir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == t.baseDir {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("笔记目录含链接，请先移走该链接: %s", d.Name())
		}
		rel, err := filepath.Rel(t.baseDir, path)
		if err != nil {
			return err
		}
		id := filepath.ToSlash(rel)
		parent := filepath.ToSlash(filepath.Dir(rel))
		if parent == "." {
			parent = ""
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		node := Node{ID: id, ParentID: parent, Name: d.Name(), Type: "folder", Expanded: true, Pinned: t.pinnedStates[id], UpdatedAt: info.ModTime().Format("2006-01-02 15:04:05")}
		node.CreatedAt = node.UpdatedAt
		if expanded, exists := t.expandedStates[id]; exists {
			node.Expanded = expanded
		}
		if !d.IsDir() {
			total += int(info.Size())
			if total > 32*1024*1024 {
				return errors.New("笔记库超过 32 MiB，请先导出或移走较大文件")
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("读取笔记失败: %w", err)
			}
			node.Type, node.Content = "file", string(raw)
		}
		nodes = append(nodes, node)
		return nil
	})
	return nodes, err
}

func (t *Tool) loadData() (StorageData, error) { return t.scanAndBuildTree("") }

func (t *Tool) scanAndBuildTree(active string) (StorageData, error) {
	previous := t.readStateData()
	nodes, err := t.scanNodes()
	if err != nil {
		return StorageData{}, err
	}
	trash, err := t.scanTrashDir()
	if err != nil {
		return StorageData{}, err
	}
	if active == "" {
		active = previous
	}
	valid := false
	for _, n := range nodes {
		if n.ID == active && n.Type == "file" {
			valid = true
		}
	}
	if !valid {
		active = ""
		for _, n := range nodes {
			if n.Type == "file" {
				active = n.ID
				break
			}
		}
	}
	t.loadedRevision = treeRevision(nodes)
	return StorageData{Revision: t.loadedRevision, ActiveID: active, OpenTabs: t.openTabs, Nodes: nodes, Trash: trash}, nil
}

func validName(name string) bool {
	if name == "" || (name == "." || name == "..") || strings.TrimRight(name, " .") != name || strings.ContainsAny(name, "\\/:*?\"<>|\x00") {
		return false
	}
	for _, r := range name {
		if r < 32 {
			return false
		}
	}
	stem := strings.ToUpper(strings.Split(name, ".")[0])
	if stem == "CON" || stem == "PRN" || stem == "AUX" || stem == "NUL" {
		return false
	}
	for i := 1; i <= 9; i++ {
		if stem == fmt.Sprintf("COM%d", i) || stem == fmt.Sprintf("LPT%d", i) {
			return false
		}
	}
	return true
}

func (t *Tool) saveData(active string, tabs []string, nodes []Node, revision string, force bool) (StorageData, error) {
	current, err := t.scanNodes()
	if err != nil {
		return StorageData{}, err
	}
	diskRev := treeRevision(current)
	if !force {
		// 校验磁盘文件是否被外部程序或另一进程篡改
		if t.loadedRevision != "" && diskRev != t.loadedRevision {
			return StorageData{}, errors.New("笔记已被其他窗口或外部程序修改，本次未覆盖。请先导出当前内容，再重新加载笔记")
		}
		if t.loadedRevision == "" && revision != "" && diskRev != revision {
			return StorageData{}, errors.New("笔记已被其他窗口或外部程序修改，本次未覆盖。请先导出当前内容，再重新加载笔记")
		}
	}
	nodeMap := make(map[string]Node)
	total := 0
	for _, n := range nodes {
		if n.InTrash {
			continue
		}
		if n.ID == "" || !validName(n.Name) || (n.Type != "folder" && n.Type != "file") {
			return StorageData{}, errors.New("笔记名称或节点类型无效")
		}
		if _, exists := nodeMap[n.ID]; exists {
			return StorageData{}, errors.New("笔记节点 ID 重复")
		}
		nodeMap[n.ID] = n
		total += len(n.Content)
	}
	if total > 32*1024*1024 || len(nodes) > 10000 {
		return StorageData{}, errors.New("笔记内容过大，请分批整理")
	}
	paths := make(map[string]string)
	visiting := make(map[string]bool)
	used := make(map[string]bool)
	var build func(string) (string, error)
	build = func(id string) (string, error) {
		if path, ok := paths[id]; ok {
			return path, nil
		}
		if visiting[id] {
			return "", errors.New("文件夹不能移动到自身的子目录")
		}
		n, ok := nodeMap[id]
		if !ok {
			return "", errors.New("笔记父目录不存在")
		}
		visiting[id] = true
		path := n.Name
		if n.ParentID != "" {
			parent, ok := nodeMap[n.ParentID]
			if !ok || parent.Type != "folder" {
				return "", errors.New("笔记父目录无效")
			}
			prefix, err := build(n.ParentID)
			if err != nil {
				return "", err
			}
			path = prefix + "/" + path
		}
		if used[strings.ToLower(path)] {
			return "", fmt.Errorf("同一目录中有重名文件: %s", n.Name)
		}
		if _, err := userstore.Resolve(t.baseDir, path, false); err != nil {
			return "", err
		}
		paths[id], used[strings.ToLower(path)], visiting[id] = path, true, false
		return path, nil
	}
	for id := range nodeMap {
		if _, err := build(id); err != nil {
			return StorageData{}, err
		}
	}
	stage, err := os.MkdirTemp(filepath.Dir(t.baseDir), ".notepad-stage-")
	if err != nil {
		return StorageData{}, err
	}
	defer os.RemoveAll(stage)
	expanded, pinned := make(map[string]bool), make(map[string]bool)
	for id, path := range paths {
		n := nodeMap[id]
		target, err := userstore.Resolve(stage, path, false)
		if err != nil {
			return StorageData{}, err
		}
		if n.Type == "folder" {
			err = os.MkdirAll(target, 0700)
			expanded[path] = n.Expanded
		} else {
			err = userstore.WriteFile(target, []byte(n.Content), 0600)
		}
		if err != nil {
			return StorageData{}, fmt.Errorf("写入笔记失败，原文件未替换: %w", err)
		}
		if n.Pinned {
			pinned[path] = true
		}
	}
	// Recheck external edits after staging; independent toolbox processes hold the OS lock.
	latest, err := t.scanNodes()
	if !force && (err != nil || (t.loadedRevision != "" && treeRevision(latest) != t.loadedRevision)) {
		return StorageData{}, errors.New("保存期间笔记发生变化，本次未覆盖，请重新加载")
	}
	recovery, err := os.MkdirTemp(filepath.Dir(t.baseDir), ".notepad-recovery-")
	if err != nil {
		return StorageData{}, err
	}
	old := filepath.Join(recovery, "notes")
	if err = os.Rename(t.baseDir, old); err != nil {
		return StorageData{}, err
	}
	if err = os.Rename(stage, t.baseDir); err != nil {
		if rollbackErr := os.Rename(old, t.baseDir); rollbackErr != nil {
			return StorageData{}, fmt.Errorf("保存失败；原笔记保留在 %s: %w", old, rollbackErr)
		}
		return StorageData{}, fmt.Errorf("保存失败，已恢复原笔记: %w", err)
	}
	// Removed nodes remain available in the trash; all old contents also remain in recovery.
	for _, n := range current {
		if used[strings.ToLower(n.ID)] {
			continue
		}
		source, e := userstore.Resolve(old, n.ID, false)
		if e != nil {
			return StorageData{}, e
		}
		if _, e = os.Stat(source); errors.Is(e, os.ErrNotExist) {
			continue
		}
		dest := filepath.Join(t.getTrashDir(), fmt.Sprintf("%d_%s", time.Now().UnixNano(), n.Name))
		if e = os.Rename(source, dest); e != nil {
			return StorageData{}, fmt.Errorf("笔记已保存，但回收失败；旧文件保留在 %s: %w", old, e)
		}
	}
	t.expandedStates, t.pinnedStates = expanded, pinned
	t.openTabs = nil
	for _, id := range tabs {
		if path, ok := paths[id]; ok {
			t.openTabs = append(t.openTabs, path)
		}
	}
	if err = t.writeStateData(paths[active]); err != nil {
		return StorageData{}, fmt.Errorf("笔记正文已保存，但视图状态保存失败: %w", err)
	}
	t.trimRecovery()
	result, err := t.scanAndBuildTree(paths[active])
	result.IDMap = paths
	return result, err
}

func (t *Tool) trimRecovery() {
	entries, err := os.ReadDir(filepath.Dir(t.baseDir))
	if err != nil {
		return
	}
	type oldDir struct {
		path string
		time time.Time
	}
	var histories []oldDir
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), ".notepad-recovery-") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		histories = append(histories, oldDir{filepath.Join(filepath.Dir(t.baseDir), e.Name()), info.ModTime()})
	}
	sort.Slice(histories, func(i, j int) bool { return histories[i].time.After(histories[j].time) })
	for i := 3; i < len(histories); i++ {
		_ = os.RemoveAll(histories[i].path)
	}
}

func (t *Tool) readStateData() string {
	raw, err := os.ReadFile(t.stateFile)
	if err != nil {
		return ""
	}
	var state StateData
	if json.Unmarshal(raw, &state) != nil {
		return ""
	}
	if state.ExpandedStates != nil {
		t.expandedStates = state.ExpandedStates
	}
	if state.PinnedStates != nil {
		t.pinnedStates = state.PinnedStates
	}
	t.openTabs = state.OpenTabs
	return state.ActiveID
}

func (t *Tool) writeStateData(active string) error {
	raw, err := json.Marshal(StateData{ActiveID: active, OpenTabs: t.openTabs, ExpandedStates: t.expandedStates, PinnedStates: t.pinnedStates})
	if err != nil {
		return err
	}
	return userstore.WriteFile(t.stateFile, raw, 0600)
}

func sanitizeFilename(name string) string {
	name = strings.TrimSpace(name)
	for _, c := range []string{"\\", "/", ":", "*", "?", "\"", "<", ">", "|"} {
		name = strings.ReplaceAll(name, c, "_")
	}
	return name
}
