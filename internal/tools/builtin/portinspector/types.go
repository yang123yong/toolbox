// types.go: 端口占用排查领域模型、请求载荷与结果数据结构定义
package portinspector

const ToolID = "port-inspector"

const (
	ActionListPorts    = "list-ports"
	ActionKillProcess  = "kill-process"
	ActionOpenLocation = "open-location"
	ActionOpenBrowser  = "open-browser"
)

// Payload 接收前端请求载荷
type Payload struct {
	Action   string `json:"action"`
	Protocol string `json:"protocol"` // all | tcp | udp
	State    string `json:"state"`    // all | listening | established
	Keyword  string `json:"keyword"`  // 模糊匹配端口或进程名
	PID      int    `json:"pid"`      // 用于 kill-process / open-location
	Path     string `json:"path"`     // 用于 open-location
	URL      string `json:"url"`      // 用于 open-browser
}

// PortItem 描述单个网络监听或连接端口详情
type PortItem struct {
	Protocol    string `json:"protocol"`    // TCP / UDP
	LocalAddr   string `json:"localAddr"`   // e.g. 0.0.0.0:8080 or [::]:8080
	LocalPort   int    `json:"localPort"`   // e.g. 8080
	ForeignAddr string `json:"foreignAddr"` // e.g. 0.0.0.0:0 or *:*
	State       string `json:"state"`       // LISTENING / ESTABLISHED / TIME_WAIT / -
	PID         int    `json:"pid"`         // 进程 PID
	ProcessName string `json:"processName"` // 进程名 e.g. node.exe / mysqld.exe
	ProcessPath string `json:"processPath"` // 进程完整可执行文件绝对路径
	IsSystem    bool   `json:"isSystem"`    // 是否为系统核心进程（禁止直接 kill）
}

// ListResult 包含端口列表及分类统计信息
type ListResult struct {
	Total       int        `json:"total"`
	Listening   int        `json:"listening"`
	Established int        `json:"established"`
	Items       []PortItem `json:"items"`
}

// KillResult 包含进程终止执行结果
type KillResult struct {
	Success bool   `json:"success"`
	PID     int    `json:"pid"`
	Message string `json:"message"`
}
