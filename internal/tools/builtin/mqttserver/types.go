// Package mqttserver 提供内嵌式 MQTT Broker 服务端工具
package mqttserver

import (
	"sync"
	"time"

	mqtt "github.com/mochi-mqtt/server/v2"
)

// ToolID 是该工具在注册中心中的唯一标识。
const ToolID = "mqtt-server"

// Action 常量定义
const (
	ActionStatus        = "status"         // 查询当前服务端状态、客户端与最近日志
	ActionStart         = "start"          // 启动 MQTT Broker 服务
	ActionStop          = "stop"           // 停止 MQTT Broker 服务
	ActionPublish       = "publish"        // 服务端主动发布消息
	ActionKick          = "kick"           // 强制断开指定客户端连接
	ActionClearLogs     = "clear-logs"     // 清空消息流水日志
	ActionClearRetained = "clear-retained" // 清除指定的保留消息
)

// Config 服务端启动与运行配置
type Config struct {
	Host           string `json:"host"`           // 监听地址，默认 0.0.0.0
	Port           int    `json:"port"`           // TCP 监听端口，默认 1883
	EnableWs       bool   `json:"enableWs"`       // 是否启用 WebSocket 监听
	WsPort         int    `json:"wsPort"`         // WebSocket 监听端口，默认 8083
	AllowAnonymous bool   `json:"allowAnonymous"` // 是否允许匿名连接（默认 true）
	AuthUser       string `json:"authUser"`       // 认证用户名（当禁止匿名时生效）
	AuthPass       string `json:"authPass"`       // 认证密码（当禁止匿名时生效）
}

// SubTopic 客户端订阅的主题与 QoS
type SubTopic struct {
	Topic string `json:"topic"`
	QoS   byte   `json:"qos"`
}

// ClientInfo 在线客户端元信息
type ClientInfo struct {
	ID            string     `json:"id"`            // 客户端 ID
	Remote        string     `json:"remote"`        // 远程连接地址 (IP:Port)
	Listener      string     `json:"listener"`      // 监听器类型 (tcp / ws)
	Protocol      string     `json:"protocol"`      // MQTT 协议版本 (v3.1.1 / v5.0)
	Username      string     `json:"username"`      // 认证用户名
	KeepAlive     uint16     `json:"keepAlive"`     // 心跳间隔 (秒)
	Clean         bool       `json:"clean"`         // 是否 Clean Session / Clean Start
	ConnectedAt   string     `json:"connectedAt"`   // 连接建立时间 (15:04:05)
	UptimeSeconds int64      `json:"uptimeSeconds"` // 连接在线时长 (秒)
	Subscriptions []SubTopic `json:"subscriptions"` // 已订阅的主题列表
	RxMessages    int64      `json:"rxMessages"`    // 该客户端发送的消息数
	TxMessages    int64      `json:"txMessages"`    // 发送给该客户端的消息数
}

// LogMsg 消息与事件流水日志
type LogMsg struct {
	ID       int64  `json:"id"`                // 自增 ID
	Time     string `json:"time"`              // 时间戳 (15:04:05.000)
	Type     string `json:"type"`              // 日志类型: publish | connect | disconnect | subscribe | unsubscribe
	ClientID string `json:"clientId"`          // 关联的客户端 ID (服务端为 server)
	Topic    string `json:"topic,omitempty"`   // 消息主题
	QoS      byte   `json:"qos"`               // 服务质量 (0, 1, 2)
	Retained bool   `json:"retained"`          // 是否为保留消息
	Payload  string `json:"payload,omitempty"` // 消息内容 (UTF-8 文本或 Hex 字符串)
	Size     int    `json:"size"`              // 负载字节数
	IsServer bool   `json:"isServer"`          // 是否为服务端主动发出
	Detail   string `json:"detail,omitempty"`  // 附加说明（如断开原因、订阅变更等）
}

// RetainedMsg 当前 Broker 内存中暂存的保留消息
type RetainedMsg struct {
	Topic    string `json:"topic"`
	QoS      byte   `json:"qos"`
	Payload  string `json:"payload"`
	Size     int    `json:"size"`
	IsSystem bool   `json:"is_system"` // 是否为 $SYS/ 开头的系统内置监控指标
}

// ServerStatus 返回给前端的汇总状态
type ServerStatus struct {
	Running          bool          `json:"running"`          // 是否正在运行
	Config           Config        `json:"config"`           // 当前运行/保存的配置
	Uptime           int64         `json:"uptime"`           // 服务已运行秒数
	ClientsCount     int           `json:"clientsCount"`     // 在线客户端数量
	TotalRx          int64         `json:"totalRx"`          // 总接收消息条数
	TotalTx          int64         `json:"totalTx"`          // 总发送消息条数
	Clients          []ClientInfo  `json:"clients"`          // 在线客户端列表
	Logs             []LogMsg      `json:"logs"`             // 滚动捕获的日志列表 (最新排在最后)
	RetainedMessages []RetainedMsg `json:"retainedMessages"` // 当前 Broker 暂存的保留消息列表
}

// RequestPayload 前端调用 Run 传入的参数
type RequestPayload struct {
	Action   string `json:"action"`             // 操作类型
	Config   Config `json:"config"`             // 服务端配置（Start 时使用）
	ClientID string `json:"clientId,omitempty"` // 踢出客户端的目标 ID
	Topic    string `json:"topic,omitempty"`    // 发布消息的主题 / 清除保留消息的主题
	QoS      byte   `json:"qos"`                // 消息 QoS (0, 1, 2)
	Retained bool   `json:"retained"`           // 是否保留
	Payload  string `json:"payload,omitempty"`  // 消息负载
	Format   string `json:"format,omitempty"`   // 负载格式: text | hex | json
	// Status 增量日志参数：仅返回 ID 大于该值的日志（0 表示全量）
	SinceLogID int64 `json:"sinceId,omitempty"`
}

// trackedClient 内部维护的客户端在线状态
type trackedClient struct {
	id            string
	remote        string
	listener      string
	protocol      byte
	username      string
	keepAlive     uint16
	clean         bool
	connectedAt   time.Time
	subscriptions map[string]byte // topic -> qos
	rxMessages    int64
	txMessages    int64
	rawClient     *mqtt.Client
}

// Tool 工具核心实现
type Tool struct {
	mu           sync.RWMutex
	lifecycleMu  sync.Mutex // 串行化 startServer / stopServer，防止停止过程中立即重启引发竞态（绝不与 Hook 回调共锁）
	server       *mqtt.Server
	running      bool
	startTime    time.Time
	config       Config
	clients      map[string]*trackedClient
	logs         []LogMsg
	maxLogs      int
	logIDCounter int64
	totalRx      int64
	totalTx      int64
}

// Close 在应用或窗口退出时停止内嵌 MQTT Broker，释放监听端口。
func (t *Tool) Close() error {
	return t.stopServer()
}
