// Package lanipscan 统一存放局域网 IP 扫描与端口扫描领域的数据模型、请求 Payload 与 Action 常量
package lanipscan

// Action 常量定义
const (
	ActionGetInterfaces   = "get-interfaces"
	ActionStartScan       = "start-scan"
	ActionGetProgress     = "get-progress"
	ActionStopScan        = "stop-scan"
	ActionExport          = "export"
	ActionExecCmd         = "exec-cmd"
	ActionPortScan        = "port-scan"
	ActionGetPortProgress = "get-port-progress"
	ActionStopPortScan    = "stop-port-scan"
)

// NetworkInterface 网卡信息
type NetworkInterface struct {
	Name    string `json:"name"`    // 网卡名称
	IP      string `json:"ip"`      // IPv4 地址
	Mask    string `json:"mask"`    // 子网掩码
	Prefix  string `json:"prefix"`  // 网段前缀，如 "192.168.11"
	Virtual bool   `json:"virtual"` // 是否为虚拟/隧道网卡
}

// HostResult 单个 IP 的扫描结果
type HostResult struct {
	Host     int    `json:"host"`     // 主机号 (1..254)
	IP       string `json:"ip"`       // 完整 IP，如 "192.168.11.1"
	Status   string `json:"status"`   // "unscanned" | "online" | "offline"
	RTTMs    int64  `json:"rttMs"`    // 响应时间 (ms)，-1 表示超时/不通
	MAC      string `json:"mac"`      // MAC 地址 (若有)
	Hostname string `json:"hostname"` // 主机名 (若有)
}

// ProgressResult 进度与结果
type ProgressResult struct {
	Scanning     bool         `json:"scanning"`
	Continuous   bool         `json:"continuous"`
	Round        int          `json:"round"`
	Prefix       string       `json:"prefix"`
	ScannedCount int          `json:"scannedCount"`
	TotalOnline  int          `json:"totalOnline"`
	TotalOffline int          `json:"totalOffline"`
	Items        []HostResult `json:"items"`
}

// PortResultItem 单个端口探测结果
type PortResultItem struct {
	IP    string `json:"ip"`
	Port  int    `json:"port"`
	Open  bool   `json:"open"`
	RTTMs int64  `json:"rttMs"`
}

// PortScanProgress 端口扫描实时进度
type PortScanProgress struct {
	Scanning     bool             `json:"scanning"`
	TotalPorts   int              `json:"totalPorts"`
	ScannedCount int              `json:"scannedCount"`
	OpenCount    int              `json:"openCount"`
	Logs         []string         `json:"logs"`
	OpenResults  []PortResultItem `json:"openResults"`
}

// Payload 前端传入参数
type Payload struct {
	Action      string       `json:"action"`
	Prefix      string       `json:"prefix"`      // 网段前缀，如 "192.168.11"
	CmdType     string       `json:"cmdType"`     // 命令类型: "ping", "tracert", "telnet", "netstat", "arp", "share", "browser"
	TargetIP    string       `json:"targetIp"`    // 目标 IP 地址
	Mode        string       `json:"mode"`        // "single-range" | "single-list" | "subnet-list" | "cidr"
	StartPort   int          `json:"startPort"`   // 开始端口 (如 1)
	EndPort     int          `json:"endPort"`     // 结束端口 (如 65535)
	PortListStr string       `json:"portListStr"` // 端口列表字符串 "80, 443, 22"
	Subnet      string       `json:"subnet"`      // IP网段 "192.168.11"
	StartHost   int          `json:"startHost"`   // 开始主机 1
	EndHost     int          `json:"endHost"`     // 结束主机 254
	IP1         int          `json:"ip1"`         // CIDR IP 段
	IP2         int          `json:"ip2"`
	IP3         int          `json:"ip3"`
	IP4         int          `json:"ip4"`
	CIDR        int          `json:"cidr"`
	TimeoutMs   int          `json:"timeoutMs"`  // 超时时间，默认 200ms
	IntervalMs  int          `json:"intervalMs"` // 轮询间隔时间 (ms)，默认 1000ms
	Continuous  bool         `json:"continuous"` // 是否开启实时持续监测
	Items       []HostResult `json:"items"`      // export 使用
}
