// Package sshclient: SSH 远程终端与 SFTP 文件管理内置模块
package sshclient

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	posixpath "path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/sftp"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/ssh"

	"toolbox/internal/tools"
)

const (
	ToolID = "ssh-client"

	ActionTestConnection = "test_connection"
	ActionConnect        = "connect"
	ActionWriteInput     = "write_input"
	ActionResizePTY      = "resize_pty"
	ActionCloseSession   = "close_session"

	// SFTP 相关操作
	ActionSFTPList         = "sftp_list"
	ActionSFTPRead         = "sftp_read"
	ActionSFTPWrite        = "sftp_write"
	ActionSFTPMkdir        = "sftp_mkdir"
	ActionSFTPRemove       = "sftp_remove"
	ActionSFTPRename       = "sftp_rename"
	ActionSFTPUpload       = "sftp_upload"
	ActionSFTPUploadDir    = "sftp_upload_dir"
	ActionSFTPUploadFiles  = "sftp_upload_files"
	ActionSFTPCancelUpload = "sftp_cancel_upload"
	ActionSFTPDownload     = "sftp_download"
	ActionSFTPGetStat      = "sftp_stat"
)

// SSHSession 单个已建立的 SSH 会话状态
type SSHSession struct {
	ID          string
	Host        string
	Port        int
	Username    string
	Client      *ssh.Client
	Session     *ssh.Session
	Stdin       io.WriteCloser
	SFTPClient  *sftp.Client
	ConnectedAt time.Time
	mu          sync.Mutex
	isClosed    bool
}

// Tool 实现 tools.Tool 接口
type Tool struct {
	mu            sync.RWMutex
	sessions      map[string]*SSHSession
	ctx           context.Context
	uploadCancels map[string]context.CancelFunc
}

// New 创建 SSH 工具实例
func New() *Tool {
	return &Tool{
		sessions:      make(map[string]*SSHSession),
		uploadCancels: make(map[string]context.CancelFunc),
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

// RequestPayload 前端请求载荷
type RequestPayload struct {
	Action    string `json:"action"`
	SessionID string `json:"sessionId,omitempty"`

	// 连接参数
	Host       string `json:"host,omitempty"`
	Port       int    `json:"port,omitempty"`
	Username   string `json:"username,omitempty"`
	AuthType   string `json:"authType,omitempty"` // password | key
	Password   string `json:"password,omitempty"`
	PrivateKey string `json:"privateKey,omitempty"`
	Passphrase string `json:"passphrase,omitempty"`

	// 终端参数
	Input string `json:"input,omitempty"`
	Cols  int    `json:"cols,omitempty"`
	Rows  int    `json:"rows,omitempty"`

	// SFTP 文件管理参数
	Path     string `json:"path,omitempty"`
	OldPath  string `json:"oldPath,omitempty"`
	NewPath  string `json:"newPath,omitempty"`
	Content  string `json:"content,omitempty"`
	IsBase64 bool   `json:"isBase64,omitempty"`
	IsDir    bool   `json:"isDir,omitempty"`
	MaxBytes int64  `json:"maxBytes,omitempty"`
}

// FileEntry 远程文件条目
type FileEntry struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	Size      int64  `json:"size"`
	Mode      string `json:"mode"`
	IsDir     bool   `json:"isDir"`
	IsSymlink bool   `json:"isSymlink"`
	ModTime   string `json:"modTime"`
	Ext       string `json:"ext"`
	Readable  bool   `json:"readable"`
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

	case ActionSFTPUpload:
		return t.sftpUpload(p.SessionID, p.Path, p.Content, p.IsBase64)

	case ActionSFTPUploadDir:
		return t.sftpUploadDir(t.ctx, p.SessionID, p.Path)

	case ActionSFTPUploadFiles:
		return t.sftpUploadFiles(t.ctx, p.SessionID, p.Path)

	case ActionSFTPCancelUpload:
		return t.sftpCancelUpload(p.SessionID)

	default:
		return nil, fmt.Errorf("未知操作类型: %s", p.Action)
	}
}

