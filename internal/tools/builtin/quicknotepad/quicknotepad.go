// Package quicknotepad 提供「随手记 / 开发者笔记本」工具模块：
//
//   - 以当前程序所在路径为根目录，在 data/quicknotepad 文件夹下真实创建所有目录与文件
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
	"path/filepath"
	"sync"

	"toolbox/internal/tools"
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
}

// New 创建一个「随手记」工具。
func New() *Tool {
	return &Tool{
		baseDir:        filepath.Join("data", "quicknotepad"),
		trashDir:       filepath.Join("data", "quicknotepad_trash"),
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
		Description: "开发者树状随手记：支持 Markdown 预览、多标签切换、代码/命令快捷插入、全文搜索、置顶/软删除回收站与 Zip 打包导出",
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
		Version:  "2.1.0",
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
