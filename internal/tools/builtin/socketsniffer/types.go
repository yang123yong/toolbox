package socketsniffer

// FilterMode 过滤模式：包含 (include) 或 排除 (exclude)
type FilterMode string

const (
	FilterModeInclude FilterMode = "include" // 仅包含
	FilterModeExclude FilterMode = "exclude" // 除外
)

// PortRule 单条端口过滤规则
type PortRule struct {
	ID      string `json:"id"`
	Start   int    `json:"start"`   // 起始端口
	End     int    `json:"end"`     // 结束端口 (单端口时与 Start 相同)
	IsRange bool   `json:"isRange"` // 是否为范围端口
	Label   string `json:"label"`   // 规则展示文本，如 "80" 或 "8000-8080"
}

// PortFilterConfig 端口过滤配置
type PortFilterConfig struct {
	Enabled bool       `json:"enabled"` // 是否启用端口过滤
	Mode    FilterMode `json:"mode"`    // "include" (仅包含) 或 "exclude" (除外)
	Rules   []PortRule `json:"rules"`   // 端口规则列表
}

// DataBlockFormat 数据块格式：ascii 文本 或 hex 十六进制
type DataBlockFormat string

const (
	DataBlockASCII DataBlockFormat = "ascii"
	DataBlockHex   DataBlockFormat = "hex"
)

// DataBlockPosition 匹配位置：anywhere (任意位置) 或 offset (指定偏移)
type DataBlockPosition string

const (
	PositionAnywhere DataBlockPosition = "anywhere"
	PositionOffset   DataBlockPosition = "offset"
)

// DataBlockRule 单条数据块匹配规则
type DataBlockRule struct {
	ID            string            `json:"id"`
	Format        DataBlockFormat   `json:"format"`        // "ascii" 或 "hex"
	Pattern       string            `json:"pattern"`       // 匹配内容，如 "GET" 或 "48 54 54 50"
	Position      DataBlockPosition `json:"position"`      // "anywhere" 或 "offset"
	Offset        int               `json:"offset"`        // 偏移量 (当 Position 为 "offset" 时有效)
	CaseSensitive bool              `json:"caseSensitive"` // 是否区分大小写 (仅 ASCII 生效)
	Label         string            `json:"label"`         // 规则展示文本
}

// DataBlockItem 单条槽位数据块 (对应 IPTool 界面中的单行: 偏移、二进制数据区、文本数据区、长度)
type DataBlockItem struct {
	OffsetHex string `json:"offsetHex"` // 如 "0x0000"
	Offset    int    `json:"offset"`    // 解析后的十进制整数偏移，如 0
	HexData   string `json:"hexData"`   // 十六进制字符串，如 "73 63 6c 77"
	TextData  string `json:"textData"`  // 对应的 ASCII 文本字符串，如 "sclw"
	Length    int    `json:"length"`    // 数据长度 (字节)，如 4
}

// DataBlockFilterConfig 数据块匹配过滤配置 (完全参照经典 IPTool 规范)
type DataBlockFilterConfig struct {
	Enabled   bool            `json:"enabled"`   // 是否启用数据块过滤
	MatchMode string          `json:"matchMode"` // "specific" (特定位置的数据块匹配) 或 "anywhere" (任意位置的数据块匹配)
	Items     []DataBlockItem `json:"items"`     // 3 个槽位数据块规则
	Op1       string          `json:"op1"`       // "or" (或者) 或 "and" (并且) - 槽位0与槽位1之间的逻辑运算
	Op2       string          `json:"op2"`       // "or" (或者) 或 "and" (并且) - 槽位1与槽位2之间的逻辑运算

	// 兼容字段
	Mode  FilterMode      `json:"mode,omitempty"`
	Rules []DataBlockRule `json:"rules,omitempty"`
}

// FilterConfig 整合抓包分析过滤
type FilterConfig struct {
	PortFilter      PortFilterConfig      `json:"portFilter"`
	DataBlockFilter DataBlockFilterConfig `json:"dataBlockFilter"`
}

// TreeNode 协议分层解码树节点
type TreeNode struct {
	Label    string     `json:"label"` // 标题，如 "IPv4 header" 或 "Source IP: 104.18.34.75"
	Value    string     `json:"value"` // 概要或值
	Start    int        `json:"start"` // 在原始报文中的起始字节偏移 (-1 表示无特定字节对应)
	End      int        `json:"end"`   // 在原始报文中的结束字节偏移 (开区间，-1 表示无)
	Children []TreeNode `json:"children,omitempty"`
}

