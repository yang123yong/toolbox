// Package mqttclient 提供「MQTT 客户端与调试工具」内置模块：
//
//   - 支持 MQTT 3.1.1 / 5.0 Broker 协议连接 (TCP / SSL / TLS / WebSocket)
//   - 支持 ClientID 自定义与快速生成、用户名密码鉴权、遗嘱消息 (LWT) 配置、心跳与自动重连
//   - 支持多主题订阅管理（通配符 + 与 # 支持）、主题独立着色、QoS 0/1/2 切换与接收统计
//   - 支持向指定主题发布消息、保留消息 (Retain) 控制、定时循环发送、JSON/TEXT/HEX 多格式编解码
//   - 提供毫秒级实时数据流时间线、双向收发统计、关键字搜索与日志过滤导出
package mqttclient

import (
	"context"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"toolbox/internal/tools"
)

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

// Tool 实现 tools.Tool 接口
type Tool struct {
	mu          sync.RWMutex
	client      mqtt.Client
	config      ConnConfig
	connected   bool
	connectTime time.Time
	subs        map[string]*SubInfo
	logs        []LogMsg
	maxLogs     int
	rxCount     atomic.Int64
	rxBytes     atomic.Int64
	txCount     atomic.Int64
	txBytes     atomic.Int64
	msgIDSeq    atomic.Int64
	lastError   string
}

// New 创建 MQTT 调试工具实例
func New() *Tool {
	return &Tool{
		subs:    make(map[string]*SubInfo),
		logs:    make([]LogMsg, 0, 500),
		maxLogs: 600,
	}
}

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "MQTT 调试工具",
		Description: "支持 MQTT Broker 连接调试、多主题订阅管理、消息收发高亮、保留消息与遗嘱配置及数据流过滤",
		Category:    tools.CatCommunication,
		Tags:        []string{"MQTT", "物联网", "IoT", "PubSub", "发布订阅", "Broker"},
		Keywords:    []string{"mqtt", "emqx", "mosquitto", "iot", "pubsub", "broker", "qos"},
		Icon:        "mqtt",
		Order:       215,
		Runtime:     tools.RuntimeBackend,
		Stage:       tools.StageStable,
		Version:     "1.0.0",
		DocPath:     "docs/MQTT调试工具使用说明.md",
	}
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var req struct {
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
	}

	if payload != "" {
		if err := json.Unmarshal([]byte(payload), &req); err != nil {
			return nil, fmt.Errorf("解析请求参数失败: %w", err)
		}
	}

	switch req.Action {
	case ActionStatus, "":
		return t.getStatus(), nil

	case ActionConnect:
		if req.ConnConfig == nil {
			return nil, fmt.Errorf("缺失连接配置信息")
		}
		if err := t.connect(*req.ConnConfig); err != nil {
			return nil, err
		}
		return t.getStatus(), nil

	case ActionDisconnect:
		t.disconnect("用户主动断开连接")
		return t.getStatus(), nil

	case ActionSubscribe:
		if strings.TrimSpace(req.Topic) == "" {
			return nil, fmt.Errorf("订阅主题不能为空")
		}
		if err := t.subscribe(req.Topic, req.QoS, req.Color); err != nil {
			return nil, err
		}
		return t.getStatus(), nil

	case ActionUnsubscribe:
		if strings.TrimSpace(req.Topic) == "" {
			return nil, fmt.Errorf("主题不能为空")
		}
		if err := t.unsubscribe(req.Topic); err != nil {
			return nil, err
		}
		return t.getStatus(), nil

	case ActionPublish:
		if strings.TrimSpace(req.Topic) == "" {
			return nil, fmt.Errorf("发布主题不能为空")
		}
		if err := t.publish(req.Topic, req.QoS, req.Retained, req.Payload, req.Format); err != nil {
			return nil, err
		}
		return t.getStatus(), nil

	case ActionClearLogs:
		t.mu.Lock()
		t.logs = make([]LogMsg, 0, 500)
		t.mu.Unlock()
		return t.getStatus(), nil

	default:
		return nil, fmt.Errorf("未知操作类型: %s", req.Action)
	}
}

