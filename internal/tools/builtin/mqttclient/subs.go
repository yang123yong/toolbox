// Package mqttclient 负责主题订阅 (Subscribe) 与取消订阅 (Unsubscribe) 逻辑调度与路由
package mqttclient

import (
	"fmt"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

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

	subDone := make(chan struct{})
	token := client.Subscribe(topic, qos, func(_ mqtt.Client, m mqtt.Message) {
		// 确保“订阅成功”系统日志先写入，再处理随后下发的保留消息，保证日志因果时序符合认知
		<-subDone
		t.onMessageReceived(m)
	})
	if !token.WaitTimeout(5 * time.Second) {
		close(subDone)
		return fmt.Errorf("订阅主题 [%s] 超时", topic)
	}
	if err := token.Error(); err != nil {
		close(subDone)
		return fmt.Errorf("订阅主题 [%s] 失败: %w", topic, err)
	}

	t.appendSysLog(fmt.Sprintf("已成功订阅主题 [%s], QoS: %d", topic, qos))
	close(subDone)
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
		if !token.WaitTimeout(5 * time.Second) {
			return fmt.Errorf("取消订阅 [%s] 超时", topic)
		}
		if token.Error() != nil {
			return fmt.Errorf("取消订阅 [%s] 失败: %w", topic, token.Error())
		}
	}

	t.appendSysLog(fmt.Sprintf("已取消订阅主题 [%s]", topic))
	return nil
}

// matchMqttTopic MQTT 主题通配符匹配 (+ 与 #)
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