// buildSSHClientConfig 构建 SSH 客户端配置
func (t *Tool) buildSSHClientConfig(p *RequestPayload) (*ssh.ClientConfig, error) {
	if p.Port <= 0 {
		p.Port = 22
	}
	if p.Username == "" {
		p.Username = "root"
	}

	var authMethods []ssh.AuthMethod

	if p.AuthType == "key" {
		if p.PrivateKey == "" {
			return nil, errors.New("私钥内容不能为空")
		}

		var signer ssh.Signer
		var err error

		keyBytes := []byte(p.PrivateKey)
		// 检查是否为本地文件路径
		if _, statErr := os.Stat(p.PrivateKey); statErr == nil {
			if fileData, readErr := os.ReadFile(p.PrivateKey); readErr == nil {
				keyBytes = fileData
			}
		}

		if p.Passphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase(keyBytes, []byte(p.Passphrase))
		} else {
			signer, err = ssh.ParsePrivateKey(keyBytes)
		}

		if err != nil {
			return nil, fmt.Errorf("私钥解析失败: %w", err)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	} else {
		// 默认密码认证
		authMethods = append(authMethods, ssh.Password(p.Password))
	}

	config := &ssh.ClientConfig{
		User:            p.Username,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // 桌面调试工具场景允许动态主机连接
		Timeout:         10 * time.Second,
	}

	return config, nil
}

// testConnection 测试主机连接是否成功
func (t *Tool) testConnection(p *RequestPayload) (map[string]any, error) {
	config, err := t.buildSSHClientConfig(p)
	if err != nil {
		return nil, err
	}

	addr := net.JoinHostPort(p.Host, fmt.Sprintf("%d", p.Port))
	conn, err := net.DialTimeout("tcp", addr, config.Timeout)
	if err != nil {
		return nil, fmt.Errorf("TCP 网络连通失败: %w", err)
	}
	defer conn.Close()

	sshConn, chans, reqs, err := ssh.NewClientConn(conn, addr, config)
	if err != nil {
		return nil, fmt.Errorf("SSH 身份鉴权失败: %w", err)
	}
	defer sshConn.Close()
	_ = chans
	_ = reqs

	return map[string]any{
		"success": true,
		"message": fmt.Sprintf("成功连接至 %s@%s:%d", p.Username, p.Host, p.Port),
	}, nil
}

// connectSession 建立 SSH 交互会话并启动伪终端
func (t *Tool) connectSession(ctx context.Context, p *RequestPayload) (map[string]any, error) {
	config, err := t.buildSSHClientConfig(p)
	if err != nil {
		return nil, err
	}

	addr := net.JoinHostPort(p.Host, fmt.Sprintf("%d", p.Port))
	client, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		return nil, fmt.Errorf("连接远程主机失败: %w", err)
	}

	session, err := client.NewSession()
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("创建 SSH 会话失败: %w", err)
	}

	cols := p.Cols
	if cols <= 0 {
		cols = 100
	}
	rows := p.Rows
	if rows <= 0 {
		rows = 30
	}

	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}

	if err := session.RequestPty("xterm-256color", rows, cols, modes); err != nil {
		session.Close()
		client.Close()
		return nil, fmt.Errorf("申请 PTY 伪终端失败: %w", err)
	}

	stdin, err := session.StdinPipe()
	if err != nil {
		session.Close()
		client.Close()
		return nil, fmt.Errorf("创建标准输入管道失败: %w", err)
	}

	stdout, err := session.StdoutPipe()
	if err != nil {
		session.Close()
		client.Close()
		return nil, fmt.Errorf("创建标准输出管道失败: %w", err)
	}

	stderr, err := session.StderrPipe()
	if err != nil {
		session.Close()
		client.Close()
		return nil, fmt.Errorf("创建错误输出管道失败: %w", err)
	}

	if err := session.Shell(); err != nil {
		session.Close()
		client.Close()
		return nil, fmt.Errorf("启动远程 Shell 失败: %w", err)
	}

	sessionID := uuid.New().String()

	sshSess := &SSHSession{
		ID:          sessionID,
		Host:        p.Host,
		Port:        p.Port,
		Username:    p.Username,
		Client:      client,
		Session:     session,
		Stdin:       stdin,
		ConnectedAt: time.Now(),
	}

	t.mu.Lock()
	t.sessions[sessionID] = sshSess
	t.mu.Unlock()

	// 启动数据流监听协程，Stdout 与 Stderr 汇聚推送到前端
	go t.pipeOutput(sessionID, stdout)
	go t.pipeOutput(sessionID, stderr)

	// 会话结束监听协程
	go func() {
		_ = session.Wait()
		t.closeSession(sessionID)
		if t.ctx != nil {
			wailsRuntime.EventsEmit(t.ctx, "ssh:close:"+sessionID, "会话已关闭")
		}
	}()

	return map[string]any{
		"sessionId": sessionID,
		"host":      p.Host,
		"port":      p.Port,
		"username":  p.Username,
	}, nil
}

