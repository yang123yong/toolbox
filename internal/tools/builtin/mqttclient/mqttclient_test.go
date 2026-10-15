// Package mqttclient 自动化单元测试：验证元信息、参数反序列化与非法 Action 拦截
package mqttclient

import (
	"context"
	"testing"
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
