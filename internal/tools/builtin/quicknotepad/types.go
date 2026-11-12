package quicknotepad

// 工具支持的操作类型。
const (
	ActionLoad         = "load"          // 加载磁盘目录树与状态
	ActionSaveAll      = "save-all"      // 保存并同步节点结构到磁盘
	ActionOpenFolder   = "open-folder"   // 在资源管理器中定位并打开文件/目录
	ActionRestoreTrash = "restore-trash" // 从回收站还原文件/目录
	ActionEmptyTrash   = "empty-trash"   // 清空回收站
	ActionExportZip    = "export-zip"    // 打包导出整个笔记本为 Zip 压缩包
	ActionImportFile   = "import-file"   // 导入外部文件到随手记
	ActionHardDelete   = "hard-delete"   // 彻底从磁盘删除节点（不经过回收站）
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
	Pinned    bool   `json:"pinned"`    // 是否置顶
	InTrash   bool   `json:"inTrash"`   // 是否在回收站中
	CreatedAt string `json:"createdAt"` // 创建时间
	UpdatedAt string `json:"updatedAt"` // 最近修改时间
}

// StorageData 描述持久化的本地存储结构。
type StorageData struct {
	IDMap    map[string]string `json:"idMap,omitempty"`
	Revision string            `json:"revision"`
	ActiveID string            `json:"activeId"`
	OpenTabs []string          `json:"openTabs,omitempty"`
	Nodes    []Node            `json:"nodes"`
	Trash    []Node            `json:"trash,omitempty"`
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
	Force    bool     `json:"force,omitempty"` // 是否强制覆盖保存（解决版本冲突）
	Revision string   `json:"revision"`
	Action   string   `json:"action"`   // 操作名
	ActiveID string   `json:"activeId"` // 激活的文件 ID
	OpenTabs []string `json:"openTabs"` // 当前打开的 Tab ID 列表
	Nodes    []Node   `json:"nodes"`    // 节点列表 (save-all 时传入)
	ID       string   `json:"id"`       // 目标节点 ID
	Name     string   `json:"name"`     // 导入文件名
	Content  string   `json:"content"`  // 导入内容
	ParentID string   `json:"parentId"` // 导入时的父节点 ID
}