// pipeOutput 读取远程输出并通过 Wails 事件推送到前端
func (t *Tool) pipeOutput(sessionID string, r io.Reader) {
	buf := make([]byte, 4096)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			t.mu.RLock()
			currentCtx := t.ctx
			t.mu.RUnlock()

			if currentCtx != nil {
				// 将终端原始 ANSI 字节转成 Base64 传递，避免二进制乱码或截断
				encoded := base64.StdEncoding.EncodeToString(buf[:n])
				wailsRuntime.EventsEmit(currentCtx, "ssh:output:"+sessionID, encoded)
			}
		}
		if err != nil {
			break
		}
	}
}

// writeInput 发送键盘输入到 SSH 终端
func (t *Tool) writeInput(sessionID string, data string) (map[string]any, error) {
	t.mu.RLock()
	sess, ok := t.sessions[sessionID]
	t.mu.RUnlock()

	if !ok || sess == nil || sess.isClosed {
		return nil, errors.New("会话不存在或已断开")
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()

	if sess.Stdin == nil {
		return nil, errors.New("标准输入不可用")
	}

	_, err := sess.Stdin.Write([]byte(data))
	if err != nil {
		return nil, fmt.Errorf("写入终端失败: %w", err)
	}

	return map[string]any{"success": true}, nil
}

// resizePTY 调整伪终端窗口尺寸
func (t *Tool) resizePTY(sessionID string, cols, rows int) (map[string]any, error) {
	if cols <= 0 || rows <= 0 {
		return nil, errors.New("尺寸参数无效")
	}

	t.mu.RLock()
	sess, ok := t.sessions[sessionID]
	t.mu.RUnlock()

	if !ok || sess == nil || sess.isClosed {
		return nil, errors.New("会话不存在或已断开")
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()

	if sess.Session != nil {
		_ = sess.Session.WindowChange(rows, cols)
	}

	return map[string]any{"success": true}, nil
}

// closeSession 主动关闭指定会话
func (t *Tool) closeSession(sessionID string) (map[string]any, error) {
	t.mu.Lock()
	sess, ok := t.sessions[sessionID]
	delete(t.sessions, sessionID)
	t.mu.Unlock()

	if !ok || sess == nil {
		return map[string]any{"success": true}, nil
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()

	if sess.isClosed {
		return map[string]any{"success": true}, nil
	}
	sess.isClosed = true

	if sess.SFTPClient != nil {
		_ = sess.SFTPClient.Close()
		sess.SFTPClient = nil
	}
	if sess.Stdin != nil {
		_ = sess.Stdin.Close()
	}
	if sess.Session != nil {
		_ = sess.Session.Close()
	}
	if sess.Client != nil {
		_ = sess.Client.Close()
	}

	return map[string]any{"success": true}, nil
}

// getSFTPClient 获取或复用当前 SSH 会话上的 SFTP 客户端
func (t *Tool) getSFTPClient(sessionID string) (*sftp.Client, error) {
	t.mu.RLock()
	sess, ok := t.sessions[sessionID]
	t.mu.RUnlock()

	if !ok || sess == nil || sess.isClosed {
		return nil, errors.New("SSH 会话不存在或已断开")
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()

	if sess.SFTPClient != nil {
		return sess.SFTPClient, nil
	}

	sftpClient, err := sftp.NewClient(sess.Client)
	if err != nil {
		return nil, fmt.Errorf("创建 SFTP 客户端失败: %w", err)
	}

	sess.SFTPClient = sftpClient
	return sftpClient, nil
}

// sftpList 列出远程路径文件
func (t *Tool) sftpList(sessionID string, targetPath string) (map[string]any, error) {
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	if targetPath == "" || targetPath == "~" {
		targetPath = "."
	}

	// 解析真实路径
	realPath, err := client.RealPath(targetPath)
	if err != nil {
		realPath = targetPath
	}

	rawEntries, err := client.ReadDir(realPath)
	if err != nil {
		return nil, fmt.Errorf("读取目录失败: %w", err)
	}

	entries := make([]FileEntry, 0, len(rawEntries))
	for _, f := range rawEntries {
		name := f.Name()
		entryPath := filepath.ToSlash(filepath.Join(realPath, name))
		isSymlink := (f.Mode() & os.ModeSymlink) != 0

		entries = append(entries, FileEntry{
			Name:      name,
			Path:      entryPath,
			Size:      f.Size(),
			Mode:      f.Mode().String(),
			IsDir:     f.IsDir(),
			IsSymlink: isSymlink,
			ModTime:   f.ModTime().Format("2006-01-02 15:04:05"),
			Ext:       stringsToLower(filepath.Ext(name)),
			Readable:  true,
		})
	}

	return map[string]any{
		"currentPath": realPath,
		"entries":     entries,
	}, nil
}

// sftpRead 读取远程文本文件内容
func (t *Tool) sftpRead(sessionID string, path string, maxBytes int64) (map[string]any, error) {
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	if maxBytes <= 0 {
		maxBytes = 2 * 1024 * 1024 // 默认最大 2MB 预览
	}

	stat, err := client.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("获取文件属性失败: %w", err)
	}

	if stat.IsDir() {
		return nil, errors.New("目标是目录而非文件")
	}

	file, err := client.Open(path)
	if err != nil {
		return nil, fmt.Errorf("打开远程文件失败: %w", err)
	}
	defer file.Close()

	buf := make([]byte, maxBytes)
	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		return nil, fmt.Errorf("读取文件内容失败: %w", err)
	}

	data := buf[:n]
	isBinary := isBinaryData(data)
	var content string
	if isBinary {
		content = base64.StdEncoding.EncodeToString(data)
	} else {
		content = string(data)
	}

	return map[string]any{
		"path":      path,
		"size":      stat.Size(),
		"isBinary":  isBinary,
		"content":   content,
		"truncated": stat.Size() > int64(n),
	}, nil
}

// sftpWrite 写入保存远程文本或二进制文件 (自动递归确保父目录存在)
func (t *Tool) sftpWrite(sessionID string, remotePath string, content string, isBase64 bool) (map[string]any, error) {
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	var data []byte
	if isBase64 {
		decoded, err := base64.StdEncoding.DecodeString(content)
		if err != nil {
			return nil, fmt.Errorf("Base64 解码失败: %w", err)
		}
		data = decoded
	} else {
		data = []byte(content)
	}

	cleanPath := strings.ReplaceAll(remotePath, "\\", "/")
	// 自动确保目标文件所在的上层目录存在 (支持整个文件夹递归上传)
	parentDir := posixpath.Dir(cleanPath)
	if parentDir != "" && parentDir != "." && parentDir != "/" {
		_ = client.MkdirAll(parentDir)
	}

	file, err := client.OpenFile(cleanPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		return nil, fmt.Errorf("无法创建/打开文件: %w", err)
	}
	defer file.Close()

	if _, err := file.Write(data); err != nil {
		return nil, fmt.Errorf("写入文件失败: %w", err)
	}

	return map[string]any{
		"success": true,
		"size":    len(data),
	}, nil
}

// sftpMkdir 创建远程目录 (支持递归多级创建)
func (t *Tool) sftpMkdir(sessionID string, pathStr string) (map[string]any, error) {
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	cleanPath := strings.ReplaceAll(pathStr, "\\", "/")
	if err := client.MkdirAll(cleanPath); err != nil {
		return nil, fmt.Errorf("创建目录失败: %w", err)
	}

	return map[string]any{"success": true, "path": cleanPath}, nil
}

// sftpRemove 递归删除远程文件或目录 (支持非空目录)
func (t *Tool) sftpRemove(sessionID string, path string, isDir bool) (map[string]any, error) {
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	cleanPath := posixpath.Clean(strings.ReplaceAll(path, "\\", "/"))
	if cleanPath == "" || cleanPath == "." || cleanPath == "/" {
		return nil, errors.New("禁止删除根目录或当前目录")
	}

	if isDir {
		if err := client.RemoveAll(cleanPath); err != nil {
			return nil, fmt.Errorf("删除目录失败: %w", err)
		}
	} else {
		if err := client.Remove(cleanPath); err != nil {
			if errAll := client.RemoveAll(cleanPath); errAll != nil {
				return nil, fmt.Errorf("删除文件失败: %w", err)
			}
		}
	}

	return map[string]any{"success": true}, nil
}

// sftpRename 重命名远程文件/目录
func (t *Tool) sftpRename(sessionID string, oldPath, newPath string) (map[string]any, error) {
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	if err := client.Rename(oldPath, newPath); err != nil {
		return nil, fmt.Errorf("重命名失败: %w", err)
	}

	return map[string]any{"success": true}, nil
}

// sftpDownload 下载文件内容（Base64 形式返回给前端）
func (t *Tool) sftpDownload(sessionID string, path string) (map[string]any, error) {
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	file, err := client.Open(path)
	if err != nil {
		return nil, fmt.Errorf("打开远程文件失败: %w", err)
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("获取文件大小失败: %w", err)
	}

	// 限制下载单文件大小 (最高 50MB 内存模式传输)
	if stat.Size() > 50*1024*1024 {
		return nil, errors.New("文件过大（超过 50MB），暂不支持内存下载")
	}

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("读取远程数据失败: %w", err)
	}

	return map[string]any{
		"filename": stat.Name(),
		"size":     stat.Size(),
		"base64":   base64.StdEncoding.EncodeToString(data),
	}, nil
}

// sftpUpload 上传数据到远程文件
func (t *Tool) sftpUpload(sessionID string, path string, content string, isBase64 bool) (map[string]any, error) {
	return t.sftpWrite(sessionID, path, content, isBase64)
}

// sftpCancelUpload 取消当前会话的后台上传
func (t *Tool) sftpCancelUpload(sessionID string) (map[string]any, error) {
	t.mu.Lock()
	cancel, ok := t.uploadCancels[sessionID]
	if ok && cancel != nil {
		cancel()
		delete(t.uploadCancels, sessionID)
	}
	t.mu.Unlock()
	return map[string]any{"success": true}, nil
}

// sftpUploadDir 调用原生系统文件夹选择框，并在后台将整目录递归流式上传至 SFTP 目标路径
func (t *Tool) sftpUploadDir(ctx context.Context, sessionID string, remoteDir string) (map[string]any, error) {
	if ctx == nil {
		return nil, errors.New("上下文无效")
	}
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	selected, err := wailsRuntime.OpenDirectoryDialog(ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择要上传的文件夹",
	})
	if err != nil {
		return nil, fmt.Errorf("选择文件夹失败: %w", err)
	}
	if selected == "" {
		return map[string]any{"cancelled": true}, nil
	}

	type itemToUpload struct {
		localPath string
		relPath   string
		isDir     bool
	}

	var items []itemToUpload
	baseFolder := filepath.Base(selected)

	err = filepath.Walk(selected, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(selected, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		uploadRel := filepath.ToSlash(filepath.Join(baseFolder, rel))
		items = append(items, itemToUpload{
			localPath: path,
			relPath:   uploadRel,
			isDir:     info.IsDir(),
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("扫描本地文件夹失败: %w", err)
	}

	// 空目录兜底支持
	if len(items) == 0 {
		items = append(items, itemToUpload{
			localPath: selected,
			relPath:   baseFolder,
			isDir:     true,
		})
	}

	cleanRemoteDir := strings.ReplaceAll(remoteDir, "\\", "/")
	if cleanRemoteDir == "" || cleanRemoteDir == "." {
		cleanRemoteDir = "."
	}

	uploadCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	t.mu.Lock()
	t.uploadCancels[sessionID] = cancel
	t.mu.Unlock()

	defer func() {
		t.mu.Lock()
		delete(t.uploadCancels, sessionID)
		t.mu.Unlock()
	}()

	total := len(items)
	successCount := 0
	failCount := 0

	emitProgress := func(current int, currentName string, percent int, active bool) {
		wailsRuntime.EventsEmit(ctx, "sftp:upload-progress:"+sessionID, map[string]any{
			"active":      active,
			"current":     current,
			"total":       total,
			"currentName": currentName,
			"percent":     percent,
		})
	}

	emitProgress(0, "正在连接并准备上传...", 0, true)

	for i, item := range items {
		select {
		case <-uploadCtx.Done():
			emitProgress(i, "已取消上传", int((float64(i)/float64(total))*100), false)
			return map[string]any{
				"success":      false,
				"cancelled":    true,
				"total":        total,
				"successCount": successCount,
				"failCount":    failCount,
			}, nil
		default:
		}

		targetRemotePath := posixpath.Join(cleanRemoteDir, item.relPath)
		percent := int((float64(i+1) / float64(total)) * 100)
		emitProgress(i+1, item.relPath, percent, true)

		if item.isDir {
			if err := client.MkdirAll(targetRemotePath); err != nil {
				failCount++
			} else {
				successCount++
			}
			continue
		}

		parentDir := posixpath.Dir(targetRemotePath)
		if parentDir != "" && parentDir != "." && parentDir != "/" {
			_ = client.MkdirAll(parentDir)
		}

		func() {
			localFile, err := os.Open(item.localPath)
			if err != nil {
				failCount++
				return
			}
			defer localFile.Close()

			remoteFile, err := client.OpenFile(targetRemotePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
			if err != nil {
				failCount++
				return
			}
			defer remoteFile.Close()

			if _, err := io.Copy(remoteFile, localFile); err != nil {
				failCount++
			} else {
				successCount++
			}
		}()
	}

	emitProgress(total, "全部上传完成", 100, false)

	return map[string]any{
		"success":      true,
		"cancelled":    false,
		"total":        total,
		"successCount": successCount,
		"failCount":    failCount,
	}, nil
}

// sftpUploadFiles 调用原生系统多文件选择框，并在后台流式上传至 SFTP 目标路径
func (t *Tool) sftpUploadFiles(ctx context.Context, sessionID string, remoteDir string) (map[string]any, error) {
	if ctx == nil {
		return nil, errors.New("上下文无效")
	}
	client, err := t.getSFTPClient(sessionID)
	if err != nil {
		return nil, err
	}

	selectedFiles, err := wailsRuntime.OpenMultipleFilesDialog(ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择要上传的文件",
	})
	if err != nil {
		return nil, fmt.Errorf("选择文件失败: %w", err)
	}
	if len(selectedFiles) == 0 {
		return map[string]any{"cancelled": true}, nil
	}

	cleanRemoteDir := strings.ReplaceAll(remoteDir, "\\", "/")
	if cleanRemoteDir == "" || cleanRemoteDir == "." {
		cleanRemoteDir = "."
	}

	uploadCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	t.mu.Lock()
	t.uploadCancels[sessionID] = cancel
	t.mu.Unlock()

	defer func() {
		t.mu.Lock()
		delete(t.uploadCancels, sessionID)
		t.mu.Unlock()
	}()

	total := len(selectedFiles)
	successCount := 0
	failCount := 0

	emitProgress := func(current int, currentName string, percent int, active bool) {
		wailsRuntime.EventsEmit(ctx, "sftp:upload-progress:"+sessionID, map[string]any{
			"active":      active,
			"current":     current,
			"total":       total,
			"currentName": currentName,
			"percent":     percent,
		})
	}

	emitProgress(0, "正在连接并准备上传...", 0, true)

	for i, localPath := range selectedFiles {
		select {
		case <-uploadCtx.Done():
			emitProgress(i, "已取消上传", int((float64(i)/float64(total))*100), false)
			return map[string]any{
				"success":      false,
				"cancelled":    true,
				"total":        total,
				"successCount": successCount,
				"failCount":    failCount,
			}, nil
		default:
		}

		fileName := filepath.Base(localPath)
		targetRemotePath := posixpath.Join(cleanRemoteDir, fileName)
		percent := int((float64(i+1) / float64(total)) * 100)
		emitProgress(i+1, fileName, percent, true)

		parentDir := posixpath.Dir(targetRemotePath)
		if parentDir != "" && parentDir != "." && parentDir != "/" {
			_ = client.MkdirAll(parentDir)
		}

		func() {
			localFile, err := os.Open(localPath)
			if err != nil {
				failCount++
				return
			}
			defer localFile.Close()

			remoteFile, err := client.OpenFile(targetRemotePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
			if err != nil {
				failCount++
				return
			}
			defer remoteFile.Close()

			if _, err := io.Copy(remoteFile, localFile); err != nil {
				failCount++
			} else {
				successCount++
			}
		}()
	}

	emitProgress(total, "全部上传完成", 100, false)

	return map[string]any{
		"success":      true,
		"cancelled":    false,
		"total":        total,
		"successCount": successCount,
		"failCount":    failCount,
	}, nil
}

func isBinaryData(data []byte) bool {
	checkLen := len(data)
	if checkLen > 512 {
		checkLen = 512
	}
	for i := 0; i < checkLen; i++ {
		if data[i] == 0 {
			return true
		}
	}
	return false
}

func stringsToLower(s string) string {
	b := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		b[i] = c
	}
	return string(b)
}
