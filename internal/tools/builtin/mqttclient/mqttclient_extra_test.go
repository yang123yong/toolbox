package mqttclient

import (
	"context"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"toolbox/internal/tools/builtin/mqttserver"
)

type fakeMQTTMessage struct {
	topic    string
	payload  []byte
	qos      byte
	retained bool
}

func (m fakeMQTTMessage) Duplicate() bool   { return false }
func (m fakeMQTTMessage) Qos() byte         { return m.qos }
func (m fakeMQTTMessage) Retained() bool    { return m.retained }
func (m fakeMQTTMessage) Topic() string     { return m.topic }
func (m fakeMQTTMessage) MessageID() uint16 { return 1 }
func (m fakeMQTTMessage) Payload() []byte   { return m.payload }
func (m fakeMQTTMessage) Ack()              {}

var _ mqtt.Message = fakeMQTTMessage{}

func TestMQTTClient_HelpersAndRingBuffer(t *testing.T) {
	if got := bytesToHex(nil); got != "" {
		t.Fatalf("bytesToHex(empty) = %q", got)
	}
	if got := bytesToHex([]byte{0x01, 0xAB, 0xFF}); got != "01 AB FF" {
		t.Fatalf("bytesToHex = %q", got)
	}
	if pickColor(0) != presetColors[0] || pickColor(8) != presetColors[0] || pickColor(1) != presetColors[1] {
		t.Fatal("pickColor 异常")
	}
	if pickColor(len(presetColors)*2+3) != presetColors[3] {
		t.Fatal("pickColor 取模异常")
	}

	tool := New()
	tool.maxLogs = 3
	for _, s := range []string{"a", "b", "c", "d"} {
		tool.appendSysLog(s)
	}
	st := tool.getStatus()
	if len(st.Logs) != 3 || st.Logs[0].Payload != "b" || st.Logs[2].Payload != "d" {
		t.Fatalf("日志环形缓冲异常: %+v", st.Logs)
	}
	if st.Logs[2].Direction != "sys" || st.Logs[2].Topic != "$SYS" || st.Logs[2].Format != "text" {
		t.Fatalf("系统日志字段异常: %+v", st.Logs[2])
	}

	// appendLog 直接写入（含 ring 溢出）
	tool.appendLog(LogMsg{ID: 100, Direction: "tx", Payload: "x"})
	st = tool.getStatus()
	if len(st.Logs) != 3 || st.Logs[2].ID != 100 || st.Logs[2].Direction != "tx" {
		t.Fatalf("appendLog 环形缓冲异常: %+v", st.Logs)
	}
}

func TestMQTTClient_SubscribeUnsubscribeAndReceive(t *testing.T) {
	tool := New()
	tool.maxLogs = 100

	// 未连接时订阅仅登记，不报错
	res, err := tool.Run(context.Background(), `{"action":"subscribe","topic":"sensors/#","qos":1}`)
	if err != nil {
		t.Fatalf("未连接订阅应成功登记: %v", err)
	}
	st := res.(OverallStatus)
	if len(st.Subs) != 1 || st.Subs[0].Topic != "sensors/#" || st.Subs[0].Color != presetColors[0] {
		t.Fatalf("订阅登记异常: %+v", st.Subs)
	}
	// 指定颜色
	if _, err := tool.Run(context.Background(), `{"action":"subscribe","topic":"alerts/+","qos":0,"color":"#123456"}`); err != nil {
		t.Fatalf("指定颜色订阅失败: %v", err)
	}
	// 未连接发布返回错误
	if _, err := tool.Run(context.Background(), `{"action":"publish","topic":"sensors/a","payload":"hi"}`); err == nil {
		t.Fatal("未连接发布应报错")
	}
	// 未连接取消订阅仅删除登记
	res, err = tool.Run(context.Background(), `{"action":"unsubscribe","topic":"alerts/+"}`)
	if err != nil {
		t.Fatalf("取消订阅失败: %v", err)
	}
	if len(res.(OverallStatus).Subs) != 1 {
		t.Fatalf("取消订阅后应只剩 1 个主题: %+v", res.(OverallStatus).Subs)
	}

	// 直接注入收到的消息（覆盖精确匹配与通配符匹配分支）
	tool.onMessageReceived(fakeMQTTMessage{topic: "sensors/temp", payload: []byte(`{"v":21}`), qos: 1, retained: true})
	tool.onMessageReceived(fakeMQTTMessage{topic: "sensors/hum", payload: []byte{0x00, 0x01}, qos: 0})
	st = tool.getStatus()
	if st.RxCount != 2 || st.RxBytes != int64(len(`{"v":21}`)+2) {
		t.Fatalf("接收统计异常: %+v", st)
	}
	tool.mu.RLock()
	sub := tool.subs["sensors/#"]
	tool.mu.RUnlock()
	if sub == nil || sub.MsgCount != 2 {
		t.Fatalf("通配符订阅计数异常: %+v", sub)
	}
	if len(st.Logs) < 2 {
		t.Fatalf("应记录接收日志，实际 %+v", st.Logs)
	}
	last := st.Logs[len(st.Logs)-1]
	if last.Direction != "rx" || last.Topic != "sensors/hum" || last.Format != "hex" || last.Hex != "00 01" {
		t.Fatalf("接收日志异常: %+v", last)
	}

	// 精确订阅匹配分支
	tool.mu.Lock()
	tool.subs["exact/topic"] = &SubInfo{Topic: "exact/topic"}
	tool.mu.Unlock()
	tool.onMessageReceived(fakeMQTTMessage{topic: "exact/topic", payload: []byte("hello")})
	tool.mu.RLock()
	exact := tool.subs["exact/topic"]
	tool.mu.RUnlock()
	if exact.MsgCount != 1 {
		t.Fatalf("精确订阅计数异常: %+v", exact)
	}

	// 校验分支
	if _, err := tool.Run(context.Background(), `{"action":"subscribe","topic":"  "}`); err == nil {
		t.Fatal("空订阅主题应报错")
	}
	if _, err := tool.Run(context.Background(), `{"action":"unsubscribe","topic":""}`); err == nil {
		t.Fatal("空取消订阅主题应报错")
	}
	if _, err := tool.Run(context.Background(), `{"action":"publish","topic":"","payload":"x"}`); err == nil {
		t.Fatal("空发布主题应报错")
	}
	if _, err := tool.Run(context.Background(), `{"action":"connect"}`); err == nil {
		t.Fatal("缺失连接配置应报错")
	}
	if _, err := tool.Run(context.Background(), `{"action":"unknown"}`); err == nil {
		t.Fatal("未知操作应报错")
	}
	if _, err := tool.Run(context.Background(), `{bad`); err == nil {
		t.Fatal("非法 JSON 应报错")
	}
	if _, err := tool.Run(context.Background(), `{"action":"clear-logs"}`); err != nil {
		t.Fatalf("清空日志失败: %v", err)
	} else if len(tool.getStatus().Logs) != 0 {
		t.Fatal("清空日志后应为空")
	}
}

