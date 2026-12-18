// Package tcpdebugger: TCP 调试工具领域类型定义与通信载荷模型
package tcpdebugger

import (
	"net"
	"time"
)

const ToolID = "tcp-debugger"

// Action 常量定义
const (
	ActionStatus           = "status"
	ActionClientConnect    = "client-connect"
	ActionClientDisconnect = "client-disconnect"
	ActionClientSend       = "client-send"
	ActionServerStart      = "server-start"
	ActionServerStop       = "server-stop"
	ActionServerSend       = "server-send"
	ActionServerKick       = "server-kick"
	ActionClearLogs        = "clear-logs"
)

// LogMsg 存储单条收发日志
type LogMsg struct {
	ID        int64  `json:"id"`
	Time      string `json:"time"`
	Direction string `json:"direction"` // "rx" (接收) 或 "tx" (发送) 或 "sys" (系统提示)
	Remote    string `json:"remote"`    // 对端地址
	Mode      string `json:"mode"`      // "client" 或 "server"
	Format    string `json:"format"`    // "text" 或 "hex"
	Text      string `json:"text"`      // 文本形式
	Hex       string `json:"hex"`       // 16进制形式
	Size      int    `json:"size"`      // 字节数
}

// ClientInfo 服务端视角下的连入客户端元信息
type ClientInfo struct {
	ID         string `json:"id"`
	RemoteAddr string `json:"remoteAddr"`
	ConnTime   string `json:"connTime"`
	RxBytes    int64  `json:"rxBytes"`
	TxBytes    int64  `json:"txBytes"`
}

// ClientStatus 客户端状态
type ClientStatus struct {
	Connected  bool   `json:"connected"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	TargetAddr string `json:"targetAddr"`
	LocalAddr  string `json:"localAddr"`
	RxBytes    int64  `json:"rxBytes"`
	TxBytes    int64  `json:"txBytes"`
}

// ServerStatus 服务端状态
type ServerStatus struct {
	Running   bool         `json:"running"`
	Host      string       `json:"host"`
	Port      int          `json:"port"`
	LocalAddr string       `json:"localAddr"`
	Clients   []ClientInfo `json:"clients"`
	RxBytes   int64        `json:"rxBytes"`
	TxBytes   int64        `json:"txBytes"`
}

// OverallStatus 返回给前端的整体汇总状态
type OverallStatus struct {
	Client ClientStatus `json:"client"`
	Server ServerStatus `json:"server"`
	Logs   []LogMsg     `json:"logs"`
}

// Payload 前端入参
type Payload struct {
	Action     string `json:"action"`
	Mode       string `json:"mode"`       // "client" 或 "server"
	Host       string `json:"host"`       // 客户端目标 Host
	Port       int    `json:"port"`       // 端口
	Data       string `json:"data"`       // 发送的数据内容
	DataType   string `json:"dataType"`   // "text" 或 "hex"
	AppendCRLF bool   `json:"appendCrlf"` // 是否追加 \r\n
	ClientID   string `json:"clientId"`   // 服务端发送的目标客户端 ID ("all" 表示全员)
	SinceLogID int64  `json:"sinceId"`    // 仅返回 ID 大于该值的增量日志（0 表示全量）
}

// internalClient 代表服务端维护的一个连入客户端连接
type internalClient struct {
	id         string
	remoteAddr string
	connTime   time.Time
	conn       net.Conn
	rxBytes    int64
	txBytes    int64
}
