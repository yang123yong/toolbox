// Package serialdebugger types.go: 统一存放串口调试工具的 Action 常量、数据模型与请求响应结构体。
package serialdebugger

const ToolID = "serial-debugger"

// Action 常量定义
const (
	ActionStatus     = "status"
	ActionGetPorts   = "get-ports"
	ActionOpen       = "open"
	ActionClose      = "close"
	ActionSend       = "send"
	ActionClearLogs  = "clear-logs"
	ActionResetCount = "reset-counts"
	ActionSetDTR     = "set-dtr"
	ActionSetRTS     = "set-rts"
)

// LogMsg 单条收发日志
type LogMsg struct {
	ID        int64  `json:"id"`
	Time      string `json:"time"`
	Direction string `json:"direction"` // "rx" (接收) | "tx" (发送) | "sys" (系统提示)
	Port      string `json:"port"`      // 串口名
	Format    string `json:"format"`    // "text" | "hex"
	Text      string `json:"text"`      // 文本形式
	Hex       string `json:"hex"`       // 16进制形式
	Size      int    `json:"size"`      // 字节数
}

// PortConfig 串口参数结构
type PortConfig struct {
	Port     string  `json:"port"`     // COM 端口名，如 COM3
	BaudRate int     `json:"baudRate"` // 波特率，如 9600, 115200
	DataBits int     `json:"dataBits"` // 数据位：5, 6, 7, 8
	StopBits float64 `json:"stopBits"` // 停止位：1, 1.5, 2
	Parity   string  `json:"parity"`   // 校验位："none", "odd", "even", "mark", "space"
}

// StatusResult 当前状态返回结果
type StatusResult struct {
	Connected bool       `json:"connected"`
	Config    PortConfig `json:"config"`
	Ports     []string   `json:"ports"`
	DTR       bool       `json:"dtr"`
	RTS       bool       `json:"rts"`
	RxBytes   int64      `json:"rxBytes"`
	TxBytes   int64      `json:"txBytes"`
	Logs      []LogMsg   `json:"logs"`
}

// RequestPayload 统一请求入参
type RequestPayload struct {
	Action     string  `json:"action"`
	Port       string  `json:"port"`
	BaudRate   int     `json:"baudRate"`
	DataBits   int     `json:"dataBits"`
	StopBits   float64 `json:"stopBits"`
	Parity     string  `json:"parity"`
	DTR        bool    `json:"dtr"`
	RTS        bool    `json:"rts"`
	DataType   string  `json:"dataType"` // "text" | "hex"
	Data       string  `json:"data"`
	AppendCrlf bool    `json:"appendCrlf"`
	SinceLogID int64   `json:"sinceId"` // 仅返回 ID 大于该值的增量日志（0 表示全量）
}
