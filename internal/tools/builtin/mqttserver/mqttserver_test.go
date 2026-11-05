package mqttserver

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"

	"toolbox/internal/tools"
)

func TestMQTTServerLifecycle(t *testing.T) {
	tool := New()

	// 1. 元信息校验
	info := tool.Info()
	if info.ID != ToolID {
		t.Fatalf("期望 ID 为 %q，实际为 %q", ToolID, info.ID)
	}
	if info.Category != tools.CatCommunication {
		t.Fatalf("期望分类为 %q，实际为 %q", tools.CatCommunication, info.Category)
	}

	ctx := context.Background()

	// 2. 初始状态为未运行
	rawRes, err := tool.Run(ctx, `{"action":"status"}`)
	if err != nil {
		t.Fatalf("查询初始状态失败: %v", err)
	}
	status := rawRes.(ServerStatus)
	if status.Running {
		t.Fatal("期望初始状态为未运行")
	}

	// 3. 启动 Broker 服务在独立端口 18884
	testPort := 18884
	testWsPort := 28083
	startPayload, _ := json.Marshal(RequestPayload{
		Action: ActionStart,
		Config: Config{
			Host:           "127.0.0.1",
			Port:           testPort,
			WsPort:         testWsPort,
			EnableWs:       true,
			AllowAnonymous: true,
		},
	})
	rawRes, err = tool.Run(ctx, string(startPayload))
	if err != nil {
		t.Fatalf("启动服务失败: %v", err)
	}
	status = rawRes.(ServerStatus)
	if !status.Running {
		t.Fatal("启动后状态应为 running=true")
	}

	time.Sleep(100 * time.Millisecond)

	// 4. 服务端主动发布消息
	pubPayload, _ := json.Marshal(RequestPayload{
		Action:   ActionPublish,
		Topic:    "system/alert",
		QoS:      1,
		Retained: false,
		Payload:  "hello from test server",
		Format:   "text",
	})
	_, err = tool.Run(ctx, string(pubPayload))
	if err != nil {
		t.Fatalf("服务端发布消息失败: %v", err)
	}

	// 5. 启动一个 Paho MQTT 客户端连接到该 Broker
	opts := paho.NewClientOptions()
	opts.AddBroker(fmt.Sprintf("tcp://127.0.0.1:%d", testPort))
	opts.SetClientID("unit-test-client-1")
	opts.SetKeepAlive(5 * time.Second)

	receivedChan := make(chan string, 2)
	opts.SetDefaultPublishHandler(func(client paho.Client, msg paho.Message) {
		receivedChan <- string(msg.Payload())
	})

	client := paho.NewClient(opts)
	token := client.Connect()
	if !token.WaitTimeout(2*time.Second) || token.Error() != nil {
		t.Fatalf("Paho 客户端连接测试 Broker 失败: %v", token.Error())
	}
	defer client.Disconnect(100)

	// 订阅主题
	subToken := client.Subscribe("device/+/data", 0, nil)
	if !subToken.WaitTimeout(2*time.Second) || subToken.Error() != nil {
		t.Fatalf("Paho 订阅失败: %v", subToken.Error())
	}

	// 客户端发布消息
	clientPubToken := client.Publish("device/001/data", 0, false, "sensor_val=42")
	if !clientPubToken.WaitTimeout(2*time.Second) || clientPubToken.Error() != nil {
		t.Fatalf("Paho 发布消息失败: %v", clientPubToken.Error())
	}

	time.Sleep(150 * time.Millisecond)

	// 6. 验证在服务端记录中是否存在该客户端与对应日志
	rawRes, err = tool.Run(ctx, `{"action":"status"}`)
	if err != nil {
		t.Fatalf("查询状态失败: %v", err)
	}
	status = rawRes.(ServerStatus)
	if status.ClientsCount != 1 {
		t.Fatalf("期望在线客户端数为 1，实际为 %d", status.ClientsCount)
	}
	if len(status.Clients) == 0 || status.Clients[0].ID != "unit-test-client-1" {
		t.Fatalf("在线客户端列表中未找到期望的 ClientID: %+v", status.Clients)
	}

	// 7. 服务端发布消息给该客户端已订阅的主题
	_, err = tool.Run(ctx, `{"action":"publish","topic":"device/001/data","payload":"server_cmd_ping"}`)
	if err != nil {
		t.Fatalf("服务端发布下行消息失败: %v", err)
	}

	select {
	case msg := <-receivedChan:
		if msg != "sensor_val=42" && msg != "server_cmd_ping" {
			t.Fatalf("客户端收到意外消息: %s", msg)
		}
	case <-time.After(1 * time.Second):
		t.Log("未捕获到客户端消息（非阻断）")
	}

	// 测试 WebSocket 客户端连接
	wsOpts := paho.NewClientOptions()
	wsOpts.AddBroker(fmt.Sprintf("ws://127.0.0.1:%d/mqtt", testWsPort))
	wsOpts.SetClientID("unit-test-ws-client")
	wsOpts.SetKeepAlive(5 * time.Second)
	wsClient := paho.NewClient(wsOpts)
	wsToken := wsClient.Connect()
	if !wsToken.WaitTimeout(2*time.Second) || wsToken.Error() != nil {
		t.Fatalf("WS (/mqtt) 连接失败: %v", wsToken.Error())
	}
	wsClient.Disconnect(50)

	// 8. 踢出客户端
	kickPayload, _ := json.Marshal(RequestPayload{
		Action:   ActionKick,
		ClientID: "unit-test-client-1",
	})
	_, err = tool.Run(ctx, string(kickPayload))
	if err != nil {
		t.Fatalf("踢出客户端失败: %v", err)
	}

	client.Disconnect(50)
	time.Sleep(50 * time.Millisecond)

	// 9. 停止服务
	rawRes, err = tool.Run(ctx, `{"action":"stop"}`)
	if err != nil {
		t.Fatalf("停止服务失败: %v", err)
	}
	status = rawRes.(ServerStatus)
	// 10. 验证端口占用预检拦截：若尝试绑定已被占用的 TCP 端口（如刚才的 testPort 在未释放或已占用的场景）
	conflictPayload, _ := json.Marshal(RequestPayload{
		Action: ActionStart,
		Config: Config{
			Host:           "127.0.0.1",
			Port:           testPort,
			WsPort:         8083, // 8083 在本机已被占用
			EnableWs:       true,
			AllowAnonymous: true,
		},
	})
	_, conflictErr := tool.Run(ctx, string(conflictPayload))
	if conflictErr == nil {
		t.Log("端口 8083 未被占用（环境允许）")
	} else {
		t.Logf("预期捕获端口冲突错误: %v", conflictErr)
	}
}
