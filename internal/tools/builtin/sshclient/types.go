// Package sshclient: SSH 远程终端与 SFTP 文件管理核心模型与常量定义
package sshclient

import (
	"io"
	"sync"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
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

	// 流式下载到本地（原生保存对话框，不经过 Base64 内存传输）
	ActionSFTPDownloadToLocal = "sftp_download_to_local"
	ActionSFTPCancelDownload  = "sftp_cancel_download"

	// 实时性能监控
	ActionGetSysMonitor = "get_sys_monitor"

	// 主机指纹信任确认
	ActionConfirmHostKey = "confirm_host_key"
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

	// 监控指标缓存与单会话防重入互斥锁
	monitorMu     sync.Mutex
	prevCPUTotal  uint64
	prevCPUIdle   uint64
	prevProcTicks map[int]uint64
	prevProcTime  time.Time
	prevNetBytes  map[string]netDevSample
	prevNetTime   time.Time
}

// isSessionClosed 在锁内读取会话关闭状态，避免与 closeSession 并发读写 isClosed 产生数据竞争
func (s *SSHSession) isSessionClosed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.isClosed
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

	// 主机指纹确认参数
	RequestID string `json:"requestId,omitempty"`
	Trust     bool   `json:"trust,omitempty"`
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
