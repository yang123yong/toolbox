package mqttserver

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	mqtt "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/packets"
)

// serverHook 接入 Mochi-MQTT 的事件挂钩
type serverHook struct {
	mqtt.HookBase
	tool *Tool
}

func newServerHook(t *Tool) *serverHook {
	return &serverHook{tool: t}
}

func (h *serverHook) ID() string {
	return "toolbox-mqtt-server-hook"
}

func (h *serverHook) Provides(b byte) bool {
	return bytes.Contains([]byte{
		mqtt.OnConnectAuthenticate,
		mqtt.OnACLCheck,
		mqtt.OnConnect,
		mqtt.OnDisconnect,
		mqtt.OnSubscribed,
		mqtt.OnUnsubscribed,
		mqtt.OnPublish,
		mqtt.OnPublished,
	}, []byte{b})
}

// OnConnectAuthenticate 客户端连接鉴权
func (h *serverHook) OnConnectAuthenticate(cl *mqtt.Client, pk packets.Packet) bool {
	h.tool.mu.RLock()
	cfg := h.tool.config
	h.tool.mu.RUnlock()

	// 允许匿名访问
	if cfg.AllowAnonymous {
		return true
	}

	// 严格校验用户名与密码
	user := string(pk.Connect.Username)
	pass := string(pk.Connect.Password)
	if user == cfg.AuthUser && pass == cfg.AuthPass {
		return true
	}

	h.tool.appendLog(LogMsg{
		Type:     "connect",
		ClientID: cl.ID,
		Detail:   fmt.Sprintf("认证失败: 用户名 %q 鉴权未通过", user),
	})
	return false
}

// OnACLCheck 检查主题发布/订阅权限，默认全部放行
func (h *serverHook) OnACLCheck(cl *mqtt.Client, topic string, write bool) bool {
	return true
}

// OnConnect 客户端握手成功建立连接
func (h *serverHook) OnConnect(cl *mqtt.Client, pk packets.Packet) error {
	h.tool.mu.Lock()
	defer h.tool.mu.Unlock()

	now := time.Now()
	tc := &trackedClient{
		id:            cl.ID,
		remote:        cl.Net.Remote,
		listener:      cl.Net.Listener,
		protocol:      cl.Properties.ProtocolVersion,
		username:      string(cl.Properties.Username),
		keepAlive:     cl.State.Keepalive,
		clean:         cl.Properties.Clean,
		connectedAt:   now,
		subscriptions: make(map[string]byte),
		rawClient:     cl,
	}
	h.tool.clients[cl.ID] = tc

	h.tool.appendLogLocked(LogMsg{
		Type:     "connect",
		ClientID: cl.ID,
		Detail:   fmt.Sprintf("客户端上线 来自 %s (%s, 心跳 %ds)", cl.Net.Remote, cl.Net.Listener, cl.State.Keepalive),
	})
	return nil
}

// OnDisconnect 客户端断开连接
func (h *serverHook) OnDisconnect(cl *mqtt.Client, err error, expire bool) {
	h.tool.mu.Lock()
	defer h.tool.mu.Unlock()

	delete(h.tool.clients, cl.ID)

	detail := "客户端主动断开连接"
	if err != nil {
		detail = fmt.Sprintf("异常断开: %v", err)
	} else if expire {
		detail = "会话过期断开"
	}

	h.tool.appendLogLocked(LogMsg{
		Type:     "disconnect",
		ClientID: cl.ID,
		Detail:   detail,
	})
}

// OnSubscribed 客户端订阅主题成功
func (h *serverHook) OnSubscribed(cl *mqtt.Client, pk packets.Packet, reasonCodes []byte) {
	h.tool.mu.Lock()
	defer h.tool.mu.Unlock()

	tc, ok := h.tool.clients[cl.ID]
	var subFilters []string
	for _, sub := range pk.Filters {
		subFilters = append(subFilters, fmt.Sprintf("%s (QoS %d)", sub.Filter, sub.Qos))
		if ok {
			tc.subscriptions[sub.Filter] = sub.Qos
		}
	}

	h.tool.appendLogLocked(LogMsg{
		Type:     "subscribe",
		ClientID: cl.ID,
		Detail:   fmt.Sprintf("订阅主题: %s", strings.Join(subFilters, ", ")),
	})
}

// OnUnsubscribed 客户端取消订阅主题
func (h *serverHook) OnUnsubscribed(cl *mqtt.Client, pk packets.Packet) {
	h.tool.mu.Lock()
	defer h.tool.mu.Unlock()

	tc, ok := h.tool.clients[cl.ID]
	var unsubFilters []string
	for _, sub := range pk.Filters {
		unsubFilters = append(unsubFilters, sub.Filter)
		if ok {
			delete(tc.subscriptions, sub.Filter)
		}
	}

	detail := fmt.Sprintf("取消订阅: %s", strings.Join(unsubFilters, ", "))
	if len(unsubFilters) == 0 {
		detail = "清理订阅会话"
	}

	h.tool.appendLogLocked(LogMsg{
		Type:     "unsubscribe",
		ClientID: cl.ID,
		Detail:   detail,
	})
}

// OnPublish 客户端或系统发布消息（投递给 Broker 核心前捕获）
func (h *serverHook) OnPublish(cl *mqtt.Client, pk packets.Packet) (packets.Packet, error) {
	// 如果是内置 inlineClient 发布的系统/服务端消息，在 publishMessage 中统一记录，避免重复记录
	if cl != nil && cl.Net.Inline {
		return pk, nil
	}

	senderID := "anonymous"
	if cl != nil {
		senderID = cl.ID
	}

	h.tool.mu.Lock()
	h.tool.totalRx++
	if tc, ok := h.tool.clients[senderID]; ok {
		tc.rxMessages++
	}

	h.tool.appendLogLocked(LogMsg{
		Type:     "publish",
		ClientID: senderID,
		Topic:    pk.TopicName,
		QoS:      pk.FixedHeader.Qos,
		Retained: pk.FixedHeader.Retain,
		Payload:  string(pk.Payload),
		Size:     len(pk.Payload),
		IsServer: false,
	})
	h.tool.mu.Unlock()

	return pk, nil
}

// OnPublished 消息成功发送给目标客户端
func (h *serverHook) OnPublished(cl *mqtt.Client, pk packets.Packet) {
	if cl == nil || cl.Net.Inline {
		return
	}

	h.tool.mu.Lock()
	h.tool.totalTx++
	if tc, ok := h.tool.clients[cl.ID]; ok {
		tc.txMessages++
	}
	h.tool.mu.Unlock()
}
