// Package quicknotepad 提供「随手记 / 开发者笔记本」工具模块：
//
//   - 以当前程序所在路径为根目录，在 data/quicknotepad 文件夹下真实创建所有目录与文件
//   - 支持树状文件夹与笔记文件层级管理
//   - 支持新建文件/新建文件夹/重命名/删除/副本创建/置顶/回收站与右键上下文菜单
//   - 优先展开当前新建的目标目录，精确记忆并保持所有文件夹的展开/收起与置顶状态
//   - 支持在资源管理器中直接定位并打开文件/文件夹存储位置（右键「打开文件位置」）
//   - 磁盘文件与 UI 实时双向同步，软件重启或外部修改文件后自动加载
//   - 支持轻量历史版本快照、回收站软删除/还原、Zip 打包导出与文件导入
package quicknotepad

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"toolbox/internal/tools"
)

// 工具支持的操作类型。
const (
	ActionLoad           = "load"            // 加载磁盘目录树与状态
	ActionSaveAll        = "save-all"        // 保存并同步节点结构到磁盘
	ActionOpenFolder     = "open-folder"     // 在资源管理器中定位并打开文件/目录
	ActionGetHistory     = "get-history"     // 获取某个笔记的历史版本列表
	ActionRestoreHistory = "restore-history" // 恢复指定的历史版本
	ActionRestoreTrash   = "restore-trash"   // 从回收站还原文件/目录
	ActionEmptyTrash     = "empty-trash"     // 清空回收站
	ActionExportZip      = "export-zip"      // 打包导出整个笔记本为 Zip 压缩包
	ActionImportFile     = "import-file"     // 导入外部文件到随手记
	ActionHardDelete     = "hard-delete"     // 彻底从磁盘删除节点（不经过回收站）
)

// ToolID 是该工具在注册中心中的唯一标识，前端映射表须保持一致。
const ToolID = "quick-notepad"

// Node 结构体描述树目录中的单条记录（文件夹或文件）。
type Node struct {
	ID        string `json:"id"`        // 相对路径 ID (如 "新建目录" / "新建目录/随手笔记.txt")
	ParentID  string `json:"parentId"`  // 父相对路径 ID，根节点为空 ""
	Type      string `json:"type"`      // "folder" (文件夹) 或 "file" (笔记文件)
	Name      string `json:"name"`      // 文件夹名 / 文件名
	Content   string `json:"content"`   // 文件正文内容 (对 folder 为空)
	Expanded  bool   `json:"expanded"`  // 文件夹是否展开
	Pinned    bool   `json:"pinned"`    // 是否置顶 (新增)
	InTrash   bool   `json:"inTrash"`   // 是否在回收站中 (新增)
	CreatedAt string `json:"createdAt"` // 创建时间
	UpdatedAt string `json:"updatedAt"` // 最近修改时间
}

// HistoryItem 描述一条历史快照。
type HistoryItem struct {
	Timestamp string `json:"timestamp"`
	Content   string `json:"content"`
}

// StorageData 描述持久化的本地存储结构。
type StorageData struct {
	ActiveID string   `json:"activeId"`
	OpenTabs []string `json:"openTabs,omitempty"`
	Nodes    []Node   `json:"nodes"`
	Trash    []Node   `json:"trash,omitempty"`
}

// StateData 描述保存当前激活文件、打开的 Tabs、置顶与展开状态的辅助文件。
type StateData struct {
	ActiveID       string          `json:"activeId"`
	OpenTabs       []string        `json:"openTabs,omitempty"`
	ExpandedStates map[string]bool `json:"expandedStates"`
	PinnedStates   map[string]bool `json:"pinnedStates"`
}

// Payload 是前端传入的参数。
type Payload struct {
	Action    string   `json:"action"`    // 操作名
	ActiveID  string   `json:"activeId"`  // 激活的文件 ID
	OpenTabs  []string `json:"openTabs"`  // 当前打开的 Tab ID 列表
	Nodes     []Node   `json:"nodes"`     // 节点列表 (save-all 时传入)
	ID        string   `json:"id"`        // 目标节点 ID
	Timestamp string   `json:"timestamp"` // 历史版本时间戳 (restore-history 时传入)
	Name      string   `json:"name"`      // 导入文件名
	Content   string   `json:"content"`   // 导入内容 / 快照内容
	ParentID  string   `json:"parentId"`  // 导入时的父节点 ID
}

