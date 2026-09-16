// Package quicknotepad 提供「随手记 / 开发者笔记本」工具模块：
//
//   - 以当前程序所在路径为根目录，在 data/quicknotepad 文件夹下真实创建所有目录与文件
//   - 支持树状文件夹与笔记文件层级管理
//   - 支持新建文件/新建文件夹/重命名/删除/副本创建与右键上下文菜单
//   - 优先展开当前新建的目标目录，精确记忆并保持所有文件夹的展开/收起状态
//   - 支持在资源管理器中直接定位并打开文件/文件夹存储位置（右键「打开文件位置」）
//   - 磁盘文件与 UI 实时双向同步，软件重启或外部修改文件后自动加载
package quicknotepad

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"toolbox/internal/tools"
)

// 工具支持的操作类型。
const (
	ActionLoad       = "load"        // 加载磁盘目录树
	ActionSaveAll    = "save-all"    // 保存并同步节点结构到磁盘
	ActionOpenFolder = "open-folder" // 在资源管理器中定位并打开文件/目录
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
	CreatedAt string `json:"createdAt"` // 创建时间
	UpdatedAt string `json:"updatedAt"` // 最近修改时间
}

// StorageData 描述持久化的本地存储结构。
type StorageData struct {
	ActiveID string `json:"activeId"` // 当前选中的文件 ID
	Nodes    []Node `json:"nodes"`    // 节点列表（含文件夹与文件）
}

// StateData 描述保存当前激活文件与文件夹展开状态的辅助文件。
type StateData struct {
	ActiveID       string          `json:"activeId"`
	ExpandedStates map[string]bool `json:"expandedStates"`
}

// Payload 是前端传入的参数。
type Payload struct {
	Action   string `json:"action"`   // 操作名
	ActiveID string `json:"activeId"` // 激活的文件 ID
	Nodes    []Node `json:"nodes"`    // 节点列表 (save-all 时传入)
	ID       string `json:"id"`       // 目标节点 ID (open-folder 时传入)
}

// Tool 实现 tools.Tool 接口。
type Tool struct {
	mu             sync.Mutex
	baseDir        string
	stateFile      string
	expandedStates map[string]bool
}

// New 创建一个「随手记」工具。
func New() *Tool {
	return &Tool{
		baseDir:        filepath.Join("data", "quicknotepad"),
		stateFile:      filepath.Join("data", "quicknotepad_state.json"),
		expandedStates: make(map[string]bool),
	}
}

// Info 返回工具元信息。
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "随手记 / 笔记本",
		Description: "开发者树状随手记：以当前程序所在为根目录，所有新建目录与文件均真实创建在 data/quicknotepad 目录下",
		Category:    tools.CatText,
		Tags:        []string{"随手记", "草稿", "笔记本", "目录树", "便签", "记事本", "notepad", "memo"},
		Keywords: []string{
			"随手记", "草稿箱", "笔记本", "目录树", "文件夹", "便签", "记事本",
			"临时文本", "代码草稿", "notepad", "memo", "note", "todo",
		},
		Icon:     "edit",
		Order:    5,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.5.0",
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
		return t.saveData(p.ActiveID, p.Nodes)
	case ActionOpenFolder:
		return t.openStorageFolder(p.ID)
	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}

// loadData 扫描磁盘 quicknotepad 目录，生成目录树数据。
func (t *Tool) loadData() (StorageData, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.scanAndBuildTree("")
}