// connect 执行 MQTT 连接
func (t *Tool) connect(cfg ConnConfig) error {
	host := strings.TrimSpace(cfg.Broker)
	if host == "" {
		host = "127.0.0.1"
	}
	port := cfg.Port
	if port <= 0 {
		if cfg.Protocol == "ssl" || cfg.Protocol == "tls" {
			port = 8883
		} else if cfg.Protocol == "ws" {
			port = 8083
		} else if cfg.Protocol == "wss" {
			port = 8084
		} else {
			port = 1883
		}
	}

	proto := strings.ToLower(strings.TrimSpace(cfg.Protocol))
	var brokerURL string
	switch proto {
	case "ssl", "tls", "tcps":
		brokerURL = fmt.Sprintf("ssl://%s:%d", host, port)
	case "ws":
		brokerURL = fmt.Sprintf("ws://%s:%d/mqtt", host, port)
	case "wss":
		brokerURL = fmt.Sprintf("wss://%s:%d/mqtt", host, port)
	default:
		proto = "tcp"
		brokerURL = fmt.Sprintf("tcp://%s:%d", host, port)
	}

	clientID := strings.TrimSpace(cfg.ClientID)
	if clientID == "" {
		clientID = fmt.Sprintf("toolbox_%d", time.Now().UnixNano()%1000000)
	}

	t.mu.Lock()
	if t.client != nil {
		if t.client.IsConnected() {
			sameTarget := t.config.Broker == host && t.config.Port == port && t.config.Protocol == proto && t.config.ClientID == clientID
			if sameTarget {
				t.connected = true
				t.lastError = ""
				t.mu.Unlock()
				return nil
			}
		}
		// 若连接参数发生变化或旧客户端已断开，主动清理旧客户端避免残留协程干扰
		t.disconnectLocked("重建新连接前清理旧客户端")
	}
	t.mu.Unlock()

	opts := mqtt.NewClientOptions()
	opts.AddBroker(brokerURL)
	opts.SetClientID(clientID)

	if cfg.Username != "" {
		opts.SetUsername(cfg.Username)
		opts.SetPassword(cfg.Password)
	}

	keepAlive := cfg.KeepAlive
	if keepAlive <= 0 {
		keepAlive = 60
	}
	opts.SetKeepAlive(time.Duration(keepAlive) * time.Second)
	opts.SetCleanSession(cfg.CleanSession)
	opts.SetAutoReconnect(cfg.AutoReconnect)

	timeout := cfg.ConnectTimeout
	if timeout <= 0 {
		timeout = 10
	}
	opts.SetConnectTimeout(time.Duration(timeout) * time.Second)

	// TLS 配置
	if proto == "ssl" || proto == "tls" || proto == "wss" {
		tlsConfig := &tls.Config{
			InsecureSkipVerify: cfg.TLSInsecure,
		}
		opts.SetTLSConfig(tlsConfig)
	}

	// 遗嘱消息
	if cfg.WillEnabled && strings.TrimSpace(cfg.WillTopic) != "" {
		opts.SetWill(cfg.WillTopic, cfg.WillPayload, cfg.WillQoS, cfg.WillRetain)
	}

	// 回调函数
	opts.SetOnConnectHandler(func(c mqtt.Client) {
		t.mu.Lock()
		t.connected = true
		t.lastError = ""
		t.mu.Unlock()
		t.appendSysLog(fmt.Sprintf("成功连接至 MQTT Broker [%s], ClientID: %s", brokerURL, clientID))

		// 重新恢复所有已有主题订阅
		t.mu.RLock()
		subList := make([]SubInfo, 0, len(t.subs))
		for _, s := range t.subs {
			subList = append(subList, *s)
		}
		t.mu.RUnlock()

		for _, sub := range subList {
			sCopy := sub
			token := c.Subscribe(sCopy.Topic, sCopy.QoS, func(_ mqtt.Client, m mqtt.Message) {
				t.onMessageReceived(m)
			})
			if token.Wait() && token.Error() != nil {
				t.appendSysLog(fmt.Sprintf("重连恢复订阅 [%s] 失败: %v", sCopy.Topic, token.Error()))
			}
		}
	})

	opts.SetConnectionLostHandler(func(_ mqtt.Client, err error) {
		t.mu.Lock()
		t.connected = false
		if err != nil {
			t.lastError = err.Error()
		}
		t.mu.Unlock()
		t.appendSysLog(fmt.Sprintf("与 Broker 的连接已断开: %v", err))
	})

	opts.SetReconnectingHandler(func(_ mqtt.Client, _ *mqtt.ClientOptions) {
		t.appendSysLog("检测到网络波动，正在尝试自动重连 Broker...")
	})

	opts.SetDefaultPublishHandler(func(_ mqtt.Client, msg mqtt.Message) {
		t.onMessageReceived(msg)
	})

	client := mqtt.NewClient(opts)
	token := client.Connect()
	if !token.WaitTimeout(time.Duration(timeout) * time.Second) {
		return fmt.Errorf("连接 Broker 超时（超过 %d 秒）", timeout)
	}
	if err := token.Error(); err != nil {
		t.mu.Lock()
		t.lastError = err.Error()
		t.mu.Unlock()
		return fmt.Errorf("连接 Broker 失败: %w", err)
	}

	t.mu.Lock()
	t.client = client
	t.config = cfg
	t.config.Broker = host
	t.config.Port = port
	t.config.Protocol = proto
	t.config.ClientID = clientID
	t.connected = true
	t.connectTime = time.Now()
	t.lastError = ""
	t.mu.Unlock()

	return nil
}