// Tool 实现 tools.Tool 接口。
type Tool struct {
	mu             sync.Mutex
	baseDir        string
	trashDir       string
	historyDir     string
	stateFile      string
	expandedStates map[string]bool
	pinnedStates   map[string]bool
	openTabs       []string
}

// New 创建一个「随手记」工具。
func New() *Tool {
	return &Tool{
		baseDir:        filepath.Join("data", "quicknotepad"),
		trashDir:       filepath.Join("data", "quicknotepad_trash"),
		historyDir:     filepath.Join("data", "quicknotepad_history"),
		stateFile:      filepath.Join("data", "quicknotepad_state.json"),
		expandedStates: make(map[string]bool),
		pinnedStates:   make(map[string]bool),
		openTabs:       make([]string, 0),
	}
}

// Info 返回工具元信息。
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "随手记 / 笔记本",
		Description: "开发者树状随手记：支持 Markdown 预览、多标签切换、代码/命令快捷插入、全文搜索、置顶/软删除回收站、历史快照与 Zip 打包导出",
		Category:    tools.CatText,
		Tags:        []string{"随手记", "草稿", "笔记本", "目录树", "便签", "记事本", "Markdown", "notepad", "memo"},
		Keywords: []string{
			"随手记", "草稿箱", "笔记本", "目录树", "文件夹", "便签", "记事本",
			"临时文本", "代码草稿", "markdown", "notepad", "memo", "note", "todo",
		},
		Icon:     "edit",
		Order:    5,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "2.0.0",
		DocPath:  "",
		Degraded: "本工具所有笔记与目录均真实创建在程序所在目录下的 data/quicknotepad 文件夹中",
	}
}

// Run 按 action 分发到具体操作。
func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	switch p.Action {
	case ActionLoad:
		return t.loadData()
	case ActionSaveAll:
		return t.saveData(p.ActiveID, p.OpenTabs, p.Nodes)
	case ActionOpenFolder:
		return t.openStorageFolder(p.ID)
	case ActionGetHistory:
		return t.getHistoryList(p.ID)
	case ActionRestoreHistory:
		return t.restoreHistory(p.ID, p.Timestamp)
	case ActionRestoreTrash:
		return t.restoreFromTrash(p.ID)
	case ActionEmptyTrash:
		return t.emptyTrash()
	case ActionExportZip:
		return t.exportZip()
	case ActionImportFile:
		return t.importFile(p.ParentID, p.Name, p.Content)
	case ActionHardDelete:
		return t.hardDeleteNode(p.ID)
	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}

// loadData 扫描磁盘 quicknotepad 目录与回收站，生成数据。
func (t *Tool) loadData() (StorageData, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.scanAndBuildTree("")
}

func (t *Tool) getTrashDir() string {
	if t.trashDir != "" {
		return t.trashDir
	}
	if t.baseDir != "" {
		return filepath.Join(filepath.Dir(t.baseDir), "quicknotepad_trash")
	}
	return filepath.Join("data", "quicknotepad_trash")
}