func TestMQTTClient_PublishSubscribeWithLocalBroker(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("alloc port failed: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	srv := mqttserver.New()
	ctx := context.Background()
	srvCfg, _ := json.Marshal(map[string]any{
		"action": "start",
		"config": map[string]any{
			"host":           "127.0.0.1",
			"port":           port,
			"enableWs":       false,
			"allowAnonymous": true,
		},
	})
	if _, err := srv.Run(ctx, string(srvCfg)); err != nil {
		t.Fatalf("start local broker failed: %v", err)
	}
	defer srv.Close()

	tool := New()
	defer tool.Close()

	connPayload, _ := json.Marshal(ActionRequest{
		Action: ActionConnect,
		ConnConfig: &ConnConfig{
			Broker:         "127.0.0.1",
			Port:           port,
			Protocol:       "tcp",
			ClientID:       "pubsub-test-client",
			CleanSession:   true,
			ConnectTimeout: 3,
		},
	})
	res, err := tool.Run(ctx, string(connPayload))
	if err != nil {
		t.Fatalf("connect failed: %v", err)
	}
	st := res.(OverallStatus)
	if !st.Connected || st.BrokerURL == "" || st.ConnectTime == "" || st.ClientID != "pubsub-test-client" {
		t.Fatalf("连接状态异常: %+v", st)
	}

	// 订阅通配符主题
	if _, err := tool.Run(ctx, `{"action":"subscribe","topic":"devices/+/state","qos":1}`); err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}
	st = tool.getStatus()
	if len(st.Subs) != 1 || st.Subs[0].MsgCount != 0 {
		t.Fatalf("订阅状态异常: %+v", st.Subs)
	}

	// 发布 JSON 文本并等待回环接收
	if _, err := tool.Run(ctx, `{"action":"publish","topic":"devices/a/state","qos":1,"payload":"{\"online\":true}"}`); err != nil {
		t.Fatalf("publish json failed: %v", err)
	}
	waitForMQTTLog(t, tool, func(l LogMsg) bool { return l.Direction == "rx" && l.Topic == "devices/a/state" })

	// 发布 HEX 载荷
	if _, err := tool.Run(ctx, `{"action":"publish","topic":"devices/b/state","qos":0,"payload":"01 0A FF","format":"hex"}`); err != nil {
		t.Fatalf("publish hex failed: %v", err)
	}
	waitForMQTTLog(t, tool, func(l LogMsg) bool { return l.Direction == "tx" && l.Topic == "devices/b/state" && l.Format == "hex" })

	// 非法 HEX 载荷
	if _, err := tool.Run(ctx, `{"action":"publish","topic":"devices/c/state","payload":"ZZ","format":"hex"}`); err == nil {
		t.Fatal("非法 HEX 载荷应报错")
	}

	// 取消订阅后再发布不应再收到该主题消息
	if _, err := tool.Run(ctx, `{"action":"unsubscribe","topic":"devices/+/state"}`); err != nil {
		t.Fatalf("unsubscribe failed: %v", err)
	}
	st = tool.getStatus()
	if len(st.Subs) != 0 {
		t.Fatalf("取消订阅后主题应清空: %+v", st.Subs)
	}
	if st.TxCount < 2 || st.TxBytes == 0 || st.RxCount < 1 {
		t.Fatalf("收发统计异常: %+v", st)
	}
	// 确认日志包含 JSON 格式识别与 hex 编码
	foundJSON := false
	for _, l := range st.Logs {
		if l.Direction == "rx" && l.Format == "json" && strings.Contains(l.Hex, "7B") {
			foundJSON = true
		}
	}
	if !foundJSON {
		t.Fatalf("未找到 JSON 接收日志: %+v", st.Logs)
	}
}

func waitForMQTTLog(t *testing.T, tool *Tool, match func(LogMsg) bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		for _, l := range tool.getStatus().Logs {
			if match(l) {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("等待 MQTT 日志超时，当前日志: %+v", tool.getStatus().Logs)
}