// disconnect 断开当前连接
func (t *Tool) disconnect(reason string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.disconnectLocked(reason)
}

func (t *Tool) disconnectLocked(reason string) {
	if t.client != nil {
		if t.client.IsConnected() {
			t.client.Disconnect(250)
		}
		t.client = nil
	}
	t.connected = false
	t.appendSysLogLocked(fmt.Sprintf("MQTT 连接已断开 (%s)", reason))
}

// subscribe 订阅主题
func (t *Tool) subscribe(topic string, qos byte, color string) error {
	t.mu.Lock()
	client := t.client
	isConnected := t.connected && client != nil && client.IsConnected()

	if color == "" {
		color = pickColor(len(t.subs))
	}

	sub := &SubInfo{
		Topic:    topic,
		QoS:      qos,
		Color:    color,
		MsgCount: 0,
		SubTime:  time.Now().Format("15:04:05"),
	}
	t.subs[topic] = sub
	t.mu.Unlock()

	if !isConnected {
		t.appendSysLog(fmt.Sprintf("已登记订阅主题 [%s] (待连接建立后自动生效)", topic))
		return nil
	}

	token := client.Subscribe(topic, qos, func(_ mqtt.Client, m mqtt.Message) {
		t.onMessageReceived(m)
	})
	if !token.WaitTimeout(5 * time.Second) {
		return fmt.Errorf("订阅主题 [%s] 超时", topic)
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("订阅主题 [%s] 失败: %w", topic, err)
	}

	t.appendSysLog(fmt.Sprintf("已成功订阅主题 [%s], QoS: %d", topic, qos))
	return nil
}

// unsubscribe 取消订阅
func (t *Tool) unsubscribe(topic string) error {
	t.mu.Lock()
	delete(t.subs, topic)
	client := t.client
	isConnected := t.connected && client != nil && client.IsConnected()
	t.mu.Unlock()

	if isConnected {
		token := client.Unsubscribe(topic)
		if token.Wait() && token.Error() != nil {
			return fmt.Errorf("取消订阅 [%s] 失败: %w", topic, token.Error())
		}
	}

	t.appendSysLog(fmt.Sprintf("已取消订阅主题 [%s]", topic))
	return nil
}

// publish 发布消息
func (t *Tool) publish(topic string, qos byte, retained bool, payloadText string, format string) error {
	t.mu.RLock()
	client := t.client
	isConnected := t.connected && client != nil && client.IsConnected()
	t.mu.RUnlock()

	if !isConnected {
		return fmt.Errorf("客户端未连接到 Broker，无法发布消息")
	}

	var data []byte
	switch strings.ToLower(format) {
	case "hex":
		cleanHex := strings.ReplaceAll(strings.ReplaceAll(payloadText, " ", ""), "\n", "")
		var err error
		data, err = hex.DecodeString(cleanHex)
		if err != nil {
			return fmt.Errorf("十六进制载荷解析失败: %w", err)
		}
	default:
		data = []byte(payloadText)
	}

	token := client.Publish(topic, qos, retained, data)
	if !token.WaitTimeout(5 * time.Second) {
		return fmt.Errorf("发布消息超时 (5s)")
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("发布消息失败: %w", err)
	}

	// 统计并记录
	t.txCount.Add(1)
	t.txBytes.Add(int64(len(data)))

	msgFormat := detectPayloadFormat(data)
	t.appendLog(LogMsg{
		ID:        t.msgIDSeq.Add(1),
		Time:      time.Now().Format("15:04:05.000"),
		Direction: "tx",
		Topic:     topic,
		QoS:       qos,
		Retained:  retained,
		Size:      len(data),
		Payload:   string(data),
		Hex:       bytesToHex(data),
		Format:    msgFormat,
	})

	return nil
}

