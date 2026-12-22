// Package mqttserver 提供内嵌式 MQTT Broker 服务端工具，实现 tools.Tool 接口
package mqttserver

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"toolbox/internal/tools"
)

// New 创建 MQTT 服务端工具实例
func New() *Tool {
	return &Tool{
		config: Config{
			Host:           "0.0.0.0",
			Port:           1883,
			EnableWs:       true,
			WsPort:         8083,
			AllowAnonymous: true,
			AuthUser:       "admin",
			AuthPass:       "public",
		},
		clients: make(map[string]*trackedClient),
		logs:    make([]LogMsg, 0, 500),
		maxLogs: 800,
	}
}

// Info 返回该工具模块的元数据信息
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "MQTT 服务端",
		Description: "轻量级内嵌 MQTT Broker 调试服务器：支持 MQTT 3.1.1/5.0、TCP 与 WebSocket 双监听、在线客户端监控与踢除、全量消息抓包与主动模拟发送",
		Category:    tools.CatCommunication,
		Tags:        []string{"MQTT", "MQTT Broker", "MQTT服务端", "IoT", "网络调试", "WebSocket", "消息中间件"},
		Keywords: []string{
			"mqtt", "broker", "mqtt-server", "mqtt-broker", "emqx",
			"mosquitto", "物联网", "服务端", "消息总线", "pubsub",
		},
		Icon:     "server",
		Order:    60,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		Degraded: "支持本地与局域网 MQTT 3.1.1/5.0 Broker 调试服务",
		DocPath:  "docs/MQTT服务端使用说明.md",
	}
}

// parseServerHexPayload 解析常见的 HEX 负载格式（支持空格、换行、制表符、逗号、分号与 0x 前缀）。
func parseServerHexPayload(raw string) ([]byte, error) {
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
		return nil, fmt.Errorf("HEX 负载不能为空")
	}
	if len(cleanHex)%2 != 0 {
		return nil, fmt.Errorf("HEX 负载长度必须为偶数（当前有效字符数 %d）", len(cleanHex))
	}
	decoded, err := hex.DecodeString(cleanHex)
	if err != nil {
		return nil, fmt.Errorf("HEX 负载解析失败: %w", err)
	}
	return decoded, nil
}

// Run 执行前端调用的 Action 操作
func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var req RequestPayload
	if strings.TrimSpace(payload) != "" {
		if err := json.Unmarshal([]byte(payload), &req); err != nil {
			return nil, fmt.Errorf("解析请求参数失败: %w", err)
		}
	}

	switch req.Action {
	case ActionStatus, "":
		return t.getStatusSince(req.SinceLogID), nil

	case ActionStart:
		if err := t.startServer(req.Config); err != nil {
			return nil, err
		}
		return t.getStatus(), nil

	case ActionStop:
		if err := t.stopServer(); err != nil {
			return nil, err
		}
		return t.getStatus(), nil

	case ActionPublish:
		if strings.TrimSpace(req.Topic) == "" {
			return nil, fmt.Errorf("发布主题不能为空")
		}
		if req.QoS > 2 {
			return nil, fmt.Errorf("无效的 QoS 级别 %d（仅支持 0/1/2）", req.QoS)
		}

		var payloadBytes []byte
		switch strings.ToLower(strings.TrimSpace(req.Format)) {
		case "hex":
			decoded, err := parseServerHexPayload(req.Payload)
			if err != nil {
				return nil, err
			}
			payloadBytes = decoded
		default:
			payloadBytes = []byte(req.Payload)
		}

		if err := t.publishMessage(req.Topic, req.QoS, req.Retained, payloadBytes); err != nil {
			return nil, err
		}
		return t.getStatus(), nil

	case ActionKick:
		if strings.TrimSpace(req.ClientID) == "" {
			return nil, fmt.Errorf("目标客户端 ID 不能为空")
		}
		if err := t.kickClient(req.ClientID); err != nil {
			return nil, err
		}
		return t.getStatus(), nil

	case ActionClearLogs:
		t.mu.Lock()
		t.logs = make([]LogMsg, 0, t.maxLogs)
		t.mu.Unlock()
		return t.getStatus(), nil

	case ActionClearRetained:
		if strings.TrimSpace(req.Topic) == "" {
			return nil, fmt.Errorf("目标主题不能为空")
		}
		if err := t.clearRetained(req.Topic); err != nil {
			return nil, err
		}
		return t.getStatus(), nil

	default:
		return nil, fmt.Errorf("未知操作类型: %s", req.Action)
	}
}
