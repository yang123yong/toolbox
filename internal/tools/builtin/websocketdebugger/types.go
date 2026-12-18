// Package websocketdebugger: WebSocket 调试工具类型定义、请求荷载与状态契约
package websocketdebugger

const (
	ToolID = "websocket-debugger"

	// 动作常量
	ActionStatus           = "status"
	ActionClientConnect    = "client_connect"
	ActionClientDisconnect = "client_disconnect"
	ActionClientSend       = "client_send"
	ActionServerStart      = "server_start"
	ActionServerStop       = "server_stop"
	ActionServerSend       = "server_send"
	ActionServerKick       = "server_kick"
	ActionClearLogs        = "clear_logs"

	// 消息方向
	DirTX  = "tx"  // 发送
	DirRX  = "rx"  // 接收
	DirSys = "sys" // 系统通知

	// 消息类型
	TypeMsgText   = "text"
	TypeMsgBinary = "binary"
	TypeMsgPing   = "ping"
	TypeMsgPong   = "pong"
	TypeMsgClose  = "close"
	TypeMsgError  = "error"
)

// Payload 前端请求参数荷载
type Payload struct {
	Action string `json:"action"`

	// 模式区分："client" 或 "server"
	Mode string `json:"mode,omitempty"`

	// 客户端连接参数
	URL               string            `json:"url,omitempty"`
	Headers           map[string]string `json:"headers,omitempty"`
	Protocols         []string          `json:"protocols,omitempty"`
	SkipTLS           bool              `json:"skipTLS,omitempty"`
	HeartbeatType     string            `json:"heartbeatType,omitempty"`     // "none" | "ping" | "text"
	HeartbeatInterval int               `json:"heartbeatInterval,omitempty"` // 秒
	HeartbeatText     string            `json:"heartbeatText,omitempty"`
	AutoReconnect     bool              `json:"autoReconnect,omitempty"`

	// 服务端启动参数
	Host string `json:"host,omitempty"`
	Port int    `json:"port,omitempty"`
	Path string `json:"path,omitempty"`

	// 发送参数
	ClientID   string `json:"clientId,omitempty"` // 服务端发送时指定的目标，"all" 或具体 ID
	Data       string `json:"data,omitempty"`     // 文本或 Hex 字符串
	DataType   string `json:"dataType,omitempty"` // "text" | "binary" | "json"
	IsPing     bool   `json:"isPing,omitempty"`
	SinceLogID int64  `json:"sinceId,omitempty"` // 仅返回 ID 大于该值的增量日志（0 表示全量）
}

// LogMsg 单条消息/日志记录
type LogMsg struct {
	ID         int64  `json:"id"`
	Time       string `json:"time"`
	Timestamp  int64  `json:"timestamp"`
	Mode       string `json:"mode"`      // "client" | "server"
	Direction  string `json:"direction"` // "tx" | "rx" | "sys"
	Type       string `json:"type"`      // "text" | "binary" | "ping" | "pong" | "close" | "error"
	ClientID   string `json:"clientId,omitempty"`
	RemoteAddr string `json:"remoteAddr,omitempty"`
	Data       string `json:"data"`
	Length     int    `json:"length"`
	IsJSON     bool   `json:"isJson"`
}

// ClientStatus 客户端实时状态
type ClientStatus struct {
	Connected          bool   `json:"connected"`
	TargetURL          string `json:"targetUrl"`
	LocalAddr          string `json:"localAddr"`
	HandshakeLatencyMs int64  `json:"handshakeLatencyMs"`
	ConnectedAt        string `json:"connectedAt"`
	RxBytes            int64  `json:"rxBytes"`
	TxBytes            int64  `json:"txBytes"`
	RxCount            int64  `json:"rxCount"`
	TxCount            int64  `json:"txCount"`
	LastError          string `json:"lastError"`
}

// ServerClientInfo 服务端当前已连接的单个客户端
type ServerClientInfo struct {
	ID          string `json:"id"`
	RemoteAddr  string `json:"remoteAddr"`
	ConnectedAt string `json:"connectedAt"`
	RxBytes     int64  `json:"rxBytes"`
	TxBytes     int64  `json:"txBytes"`
}

// ServerStatus 服务端实时状态
type ServerStatus struct {
	Running     bool               `json:"running"`
	ListenAddr  string             `json:"listenAddr"`
	Path        string             `json:"path"`
	ClientCount int                `json:"clientCount"`
	Clients     []ServerClientInfo `json:"clients"`
	RxBytes     int64              `json:"rxBytes"`
	TxBytes     int64              `json:"txBytes"`
	RxCount     int64              `json:"rxCount"`
	TxCount     int64              `json:"txCount"`
	LastError   string             `json:"lastError"`
}

// OverallStatus 聚合总体状态
type OverallStatus struct {
	Client ClientStatus `json:"client"`
	Server ServerStatus `json:"server"`
	Logs   []LogMsg     `json:"logs"`
}
