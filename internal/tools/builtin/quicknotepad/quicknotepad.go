// Package quicknotepad 提供「随手记 / 开发者笔记本」工具模块：
//
//   - 以当前用户的 Toolbox 数据目录保存笔记，自动迁移并保留旧笔记库
//   - 支持树状文件夹与笔记文件层级管理
//   - 支持新建文件/新建文件夹/重命名/删除/副本创建/置顶/回收站与右键上下文菜单
//   - 优先展开当前新建的目标目录，精确记忆并保持所有文件夹的展开/收起与置顶状态
//   - 支持在资源管理器中直接定位并打开文件/文件夹存储位置（右键「打开文件位置」）
//   - 磁盘文件与 UI 实时双向同步，软件重启或外部修改文件后自动加载
//   - 支持回收站软删除/还原、Zip 打包导出与文件导入
package quicknotepad

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"toolbox/internal/tools"
	"toolbox/internal/userstore"
)

// Tool 实现 tools.Tool 接口。
type Tool struct {
	mu             sync.Mutex
	baseDir        string
	trashDir       string
	stateFile      string
	expandedStates map[string]bool
	pinnedStates   map[string]bool
	openTabs       []string
	loadedRevision string
	legacyDirs     []string
	initErr        error
}

// New 创建一个「随手记」工具。
func New() *Tool {
	root, err := userstore.Dir()
	var legacy []string
	if exe, e := os.Executable(); e == nil {
		legacy = append(legacy, filepath.Join(filepath.Dir(exe), "data", "quicknotepad"))
	}
	if cwd, e := os.Getwd(); e == nil {
		legacy = append(legacy, filepath.Join(cwd, "data", "quicknotepad"), filepath.Join(cwd, "quicknotepad"))
	}
	return &Tool{
		baseDir:        filepath.Join(root, "quicknotepad"),
		trashDir:       filepath.Join(root, "quicknotepad_trash"),
		stateFile:      filepath.Join(root, "quicknotepad_state.json"),
		legacyDirs:     legacy,
		initErr:        err,
		expandedStates: make(map[string]bool),
		pinnedStates:   make(map[string]bool),
		openTabs:       make([]string, 0),
	}
}

// UpdateStorageDir 动态更新随手记数据存储路径
func (t *Tool) UpdateStorageDir(root string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.baseDir = filepath.Join(root, "quicknotepad")
	t.trashDir = filepath.Join(root, "quicknotepad_trash")
	t.stateFile = filepath.Join(root, "quicknotepad_state.json")
}

// Info 返回工具元信息。
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "随手记 / 笔记本",
		Description: "开发者树状随手记：支持 Markdown 预览、多标签切换、代码/命令快捷插入、全文搜索、置顶/软删除回收站与 Zip 打包导出",
		Category:    tools.CatText,
		Tags:        []string{"随手记", "草稿", "笔记本", "目录树", "便签", "记事本", "Markdown", "notepad", "memo"},
		Keywords: []string{
			"随手记", "草稿箱", "笔记本", "目录树", "文件夹", "便签", "记事本",
			"临时文本", "代码草稿", "markdown", "notepad", "memo", "note", "todo",
		},
		Icon:     "edit",
		Order:    10,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "2.1.0",
		DocPath:  "docs/随手记笔记本使用说明.md",
		Degraded: "笔记保存在当前用户的 Toolbox 数据目录，支持通过打开文件位置查看",
	}
}

// Run 按 action 分发到具体操作。
func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	if strings.TrimSpace(payload) == "" {
		return nil, fmt.Errorf("参数解析失败: 请求参数不能为空")
	}
	var p Payload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.initErr != nil {
		return nil, fmt.Errorf("初始化用户数据目录失败: %w", t.initErr)
	}
	if err := os.MkdirAll(filepath.Dir(t.baseDir), 0700); err != nil {
		return nil, err
	}
	unlock, err := userstore.Lock(filepath.Join(filepath.Dir(t.baseDir), ".quicknotepad.lock"))
	if err != nil {
		return nil, fmt.Errorf("笔记库正在被其他窗口使用，请重试: %w", err)
	}
	defer unlock()
	if err := t.prepareStorage(); err != nil {
		return nil, err
	}

	switch p.Action {
	case ActionLoad:
		return t.loadData()
	case ActionSaveAll:
		return t.saveData(p.ActiveID, p.OpenTabs, p.Nodes, p.Revision, p.Force)
	case ActionOpenFolder:
		return t.openStorageFolder(p.ID)
	case ActionRestoreTrash:
		return t.restoreFromTrash(p.ID)
	case ActionEmptyTrash:
		return t.emptyTrash()
	case ActionExportZip:
		return t.exportZip()
	case ActionImportFile:
		return t.importFile(p.ParentID, p.Name, p.Content)
	case ActionHardDelete:
		current, err := t.scanNodes()
		if err != nil {
			return nil, err
		}
		if p.Revision == "" || treeRevision(current) != p.Revision {
			return nil, fmt.Errorf("笔记已变化，本次未删除，请重新加载后重试")
		}
		return t.hardDeleteNode(p.ID)
	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}
