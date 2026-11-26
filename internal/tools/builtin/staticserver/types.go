// types.go: 静态文件服务器数据结构、Action 常量与 Tool 结构定义
package staticserver

import (
	"net"
	"net/http"
	"sync"
)

// 工具 Action 定义。
const (
	ActionStatus      = "status"       // 查询当前服务器状态
	ActionStart       = "start"        // 启动静态文件服务器
	ActionStop        = "stop"         // 停止静态文件服务器
	ActionSelectDir   = "select-dir"   // 选择本地文件目录
	ActionOpenBrowser = "open-browser" // 在浏览器中打开 URL
	ActionOpenDir     = "open-dir"     // 在资源管理器中打开目录
	ActionClearLogs   = "clear-logs"   // 清空实时访问日志
)

// ToolID 是该工具在注册中心中的唯一标识。
const ToolID = "static-server"

// LogEntry 记录一条 HTTP 访问日志。
type LogEntry struct {
	ID        int64  `json:"id"`
	Time      string `json:"time"`
	IP        string `json:"ip"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	Status    int    `json:"status"`
	ElapsedMs int64  `json:"elapsedMs"`
	Size      string `json:"size"`
}

// Payload 前端传入的参数。
type Payload struct {
	Action        string `json:"action"`
	Dir           string `json:"dir"`
	Port          int    `json:"port"`
	EnableCors    bool   `json:"enableCors"`
	EnableDirList bool   `json:"enableDirList"`
	EnableSpa     bool   `json:"enableSpa"`
	URL           string `json:"url"`
}

// ServerStatus 返回给前端的状态响应数据结构。
type ServerStatus struct {
	Running          bool       `json:"running"`
	Dir              string     `json:"dir"`
	Port             int        `json:"port"`
	PortFallbackFrom int        `json:"portFallbackFrom,omitempty"`
	EnableCors       bool       `json:"enableCors"`
	EnableDirList    bool       `json:"enableDirList"`
	EnableSpa        bool       `json:"enableSpa"`
	URLs             []string   `json:"urls"`
	ReqCount         int64      `json:"reqCount"`
	Logs             []LogEntry `json:"logs"`
}

// Tool 实现 tools.Tool 接口。
type Tool struct {
	lifecycleMu   sync.Mutex
	mu            sync.RWMutex
	server        *http.Server
	listener      net.Listener
	running       bool
	dir           string
	port          int
	enableCors    bool
	enableDirList bool
	enableSpa     bool
	reqCount      int64
	logIDCounter  int64
	logs          []LogEntry
	maxLogs       int
}
