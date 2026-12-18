// Package mqttclient 自动化单元测试：验证元信息、参数反序列化与非法 Action 拦截
package mqttclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"testing"
	"time"

	"toolbox/internal/tools/builtin/mqttserver"
)

func TestMQTTClient_Info(t *testing.T) {
	tool := New()
	info := tool.Info()
	if info.ID != ToolID {
		t.Fatalf("expected ID %s, got %s", ToolID, info.ID)
	}
	if info.Category != "communication" {
		t.Fatalf("expected category communication, got %s", info.Category)
	}
}

func TestMQTTClient_TopicMatch(t *testing.T) {
	tests := []struct {
		filter string
		topic  string
		want   bool
	}{
		{"#", "sensor/temp/living", true},
		{"+/temp", "kitchen/temp", true},
		{"+/temp", "kitchen/temp/1", false},
		{"sensor/+/living", "sensor/light/living", true},
		{"sensor/+/living", "sensor/light/bedroom", false},
		{"a/b/c", "a/b/c", true},
		{"a/b/c", "a/b/d", false},
	}

	for _, tt := range tests {
		got := matchMqttTopic(tt.filter, tt.topic)
		if got != tt.want {
			t.Errorf("matchMqttTopic(%q, %q) = %v, want %v", tt.filter, tt.topic, got, tt.want)
		}
	}
}

func TestMQTTClient_FormatDetection(t *testing.T) {
	if detectPayloadFormat([]byte(`{"hello": "world"}`)) != "json" {
		t.Errorf("expected json format")
	}
	if detectPayloadFormat([]byte(`[1, 2, 3]`)) != "json" {
		t.Errorf("expected json format")
	}
	if detectPayloadFormat([]byte("Plain UTF-8 text")) != "text" {
		t.Errorf("expected text format")
	}
	if detectPayloadFormat([]byte{0x00, 0x01, 0x02}) != "hex" {
		t.Errorf("expected hex format")
	}
}

func TestMQTTClient_StatusInitial(t *testing.T) {
	tool := New()
	res, err := tool.Run(context.Background(), `{"action":"status"}`)
	if err != nil {
		t.Fatalf("run status error: %v", err)
	}
	status, ok := res.(OverallStatus)
	if !ok {
		t.Fatalf("expected OverallStatus type")
	}
	if status.Connected {
		t.Fatalf("expected not connected initially")
	}
}

func TestMQTTClient_ValidationAndBrokerURL(t *testing.T) {
	// 1. IPv6 URL 拼接与默认端口
	_, port, proto, u, err := buildBrokerURL(ConnConfig{Broker: "::1", Protocol: "tcp"})
	if err != nil || port != 1883 || proto != "tcp" || u != "tcp://[::1]:1883" {
		t.Fatalf("unexpected tcp IPv6 result: port=%d proto=%s url=%q err=%v", port, proto, u, err)
	}

	_, portWss, _, uWss, err := buildBrokerURL(ConnConfig{Broker: "::1", Protocol: "wss"})
	if err != nil || portWss != 8084 || uWss != "wss://[::1]:8084/mqtt" {
		t.Fatalf("unexpected wss IPv6 result: port=%d url=%q err=%v", portWss, uWss, err)
	}

	// 2. 非法端口与 Will QoS 拒绝
	if _, _, _, _, err := buildBrokerURL(ConnConfig{Broker: "127.0.0.1", Port: 70000}); err == nil {
		t.Error("expected out-of-range port error")
	}
	if _, _, _, _, err := buildBrokerURL(ConnConfig{Broker: "127.0.0.1", WillEnabled: true, WillQoS: 3}); err == nil {
		t.Error("expected invalid will QoS error")
	}

	// 3. HEX 解析测试
	got, err := parseHexPayload("0x01, 0x03\t00;FF")
	if err != nil || !bytes.Equal(got, []byte{0x01, 0x03, 0x00, 0xFF}) {
		t.Fatalf("parseHexPayload valid got %X err=%v", got, err)
	}
	for _, invalid := range []string{"   ", "A", "01 ZZ"} {
		if _, err := parseHexPayload(invalid); err == nil {
			t.Errorf("expected parseHexPayload(%q) error", invalid)
		}
	}

	// 4. QoS 校验拦截
	tool := New()
	if _, err := tool.Run(context.Background(), `{"action":"subscribe","topic":"test/#","qos":3}`); err == nil {
		t.Error("expected invalid subscribe QoS error")
	}
	if _, err := tool.Run(context.Background(), `{"action":"publish","topic":"test/a","qos":3,"payload":"hi"}`); err == nil {
		t.Error("expected invalid publish QoS error")
	}
}

// TestMQTTClient_DisconnectAndClose 验证客户端连接后断开、服务端关闭期间带自动重连的断开以及 Close() 均不阻塞且状态清零。
func TestMQTTClient_DisconnectAndClose(t *testing.T) {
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

	clientTool := New()
	defer clientTool.Close()

	connPayload, _ := json.Marshal(ActionRequest{
		Action: ActionConnect,
		ConnConfig: &ConnConfig{
			Broker:         "127.0.0.1",
			Port:           port,
			Protocol:       "tcp",
			ClientID:       "test-close-client",
			AutoReconnect:  true,
			CleanSession:   true,
			ConnectTimeout: 3,
		},
	})
	res, err := clientTool.Run(ctx, string(connPayload))
	if err != nil {
		t.Fatalf("connect failed: %v", err)
	}
	if !res.(OverallStatus).Connected {
		t.Fatal("expected connected=true")
	}

	// 停止服务端，模拟服务端先行关闭导致客户端进入自动重连等待期
	_, _ = srv.Run(ctx, `{"action":"stop"}`)
	time.Sleep(100 * time.Millisecond)

	// 在自动重连期间调用 disconnect，必须立即清理并不再重连
	res, err = clientTool.Run(ctx, `{"action":"disconnect"}`)
	if err != nil {
		t.Fatalf("disconnect during reconnect failed: %v", err)
	}
	if res.(OverallStatus).Connected {
		t.Fatal("expected connected=false after disconnect")
	}
	if err := clientTool.Close(); err != nil {
		t.Fatalf("Close() failed: %v", err)
	}
	_ = fmt.Sprintf("verified port %d", port)
}

func TestMQTTClient_IncrementalLogs(t *testing.T) {
	tool := New()
	tool.appendSysLog("a")
	tool.appendSysLog("b")
	tool.appendSysLog("c")

	full := tool.getStatusSince(0)
	if len(full.Logs) != 3 {
		t.Fatalf("全量日志应为 3 条，实际 %d", len(full.Logs))
	}
	delta := tool.getStatusSince(full.Logs[1].ID)
	if len(delta.Logs) != 1 || delta.Logs[0].ID != full.Logs[2].ID || delta.Logs[0].Payload != "c" {
		t.Fatalf("增量日志应只返回最后一条，实际 %+v", delta.Logs)
	}
	if len(tool.getStatusSince(full.Logs[2].ID).Logs) != 0 {
		t.Fatal("无新日志时增量结果应为空")
	}

	raw, err := tool.Run(context.Background(), fmt.Sprintf(`{"action":"status","sinceId":%d}`, full.Logs[0].ID))
	if err != nil {
		t.Fatalf("status sinceId 错误: %v", err)
	}
	got := raw.(OverallStatus)
	if len(got.Logs) != 2 || got.Logs[0].ID != full.Logs[1].ID {
		t.Fatalf("Run status sinceId 应返回 2 条增量日志，实际 %+v", got.Logs)
	}
}
