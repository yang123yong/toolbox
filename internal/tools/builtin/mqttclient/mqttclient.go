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
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"toolbox/internal/tools"
)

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
	clientSeq   atomic.Int64
	connectSeq  atomic.Int64
	lastError   string
}

// Close 在应用/窗口关闭时优雅断开活跃的 MQTT 客户端连接。
func (t *Tool) Close() error {
	t.disconnect("应用退出")
	return nil
}

// New 创建 MQTT 调试工具实例
func New() *Tool {
	return &Tool{
		subs:    make(map[string]*SubInfo),
		logs:    make([]LogMsg, 0, 500),
		maxLogs: 600,
	}
}

// Info 返回 MQTT 客户端元数据
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "MQTT 客户端",
		Description: "支持 MQTT Broker 连接调试、多主题订阅管理、消息收发高亮、保留消息与遗嘱配置及数据流过滤",
		Category:    tools.CatCommunication,
		Tags:        []string{"MQTT", "物联网", "IoT", "PubSub", "发布订阅", "Broker"},
		Keywords:    []string{"mqtt", "emqx", "mosquitto", "iot", "pubsub", "broker", "qos"},
		Icon:        "mqtt",
		Order:       85,
		Runtime:     tools.RuntimeBackend,
		Stage:       tools.StageStable,
		Version:     "1.0.0",
		DocPath:     "docs/MQTT调试工具使用说明.md",
	}
}

// Run 统一操作分发路由
func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var req ActionRequest

	if payload != "" {
		if err := json.Unmarshal([]byte(payload), &req); err != nil {
			return nil, fmt.Errorf("解析请求参数失败: %w", err)
		}
	}

	switch req.Action {
	case ActionStatus, "":
		return t.getStatusSince(req.SinceLogID), nil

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
		if req.QoS > 2 {
			return nil, fmt.Errorf("无效的 QoS 级别 %d（仅支持 0/1/2）", req.QoS)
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
		if req.QoS > 2 {
			return nil, fmt.Errorf("无效的 QoS 级别 %d（仅支持 0/1/2）", req.QoS)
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