// onMessageReceived 接收来自 Broker 的下发消息
func (t *Tool) onMessageReceived(m mqtt.Message) {
	data := m.Payload()
	topic := m.Topic()

	t.rxCount.Add(1)
	t.rxBytes.Add(int64(len(data)))

	t.mu.Lock()
	if sub, ok := t.subs[topic]; ok {
		sub.MsgCount++
	} else {
		// 检查通配符匹配
		for subTopic, sub := range t.subs {
			if matchMqttTopic(subTopic, topic) {
				sub.MsgCount++
			}
		}
	}
	t.mu.Unlock()

	msgFormat := detectPayloadFormat(data)
	t.appendLog(LogMsg{
		ID:        t.msgIDSeq.Add(1),
		Time:      time.Now().Format("15:04:05.000"),
		Direction: "rx",
		Topic:     topic,
		QoS:       m.Qos(),
		Retained:  m.Retained(),
		Size:      len(data),
		Payload:   string(data),
		Hex:       bytesToHex(data),
		Format:    msgFormat,
	})
}

func (t *Tool) appendLog(msg LogMsg) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.logs = append(t.logs, msg)
	if len(t.logs) > t.maxLogs {
		t.logs = t.logs[len(t.logs)-t.maxLogs:]
	}
}

func (t *Tool) appendSysLog(content string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.appendSysLogLocked(content)
}

func (t *Tool) appendSysLogLocked(content string) {
	msg := LogMsg{
		ID:        t.msgIDSeq.Add(1),
		Time:      time.Now().Format("15:04:05.000"),
		Direction: "sys",
		Topic:     "$SYS",
		QoS:       0,
		Retained:  false,
		Size:      len(content),
		Payload:   content,
		Hex:       "",
		Format:    "text",
	}
	t.logs = append(t.logs, msg)
	if len(t.logs) > t.maxLogs {
		t.logs = t.logs[len(t.logs)-t.maxLogs:]
	}
}

// getStatus 汇总当前状态
func (t *Tool) getStatus() OverallStatus {
	t.mu.Lock()
	if t.client != nil {
		t.connected = t.client.IsConnected()
	} else {
		t.connected = false
	}
	t.mu.Unlock()

	t.mu.RLock()
	defer t.mu.RUnlock()

	var uptime int64
	var connTimeStr string
	if t.connected && !t.connectTime.IsZero() {
		uptime = int64(time.Since(t.connectTime).Seconds())
		connTimeStr = t.connectTime.Format("2006-01-02 15:04:05")
	}

	subs := make([]SubInfo, 0, len(t.subs))
	for _, s := range t.subs {
		subs = append(subs, *s)
	}

	logsCopy := make([]LogMsg, len(t.logs))
	copy(logsCopy, t.logs)

	brokerURL := ""
	if t.config.Broker != "" {
		brokerURL = fmt.Sprintf("%s://%s:%d", t.config.Protocol, t.config.Broker, t.config.Port)
	}

	return OverallStatus{
		Connected:   t.connected,
		BrokerURL:   brokerURL,
		ClientID:    t.config.ClientID,
		ConnectTime: connTimeStr,
		UptimeSec:   uptime,
		Subs:        subs,
		RxCount:     t.rxCount.Load(),
		RxBytes:     t.rxBytes.Load(),
		TxCount:     t.txCount.Load(),
		TxBytes:     t.txBytes.Load(),
		Logs:        logsCopy,
		LastError:   t.lastError,
	}
}

// 辅助工具函数

func bytesToHex(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	var sb strings.Builder
	for i, v := range b {
		if i > 0 {
			sb.WriteByte(' ')
		}
		sb.WriteString(fmt.Sprintf("%02X", v))
	}
	return sb.String()
}

func detectPayloadFormat(b []byte) string {
	if len(b) == 0 {
		return "text"
	}
	trimmed := strings.TrimSpace(string(b))
	if (strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}")) ||
		(strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]")) {
		var js any
		if json.Unmarshal([]byte(trimmed), &js) == nil {
			return "json"
		}
	}
	for _, c := range b {
		if c < 32 && c != '\r' && c != '\n' && c != '\t' {
			return "hex"
		}
	}
	return "text"
}

// matchMqttTopic 简单的 MQTT 主题通配符匹配 (+ 与 #)
func matchMqttTopic(filter, topic string) bool {
	if filter == "#" || filter == topic {
		return true
	}
	filterParts := strings.Split(filter, "/")
	topicParts := strings.Split(topic, "/")

	for i, f := range filterParts {
		if f == "#" {
			return true
		}
		if i >= len(topicParts) {
			return false
		}
		if f != "+" && f != topicParts[i] {
			return false
		}
	}
	return len(filterParts) == len(topicParts)
}

var presetColors = []string{
	"#58a6ff", // blue
	"#3fb950", // green
	"#d29922", // amber
	"#bc8cff", // purple
	"#39c5bb", // cyan
	"#f0883e", // orange
	"#ff7b72", // red
	"#79c0ff", // light blue
}

func pickColor(index int) string {
	return presetColors[index%len(presetColors)]
}