func (t *Tool) getHistoryDir() string {
	if t.historyDir != "" {
		return t.historyDir
	}
	if t.baseDir != "" {
		return filepath.Join(filepath.Dir(t.baseDir), "quicknotepad_history")
	}
	return filepath.Join("data", "quicknotepad_history")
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
	_ = os.MkdirAll(t.getHistoryDir(), 0755)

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

// saveData 保存并同步节点结构到磁盘，并处理历史版本快照。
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

			// 检查内容变更以自动保存历史快照
			oldContent, readErr := os.ReadFile(absPath)
			newContentBytes := []byte(node.Content)
			if readErr != nil || string(oldContent) != node.Content {
				_ = os.WriteFile(absPath, newContentBytes, 0644)
				// 写历史快照
				t.recordHistorySnapshot(relPath, node.Content)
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
			// 移动到回收站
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

// recordHistorySnapshot 记录笔记的历史修改版本快照（限制最多 10 个）。
func (t *Tool) recordHistorySnapshot(relPath string, content string) {
	if strings.TrimSpace(content) == "" {
		return
	}
	cleanID := strings.ReplaceAll(relPath, "/", "_")
	itemDir := filepath.Join(t.getHistoryDir(), cleanID)
	_ = os.MkdirAll(itemDir, 0755)

	ts := time.Now().Format("20060102_150405")
	snapFile := filepath.Join(itemDir, ts+".txt")
	_ = os.WriteFile(snapFile, []byte(content), 0644)

	// 清理过旧的快照，保留最近 10 个
	entries, err := os.ReadDir(itemDir)
	if err == nil && len(entries) > 10 {
		sort.Slice(entries, func(i, j int) bool {
			return entries[i].Name() < entries[j].Name()
		})
		for i := 0; i < len(entries)-10; i++ {
			_ = os.Remove(filepath.Join(itemDir, entries[i].Name()))
		}
	}
}

// getHistoryList 获取笔记的历史版本列表。
func (t *Tool) getHistoryList(nodeID string) ([]HistoryItem, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	cleanID := strings.ReplaceAll(nodeID, "/", "_")
	itemDir := filepath.Join(t.getHistoryDir(), cleanID)
	entries, err := os.ReadDir(itemDir)
	if err != nil {
		return []HistoryItem{}, nil
	}

	items := make([]HistoryItem, 0)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".txt") {
			continue
		}
		snapPath := filepath.Join(itemDir, e.Name())
		raw, err := os.ReadFile(snapPath)
		if err != nil {
			continue
		}

		timeStr := strings.TrimSuffix(e.Name(), ".txt")
		if len(timeStr) == 15 {
			timeStr = fmt.Sprintf("%s-%s-%s %s:%s:%s",
				timeStr[0:4], timeStr[4:6], timeStr[6:8],
				timeStr[9:11], timeStr[11:13], timeStr[13:15])
		}

		items = append(items, HistoryItem{
			Timestamp: timeStr,
			Content:   string(raw),
		})
	}

	// 按时间倒序
	sort.Slice(items, func(i, j int) bool {
		return items[i].Timestamp > items[j].Timestamp
	})

	return items, nil
}

// restoreHistory 恢复指定历史快照。
func (t *Tool) restoreHistory(nodeID string, timestamp string) (any, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	cleanID := strings.ReplaceAll(nodeID, "/", "_")
	itemDir := filepath.Join(t.getHistoryDir(), cleanID)

	tsClean := strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(timestamp, "-", ""), ":", ""), " ", "_")
	snapFile := filepath.Join(itemDir, tsClean+".txt")

	raw, err := os.ReadFile(snapFile)
	if err != nil {
		return nil, fmt.Errorf("找不到对应的历史快照: %w", err)
	}

	targetPath := filepath.Join(t.baseDir, filepath.FromSlash(nodeID))
	_ = os.WriteFile(targetPath, raw, 0644)

	return map[string]string{"content": string(raw)}, nil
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

// initDefaultOnDisk 初始化默认根节点文件与目录。
func (t *Tool) initDefaultOnDisk() {
	rootFile := filepath.Join(t.baseDir, "随手笔记.txt")
	defaultDir := filepath.Join(t.baseDir, "新建目录")
	_ = os.MkdirAll(defaultDir, 0755)
	if _, err := os.Stat(rootFile); os.IsNotExist(err) {
		_ = os.WriteFile(rootFile, []byte("# 随手笔记 / 开发者笔记本\n\n- 在此快速记录代码片段、命令行或临时思路...\n- 支持 Markdown 渲染与实时分屏预览\n- 支持多标签切换与版本快照回退"), 0644)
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

	// 同时清理对应的历史快照
	cleanID := strings.ReplaceAll(nodeID, "/", "_")
	_ = os.RemoveAll(filepath.Join(t.getHistoryDir(), cleanID))

	delete(t.expandedStates, nodeID)
	delete(t.pinnedStates, nodeID)

	return t.scanAndBuildTree("")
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
