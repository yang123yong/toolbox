// Package mqttclient 负责 MQTT 消息报文发布 (Publish) 与 Payload 处理
package mqttclient

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// parseHexPayload 解析常见的十六进制载荷字符串（支持空格/换行/制表符/逗号/分号及 0x 前缀）。
func parseHexPayload(raw string) ([]byte, error) {
	tokens := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\r' || r == '\n' || r == ',' || r == ';'
	})
	var b strings.Builder
	for _, tok := range tokens {
		if strings.HasPrefix(tok, "0x") || strings.HasPrefix(tok, "0X") {
			tok = tok[2:]
		}
		if tok != "" {
			b.WriteString(tok)
		}
	}
	cleanHex := b.String()
	if cleanHex == "" {
		return nil, fmt.Errorf("十六进制载荷不能为空")
	}
	if len(cleanHex)%2 != 0 {
		return nil, fmt.Errorf("十六进制载荷长度必须为偶数（当前有效字符数 %d）", len(cleanHex))
	}
	out, err := hex.DecodeString(cleanHex)
	if err != nil {
		return nil, fmt.Errorf("十六进制载荷解析失败: %w", err)
	}
	return out, nil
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
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "hex":
		var err error
		data, err = parseHexPayload(payloadText)
		if err != nil {
			return err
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

	if len(t.logs) >= t.maxLogs {
		copy(t.logs, t.logs[1:])
		t.logs[len(t.logs)-1] = msg
		return
	}
	t.logs = append(t.logs, msg)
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
	if len(t.logs) >= t.maxLogs {
		copy(t.logs, t.logs[1:])
		t.logs[len(t.logs)-1] = msg
		return
	}
	t.logs = append(t.logs, msg)
}

// getStatus 汇总当前状态
func (t *Tool) getStatus() OverallStatus {
	return t.getStatusSince(0)
}

// getStatusSince 汇总当前状态；sinceID > 0 时仅返回新增日志，避免高频轮询重复传输历史大消息
func (t *Tool) getStatusSince(sinceID int64) OverallStatus {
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

	var logsCopy []LogMsg
	if sinceID > 0 {
		logsCopy = make([]LogMsg, 0, 8)
		for _, l := range t.logs {
			if l.ID > sinceID {
				logsCopy = append(logsCopy, l)
			}
		}
	} else {
		logsCopy = make([]LogMsg, len(t.logs))
		copy(logsCopy, t.logs)
	}

	brokerURL := ""
	if t.config.Broker != "" {
		brokerURL = fmt.Sprintf("%s://%s", t.config.Protocol, net.JoinHostPort(t.config.Broker, strconv.Itoa(t.config.Port)))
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
