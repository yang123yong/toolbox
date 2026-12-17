// Package redisclient 统一存放 Redis 请求 Payload、KeyInfo、ServerInfo 等领域模型与操作常量
package redisclient

// Action 常量定义
const (
	ActionStatus       = "status"
	ActionConnect      = "connect"
	ActionTestConnect  = "test-connect"
	ActionDisconnect   = "disconnect"
	ActionListDBs      = "list-dbs"
	ActionSelectDB     = "select-db"
	ActionScanKeys     = "scan-keys"
	ActionGetKey       = "get-key"
	ActionSetKey       = "set-key"
	ActionDelKeys      = "del-keys"
	ActionSetTTL       = "set-ttl"
	ActionRenameKey    = "rename-key"
	ActionExecCmd      = "exec-cmd"
	ActionSlowlogGet   = "slowlog-get"
	ActionSlowlogReset = "slowlog-reset"
	ActionFlushDB      = "flush-db"
	ActionClientList   = "client-list"
)

// ConnectOptions 存储连接选项
type ConnectOptions struct {
	Host          string `json:"host"`
	Port          int    `json:"port"`
	Username      string `json:"username"`
	Password      string `json:"password"`
	DB            int    `json:"db"`
	UseTLS        bool   `json:"useTls"`
	SkipTLSVerify bool   `json:"skipTlsVerify"`
	Timeout       int    `json:"timeout"` // 毫秒
}

// KeyItem 描述单条 Key 概要
type KeyItem struct {
	Key  string `json:"key"`
	Type string `json:"type"`
	TTL  int64  `json:"ttl"` // 秒，-1 为永久，-2 为已过期/不存在
	Size int64  `json:"size"`
}

// DBInfo 描述一个数据库及其 Key 统计
type DBInfo struct {
	DB      int   `json:"db"`
	Keys    int64 `json:"keys"`
	Expires int64 `json:"expires"`
	AvgTTL  int64 `json:"avgTtl"`
}

// ZSetMember 有序集合成员
type ZSetMember struct {
	Member string  `json:"member"`
	Score  float64 `json:"score"`
}

// RequestPayload 统一请求载荷
type RequestPayload struct {
	Action  string         `json:"action"`
	Options ConnectOptions `json:"options"`
	DB      int            `json:"db"`
	Cursor  uint64         `json:"cursor"`
	Pattern string         `json:"pattern"`
	Count   int64          `json:"count"`
	Key     string         `json:"key"`
	Keys    []string       `json:"keys"`
	NewKey  string         `json:"newKey"`
	Type    string         `json:"type"`
	TTL     int64          `json:"ttl"`
	Force   bool           `json:"force"` // 集合长度截断时的强制覆盖确认
	Value   any            `json:"value"`
	Command string         `json:"command"`
}