// PacketLog 单个被截获并解码的数据包
type PacketLog struct {
	Index       int64      `json:"index"`       // 序号 (0, 1, 2...)
	Time        string     `json:"time"`        // 时间 (42:54.643 或 15:04:05.678)
	Timestamp   int64      `json:"timestamp"`   // 毫秒时间戳
	ProtoType   string     `json:"protoType"`   // 协议类型: TCP, UDP, ICMP, IP...
	Length      int        `json:"length"`      // 报文总长度 (字节)
	SrcIP       string     `json:"srcIP"`       // 源 IP
	SrcPort     int        `json:"srcPort"`     // 源端口 (TCP/UDP)
	SrcMAC      string     `json:"srcMAC"`      // 源 MAC
	DstIP       string     `json:"dstIP"`       // 目的 IP
	DstPort     int        `json:"dstPort"`     // 目的端口 (TCP/UDP)
	DstMAC      string     `json:"dstMAC"`      // 目的 MAC
	Seq         uint32     `json:"seq"`         // TCP SEQ 序号
	Ack         uint32     `json:"ack"`         // TCP ACK 确认号
	Flags       string     `json:"flags"`       // 标志位，如 "SYN, ACK", "PSH, ACK"
	Summary     string     `json:"summary"`     // 会话概要，如 "TCP 104.18.34.75:443 -> 192.168.11.144:54656"
	Tree        []TreeNode `json:"tree"`        // 协议树结构
	HexDump     string     `json:"hexDump"`     // 格式化十六进制转储 (含行地址、HEX、ASCII)
	HexOnly     string     `json:"hexOnly"`     // 仅十六进制字节序列
	AsciiOnly   string     `json:"asciiOnly"`   // 仅 ASCII 文本
	RawBytesB64 string     `json:"rawBytesB64"` // 原始报文字节 Base64
	PayloadLen  int        `json:"payloadLen"`  // 应用层负载长度
	PayloadText string     `json:"payloadText"` // 应用层负载纯文本
	PayloadHex  string     `json:"payloadHex"`  // 应用层负载十六进制
}

// InterfaceInfo 网卡接口信息
type InterfaceInfo struct {
	Index       int      `json:"index"`
	Name        string   `json:"name"`        // 网卡名称，如 "以太网"
	Description string   `json:"description"` // 详细描述
	MAC         string   `json:"mac"`         // MAC 硬件地址
	IPv4        string   `json:"ipv4"`        // 主 IPv4 地址
	IPv4List    []string `json:"ipv4List"`    // 全部 IPv4 地址
	IsUp        bool     `json:"isUp"`        // 是否已启用
	IsLoopback  bool     `json:"isLoopback"`  // 是否为环回网卡
	SupportsRaw bool     `json:"supportsRaw"` // 是否支持抓包绑定
}

// Status 抓包工具当前运行状态
type Status struct {
	Running        bool            `json:"running"`
	IsAdmin        bool            `json:"isAdmin"`        // 当前进程是否具备管理员权限
	SelectedNic    string          `json:"selectedNic"`    // 当前绑定的网卡名称
	SelectedIP     string          `json:"selectedIP"`     // 当前绑定的网卡 IP
	StartTime      string          `json:"startTime"`      // 启动时间
	TotalPackets   int64           `json:"totalPackets"`   // 捕获的总包数
	TotalBytes     int64           `json:"totalBytes"`     // 捕获的总字节数
	DisplayedCount int             `json:"displayedCount"` // 当前返回/显示的包数
	Filter         FilterConfig    `json:"filter"`         // 当前应用的过滤配置
	Packets        []PacketLog     `json:"packets"`        // 抓包日志
	Interfaces     []InterfaceInfo `json:"interfaces"`     // 可用网卡列表
	ErrorMessage   string          `json:"errorMessage"`   // 错误或权限提示
}

// Payload 前端请求参数
type Payload struct {
	Action      string       `json:"action"`      // "status", "list-interfaces", "start", "stop", "clear", "set-filter", "inject-sample", "packet-detail", "export-packets"
	NicName     string       `json:"nicName"`     // 网卡名称
	NicIP       string       `json:"nicIP"`       // 网卡 IP
	Filter      FilterConfig `json:"filter"`      // 过滤配置
	HasFilter   bool         `json:"hasFilter"`   // 是否显式下发过滤配置（支持清空/关闭过滤）
	SampleCount int          `json:"sampleCount"` // 注入示例数据包数量 (用于无管理员权限时的演示)
	Index       int64        `json:"index"`       // 目标数据包序号 (packet-detail 使用)
}
