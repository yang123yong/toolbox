package codeeditor

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"toolbox/internal/tools"
)

const ToolID = "code-editor"

const (
	ActionOpenFile              = "open-file"
	ActionSaveFile              = "save-file"
	ActionSelectFile            = "select-file"
	ActionSelectSavePath        = "select-save-path"
	ActionSelectFolder          = "select-folder"
	ActionListDirectory         = "list-directory"
	ActionCheckContextMenu      = "check-context-menu"
	ActionRegisterContextMenu   = "register-context-menu"
	ActionUnregisterContextMenu = "unregister-context-menu"
)

type Payload struct {
	Action      string `json:"action"`
	FilePath    string `json:"filePath,omitempty"`
	DirPath     string `json:"dirPath,omitempty"`
	Content     string `json:"content,omitempty"`
	Encoding    string `json:"encoding,omitempty"`
	LineEnding  string `json:"lineEnding,omitempty"`
	Create      bool   `json:"create,omitempty"`
	DefaultDir  string `json:"defaultDir,omitempty"`
	DefaultName string `json:"defaultName,omitempty"`
}

type Tool struct {
	mu sync.Mutex
}

func New() *Tool {
	return &Tool{}
}

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "代码与文件编辑器",
		Description: "通用轻量级多标签代码与文本编辑器：支持打开编辑本机任意文件、打开文件夹以文件树浏览、日志/配置/常见代码语法高亮、GBK/UTF-8 智能编码转换、换行符转换与正则查找替换",
		Category:    tools.CatText,
		Tags:        []string{"编辑器", "代码", "文本", "打开文件", "打开文件夹", "文件树", "日志高亮", "配置高亮", "GBK", "语法高亮", "查找替换", "开发辅助"},
		Keywords: []string{
			"editor", "code", "text", "gbk", "utf8", "crlf", "lf", "syntax",
			"代码编辑器", "记事本", "打开文件", "打开文件夹", "文件树", "目录浏览", "文本编辑", "语法高亮", "日志高亮", "配置高亮", "编码转换",
		},
		Icon:     "code",
		Order:    20,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/代码编辑器使用说明.md",
		Degraded: "支持打开编辑本机任意路径的文本与代码文件，自动嗅探 GBK / UTF-8 编码与换行符",
	}
}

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

	switch p.Action {
	case ActionOpenFile:
		return t.openFile(p.FilePath)

	case ActionSaveFile:
		return t.saveFile(p.FilePath, p.Content, p.Encoding, p.LineEnding, p.Create)

	case ActionSelectFile:
		return t.selectFile(ctx, p.FilePath)

	case ActionSelectSavePath:
		return t.selectSavePath(ctx, p.DefaultDir, p.DefaultName)

	case ActionSelectFolder:
		return t.selectFolder(ctx, p.DefaultDir)

	case ActionListDirectory:
		return t.listDirectory(p.DirPath)

	case ActionCheckContextMenu:
		return map[string]any{"registered": CheckContextMenuRegistered()}, nil

	case ActionRegisterContextMenu:
		err := RegisterContextMenu()
		if err != nil {
			return map[string]any{"success": false, "error": err.Error()}, err
		}
		return map[string]any{"success": true, "message": "已成功添加到 Windows 资源管理器右键菜单！"}, nil

	case ActionUnregisterContextMenu:
		err := UnregisterContextMenu()
		if err != nil {
			return map[string]any{"success": false, "error": err.Error()}, err
		}
		return map[string]any{"success": true, "message": "已从 Windows 资源管理器右键菜单中移除。"}, nil

	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}
