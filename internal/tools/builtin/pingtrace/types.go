// Package pingtrace 统一存放请求入参 Payload、PingResult、HopResult 等领域模型与 Win32 ICMP 状态常量
package pingtrace

// Action 常量定义
const (
	ActionPingOnce  = "ping-once"
	ActionTraceHop  = "trace-hop"
	ActionTraceFull = "trace-full"
)

// Payload 请求参数
type Payload struct {
	Action     string `json:"action"`     // ping-once | trace-hop | trace-full
	Host       string `json:"host"`       // 目标域名或 IP
	Protocol   string `json:"protocol"`   // icmp (默认) | tcp
	Port       int    `json:"port"`       // TCP 端口 (默认 80)
	TimeoutMs  int    `json:"timeoutMs"`  // 超时时间毫秒 (默认 1000)
	PacketSize int    `json:"packetSize"` // ICMP 包载荷大小字节 (默认 32)
	Hop        int    `json:"hop"`        // trace-hop 指定跳数 (TTL)
	MaxHops    int    `json:"maxHops"`    // trace-full 最大跳数 (默认 30)
}

// PingResult 单次 Ping 探测响应
type PingResult struct {
	Success bool    `json:"success"`
	Host    string  `json:"host"`
	IP      string  `json:"ip"`
	RTTMs   float64 `json:"rttMs"`
	TTL     int     `json:"ttl"`
	Bytes   int     `json:"bytes"`
	Error   string  `json:"error,omitempty"`
	Time    string  `json:"time"`
}

// HopResult 路由跳点诊断响应
type HopResult struct {
	Hop      int     `json:"hop"`
	IP       string  `json:"ip"`
	Hostname string  `json:"hostname"`
	RTTMs    float64 `json:"rttMs"`
	Status   string  `json:"status"` // SUCCESS | EXPIRED | TIMEOUT | ERROR
	IsFinal  bool    `json:"isFinal"`
	Error    string  `json:"error,omitempty"`
}

// TraceFullResult 全量路由诊断响应
type TraceFullResult struct {
	Host    string      `json:"host"`
	Target  string      `json:"target"`
	Hops    []HopResult `json:"hops"`
	Reached bool        `json:"reached"`
}

// Win32 Icmp 数据结构与常量
type ipOptionInformation struct {
	Ttl         byte
	Tos         byte
	Flags       byte
	OptionsSize byte
	OptionsData uintptr
}

type icmpEchoReply struct {
	Address       uint32
	Status        uint32
	RoundTripTime uint32
	DataSize      uint16
	Reserved      uint16
	Data          uintptr
	Options       ipOptionInformation
}

const (
	ipSuccess           = 0
	ipBufTooSmall       = 11001
	ipDestNetUnreach    = 11002
	ipDestHostUnreach   = 11003
	ipDestProtUnreach   = 11004
	ipDestPortUnreach   = 11005
	ipNoResources       = 11006
	ipBadOption         = 11007
	ipHwError           = 11008
	ipPacketTooBig      = 11009
	ipReqTimedOut       = 11010
	ipBadReq            = 11011
	ipBadRoute          = 11012
	ipTtlExpiredTransit = 11013
	ipTtlExpiredReasm   = 11014
	ipParamProblem      = 11015
	ipSourceQuench      = 11016
	ipOptionTooBig      = 11017
	ipBadDestination    = 11018
)