// scanAndBuildTree 扫描磁盘目录树。
func (t *Tool) scanAndBuildTree(preferredActiveID string) (StorageData, error) {
	// 迁移逻辑 1：如果根目录存在旧版 quicknotepad 目录，自动平滑迁移至 data/quicknotepad
	oldBaseDir := "quicknotepad"
	if fi, err := os.Stat(oldBaseDir); err == nil && fi.IsDir() && oldBaseDir != t.baseDir {
		if _, err := os.Stat(t.baseDir); os.IsNotExist(err) {
			_ = os.MkdirAll("data", 0755)
			_ = os.Rename(oldBaseDir, t.baseDir)
		}
	}

	_ = os.MkdirAll(t.baseDir, 0755)

	// 迁移逻辑 2：如果存在嵌套在「新建目录」下的旧版「随手笔记.txt」，将其移到根目录最上方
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

	// 恢复已保存的状态数据
	stateActiveID := t.readStateData()

	nodes := make([]Node, 0)
	err := filepath.WalkDir(t.baseDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == t.baseDir {
			return nil
		}

		rel, err := filepath.Rel(t.baseDir, path)
		if err != nil {
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		baseName := filepath.Base(path)

		// 忽略隐藏文件/系统文件
		if strings.HasPrefix(baseName, ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// 自动清理废弃旧演示目录
		if d.IsDir() && (baseName == "AI部署" || baseName == "智慧工地" || baseName == "AI设备转发") {
			_ = os.RemoveAll(path)
			return filepath.SkipDir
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

		if d.IsDir() {
			if t.expandedStates == nil {
				t.expandedStates = make(map[string]bool)
			}
			// 精准保持文件夹展开/收起状态，默认非明确收起的则保持展开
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
				CreatedAt: modTime,
				UpdatedAt: modTime,
			})
		}
		return nil
	})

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
		Nodes:    nodes,
	}, err
}

// saveData 将节点目录结构与文件内容真实同步写入磁盘 quicknotepad 目录。
func (t *Tool) saveData(activeID string, nodes []Node) (StorageData, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	_ = os.MkdirAll(t.baseDir, 0755)

	if len(nodes) == 0 {
		t.initDefaultOnDisk()
		return t.scanAndBuildTree(activeID)
	}

	// 记录并更新所有文件夹的 Expanded 状态
	if t.expandedStates == nil {
		t.expandedStates = make(map[string]bool)
	}
	nodeMap := make(map[string]Node)
	for _, n := range nodes {
		nodeMap[n.ID] = n
		if n.Type == "folder" {
			t.expandedStates[n.ID] = n.Expanded
			t.expandedStates[n.Name] = n.Expanded
		}
	}

	// 计算每个节点在磁盘上的真实相对路径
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

	for _, n := range nodes {
		buildRelPath(n.ID)
	}

	// 更新相对路径下的 Expanded 状态
	for id, relPath := range relPathMap {
		node := nodeMap[id]
		if node.Type == "folder" {
			t.expandedStates[relPath] = node.Expanded
		}
	}

	// 收集预期的磁盘绝对路径集合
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
			_ = os.WriteFile(absPath, []byte(node.Content), 0644)
		}
	}

	// 清理磁盘上已删除的文件与目录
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
			_ = os.RemoveAll(absPath)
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

// initDefaultOnDisk 在 quicknotepad 根目录下初始化默认真实随手笔记文件与新建目录。
func (t *Tool) initDefaultOnDisk() {
	rootFile := filepath.Join(t.baseDir, "随手笔记.txt")
	defaultDir := filepath.Join(t.baseDir, "新建目录")
	_ = os.MkdirAll(defaultDir, 0755)
	if _, err := os.Stat(rootFile); os.IsNotExist(err) {
		_ = os.WriteFile(rootFile, []byte("在此记录代码、命令或临时笔记..."), 0644)
	}
}

// isDirEmpty 检查目录是否为空（忽略以 . 开头的文件）。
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

// readStateData 读取记住的 activeID 与文件夹展开状态。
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
		return s.ActiveID
	}
	return ""
}

// writeStateData 写入 activeID 与文件夹展开状态。
func (t *Tool) writeStateData(activeID string) {
	dir := filepath.Dir(t.stateFile)
	_ = os.MkdirAll(dir, 0755)
	raw, _ := json.Marshal(StateData{
		ActiveID:       activeID,
		ExpandedStates: t.expandedStates,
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
