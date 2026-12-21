// Package sshclient: SSH 远程终端与 SFTP 文件管理内置模块
package sshclient

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"toolbox/internal/tools"
)

// Tool 实现 tools.Tool 接口
type Tool struct {
	mu              sync.RWMutex
	sessions        map[string]*SSHSession
	ctx             context.Context
	uploadCancels   map[string]context.CancelFunc
	downloadCancels map[string]context.CancelFunc
	closed          bool

	pendingConfirmMu sync.Mutex
	pendingConfirms  map[string]chan bool
}

// New 创建 SSH 工具实例
func New() *Tool {
	return &Tool{
		sessions:        make(map[string]*SSHSession),
		uploadCancels:   make(map[string]context.CancelFunc),
		downloadCancels: make(map[string]context.CancelFunc),
		pendingConfirms: make(map[string]chan bool),
	}
}

// Info 返回工具元信息
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "SSH 终端与 SFTP",
		Description: "远程 Linux 服务器管理利器：集成交互式终端、多会话并发、SFTP 远程文件浏览、快速上传下载与就地文本编辑",
		Category:    tools.CatCommunication,
		Tags:        []string{"SSH", "SFTP", "Linux终端", "远程连接", "Shell", "文件传输", "服务器管理"},
		Keywords: []string{
			"ssh", "sftp", "terminal", "linux", "shell", "xterm", "remote",
			"终端", "远程桌面", "命令行", "bash", "服务器",
		},
		Icon:     "terminal",
		Order:    15,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		Degraded: "支持标准 SSH-2 协议与 SFTP 子系统",
		DocPath:  "docs/SSH终端与SFTP工具使用说明.md",
	}
}

// Run 处理前端 Action 请求
func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	t.mu.Lock()
	t.ctx = ctx
	t.mu.Unlock()

	var p RequestPayload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	switch p.Action {
	case ActionTestConnection:
		return t.testConnection(&p)

	case ActionConnect:
		return t.connectSession(ctx, &p)

	case ActionWriteInput:
		return t.writeInput(p.SessionID, p.Input)

	case ActionResizePTY:
		return t.resizePTY(p.SessionID, p.Cols, p.Rows)

	case ActionCloseSession:
		return t.closeSession(p.SessionID)

	// SFTP 操作
	case ActionSFTPList:
		return t.sftpList(p.SessionID, p.Path)

	case ActionSFTPRead:
		return t.sftpRead(p.SessionID, p.Path, p.MaxBytes)

	case ActionSFTPWrite:
		return t.sftpWrite(p.SessionID, p.Path, p.Content, p.IsBase64)

	case ActionSFTPMkdir:
		return t.sftpMkdir(p.SessionID, p.Path)

	case ActionSFTPRemove:
		return t.sftpRemove(p.SessionID, p.Path, p.IsDir)

	case ActionSFTPRename:
		return t.sftpRename(p.SessionID, p.OldPath, p.NewPath)

	case ActionSFTPDownload:
		return t.sftpDownload(p.SessionID, p.Path)

	case ActionSFTPDownloadToLocal:
		return t.sftpDownloadToLocal(ctx, p.SessionID, p.Path)

	case ActionSFTPCancelDownload:
		return t.sftpCancelDownload(p.SessionID)

	case ActionSFTPUpload:
		return t.sftpUpload(p.SessionID, p.Path, p.Content, p.IsBase64)

	case ActionSFTPUploadDir:
		return t.sftpUploadDir(ctx, p.SessionID, p.Path)

	case ActionSFTPUploadFiles:
		return t.sftpUploadFiles(ctx, p.SessionID, p.Path)

	case ActionSFTPCancelUpload:
		return t.sftpCancelUpload(p.SessionID)

	case ActionGetSysMonitor:
		return t.getSysMonitor(p.SessionID)

	case ActionConfirmHostKey:
		return t.resolveConfirmHostKey(p.RequestID, p.Trust)

	default:
		return nil, fmt.Errorf("未知操作类型: %s", p.Action)
	}
}

// resolveConfirmHostKey 将前端的主机密钥信任结果传递给挂起的 SSH 握手流程
func (t *Tool) resolveConfirmHostKey(requestID string, trust bool) (any, error) {
	t.pendingConfirmMu.Lock()
	ch, ok := t.pendingConfirms[requestID]
	t.pendingConfirmMu.Unlock()
	if !ok {
		return map[string]any{"ok": false, "message": "指纹确认请求已失效或不存在"}, nil
	}
	select {
	case ch <- trust:
	default:
	}
	return map[string]any{"ok": true}, nil
}
