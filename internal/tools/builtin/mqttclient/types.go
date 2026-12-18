// Package mqttclient 统一声明 MQTT 请求响应结构体、会话状态常量与消息报文模型
package mqttclient

const ToolID = "mqtt-client"

// Action 常量定义
const (
	ActionStatus      = "status"
	ActionConnect     = "connect"
	ActionDisconnect  = "disconnect"
	ActionSubscribe   = "subscribe"
	ActionUnsubscribe = "unsubscribe"
	ActionPublish     = "publish"
	ActionClearLogs   = "clear-logs"
)

// LogMsg 存储单条 MQTT 收发/系统日志
type LogMsg struct {
	ID        int64  `json:"id"`
	Time      string `json:"time"`
	Direction string `json:"direction"` // "rx" (接收), "tx" (发布), "sys" (系统提示)
	Topic     string `json:"topic"`
	QoS       byte   `json:"qos"`
	Retained  bool   `json:"retained"`
	Size      int    `json:"size"`
	Payload   string `json:"payload"`
	Hex       string `json:"hex"`
	Format    string `json:"format"` // "json" | "text" | "hex"
}

// SubInfo 描述一个活动主题订阅
type SubInfo struct {
	Topic    string `json:"topic"`
	QoS      byte   `json:"qos"`
	Color    string `json:"color"`
	MsgCount int64  `json:"msgCount"`
	SubTime  string `json:"subTime"`
}

// ConnConfig 客户端连接配置
type ConnConfig struct {
	Broker         string `json:"broker"`         // 主机名或 IP，如 broker.emqx.io
	Port           int    `json:"port"`           // 端口，默认 1883
	Protocol       string `json:"protocol"`       // tcp | ssl | ws | wss
	ClientID       string `json:"clientId"`       // 客户端唯一 ID
	Username       string `json:"username"`       // 鉴权用户名
	Password       string `json:"password"`       // 鉴权密码
	KeepAlive      int    `json:"keepAlive"`      // 心跳间隔秒数，默认 60
	CleanSession   bool   `json:"cleanSession"`   // 是否清理会话，默认 true
	AutoReconnect  bool   `json:"autoReconnect"`  // 掉线是否自动重连
	TLSInsecure    bool   `json:"tlsInsecure"`    // 是否忽略 TLS 证书校验
	WillEnabled    bool   `json:"willEnabled"`    // 是否启用遗嘱消息
	WillTopic      string `json:"willTopic"`      // 遗嘱主题
	WillQoS        byte   `json:"willQoS"`        // 遗嘱 QoS
	WillRetain     bool   `json:"willRetain"`     // 遗嘱 Retain 标记
	WillPayload    string `json:"willPayload"`    // 遗嘱内容
	ConnectTimeout int    `json:"connectTimeout"` // 连接超时秒数，默认 10s
}

// OverallStatus 返回给前端的整体汇总状态
type OverallStatus struct {
	Connected   bool      `json:"connected"`
	BrokerURL   string    `json:"brokerUrl"`
	ClientID    string    `json:"clientId"`
	ConnectTime string    `json:"connectTime"`
	UptimeSec   int64     `json:"uptimeSec"`
	Subs        []SubInfo `json:"subs"`
	RxCount     int64     `json:"rxCount"`
	RxBytes     int64     `json:"rxBytes"`
	TxCount     int64     `json:"txCount"`
	TxBytes     int64     `json:"txBytes"`
	Logs        []LogMsg  `json:"logs"`
	LastError   string    `json:"lastError,omitempty"`
}

// ActionRequest 封装 Run 方法的请求参数载荷
type ActionRequest struct {
	Action string `json:"action"`
	// Connect params
	ConnConfig *ConnConfig `json:"config"`
	// Subscribe params
	Topic string `json:"topic"`
	QoS   byte   `json:"qos"`
	Color string `json:"color"`
	// Publish params
	Retained bool   `json:"retained"`
	Payload  string `json:"payload"`
	Format   string `json:"format"` // "text" | "json" | "hex"
	// Status 增量日志参数：仅返回 ID 大于该值的日志（0 表示全量）
	SinceLogID int64 `json:"sinceId"`
}
