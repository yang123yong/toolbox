package mqttserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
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
	// 10. 使用测试进程内占用的确定性端口验证端口冲突拦截
	busyLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("创建占用监听失败: %v", err)
	}
	defer busyLn.Close()
	busyPort := busyLn.Addr().(*net.TCPAddr).Port

	conflictPayload, _ := json.Marshal(RequestPayload{
		Action: ActionStart,
		Config: Config{
			Host:           "127.0.0.1",
			Port:           testPort,
			WsPort:         busyPort,
			EnableWs:       true,
			AllowAnonymous: true,
		},
	})
	if _, conflictErr := tool.Run(ctx, string(conflictPayload)); conflictErr == nil {
		t.Fatalf("期望端口冲突 (%d) 时报错，但实际成功", busyPort)
	}
}

func TestMQTTServer_ValidationAndHex(t *testing.T) {
	// 1. 校验端口、同端口冲突与匿名用户名要求
	if _, _, _, err := validateAndNormalizeConfig(Config{Port: 70000}); err == nil {
		t.Error("expected out-of-range TCP port error")
	}
	if _, _, _, err := validateAndNormalizeConfig(Config{Port: 1883, EnableWs: true, WsPort: 1883}); err == nil {
		t.Error("expected TCP/WS equal port conflict error")
	}
	if _, _, _, err := validateAndNormalizeConfig(Config{AllowAnonymous: false, AuthUser: "   "}); err == nil {
		t.Error("expected empty authUser error when allowAnonymous is false")
	}
	cfg, tcpAddr, wsAddr, err := validateAndNormalizeConfig(Config{Host: "::1", Port: 1883, EnableWs: true, WsPort: 8083, AllowAnonymous: true})
	if err != nil || cfg.Host != "::1" || tcpAddr != "[::1]:1883" || wsAddr != "[::1]:8083" {
		t.Fatalf("unexpected IPv6 config result: tcp=%q ws=%q err=%v", tcpAddr, wsAddr, err)
	}

	// 2. HEX 解析校验
	got, err := parseServerHexPayload("0x01, 0x03\t00;FF")
	if err != nil || !bytes.Equal(got, []byte{0x01, 0x03, 0x00, 0xFF}) {
		t.Fatalf("parseServerHexPayload valid got %X err=%v", got, err)
	}
	for _, invalid := range []string{"   ", "A", "01 ZZ"} {
		if _, err := parseServerHexPayload(invalid); err == nil {
			t.Errorf("expected parseServerHexPayload(%q) error", invalid)
		}
	}

	// 3. 非法 QoS 拒绝
	tool := New()
	if _, err := tool.Run(context.Background(), `{"action":"publish","topic":"test/a","qos":3,"payload":"hi"}`); err == nil {
		t.Error("expected invalid publish QoS error")
	}
}

// TestMQTTServer_StopWhileConnectedAndRestart 验证有 TCP + WebSocket 客户端在线时停止服务端不卡死，且可立即同端口重启。
func TestMQTTServer_StopWhileConnectedAndRestart(t *testing.T) {
	tool := New()
	defer tool.Close()

	// 分配两个空闲端口
	ln1, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("alloc tcp port failed: %v", err)
	}
	tcpPort := ln1.Addr().(*net.TCPAddr).Port
	_ = ln1.Close()

	ln2, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("alloc ws port failed: %v", err)
	}
	wsPort := ln2.Addr().(*net.TCPAddr).Port
	_ = ln2.Close()

	ctx := context.Background()
	startReq, _ := json.Marshal(RequestPayload{
		Action: ActionStart,
		Config: Config{
			Host:           "127.0.0.1",
			Port:           tcpPort,
			WsPort:         wsPort,
			EnableWs:       true,
			AllowAnonymous: true,
		},
	})

	for round := 1; round <= 3; round++ {
		if _, err := tool.Run(ctx, string(startReq)); err != nil {
			t.Fatalf("round %d start failed: %v", round, err)
		}

		// 同时连入 TCP 和 WebSocket 客户端（开启 AutoReconnect 模拟真实前端场景）
		tcpOpts := paho.NewClientOptions().
			AddBroker(fmt.Sprintf("tcp://127.0.0.1:%d", tcpPort)).
			SetClientID(fmt.Sprintf("restart-tcp-%d", round)).
			SetAutoReconnect(true).
			SetConnectTimeout(2 * time.Second)
		tcpClient := paho.NewClient(tcpOpts)
		if tok := tcpClient.Connect(); !tok.WaitTimeout(2*time.Second) || tok.Error() != nil {
			t.Fatalf("round %d tcp connect failed: %v", round, tok.Error())
		}

		wsOpts := paho.NewClientOptions().
			AddBroker(fmt.Sprintf("ws://127.0.0.1:%d/mqtt", wsPort)).
			SetClientID(fmt.Sprintf("restart-ws-%d", round)).
			SetAutoReconnect(true).
			SetConnectTimeout(2 * time.Second)
		wsClient := paho.NewClient(wsOpts)
		if tok := wsClient.Connect(); !tok.WaitTimeout(2*time.Second) || tok.Error() != nil {
			tcpClient.Disconnect(50)
			t.Fatalf("round %d ws connect failed: %v", round, tok.Error())
		}

		// 在客户端不断开的情况下直接停止服务端，验证在 3 秒内返回（绝不死锁或长期阻塞）
		stopStart := time.Now()
		res, err := tool.Run(ctx, `{"action":"stop"}`)
		elapsed := time.Since(stopStart)

		tcpClient.Disconnect(50)
		wsClient.Disconnect(50)

		if err != nil {
			t.Fatalf("round %d stop failed: %v", round, err)
		}
		if elapsed > 3*time.Second {
			t.Fatalf("round %d stop took too long (%v)", round, elapsed)
		}
		st := res.(ServerStatus)
		if st.Running {
			t.Fatalf("round %d expected running=false after stop", round)
		}
	}
}

// TestMQTTServer_StartWaitsForWebsocketReady 验证 Start 返回后 TCP 与 WebSocket 端口已立即可连接（无需调用方额外等待）。
func TestMQTTServer_StartWaitsForWebsocketReady(t *testing.T) {
	tool := New()
	defer tool.Close()

	ln1, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("alloc tcp port failed: %v", err)
	}
	tcpPort := ln1.Addr().(*net.TCPAddr).Port
	_ = ln1.Close()

	ln2, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("alloc ws port failed: %v", err)
	}
	wsPort := ln2.Addr().(*net.TCPAddr).Port
	_ = ln2.Close()

	ctx := context.Background()
	startReq, _ := json.Marshal(RequestPayload{
		Action: ActionStart,
		Config: Config{
			Host:           "127.0.0.1",
			Port:           tcpPort,
			WsPort:         wsPort,
			EnableWs:       true,
			AllowAnonymous: true,
		},
	})

	for round := 1; round <= 5; round++ {
		if _, err := tool.Run(ctx, string(startReq)); err != nil {
			t.Fatalf("round %d start failed: %v", round, err)
		}

		wsOpts := paho.NewClientOptions().
			AddBroker(fmt.Sprintf("ws://127.0.0.1:%d/mqtt", wsPort)).
			SetClientID(fmt.Sprintf("ready-ws-%d", round)).
			SetConnectTimeout(2 * time.Second)
		wsClient := paho.NewClient(wsOpts)
		if tok := wsClient.Connect(); !tok.WaitTimeout(2*time.Second) || tok.Error() != nil {
			t.Fatalf("round %d immediate ws connect after start failed: %v", round, tok.Error())
		}
		wsClient.Disconnect(50)

		if _, err := tool.Run(ctx, `{"action":"stop"}`); err != nil {
			t.Fatalf("round %d stop failed: %v", round, err)
		}
	}
}

func TestWaitForListeners(t *testing.T) {
	closedLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("alloc port failed: %v", err)
	}
	closedAddr := closedLn.Addr().String()
	_ = closedLn.Close()

	if err := waitForListeners([]string{closedAddr}, 100*time.Millisecond); err == nil {
		t.Fatalf("expected timeout error for closed port %s", closedAddr)
	}

	readyLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("alloc ready port failed: %v", err)
	}
	defer readyLn.Close()
	if err := waitForListeners([]string{readyLn.Addr().String()}, 500*time.Millisecond); err != nil {
		t.Fatalf("expected ready listener %s, got %v", readyLn.Addr(), err)
	}
}

func TestMQTTServer_IncrementalLogs(t *testing.T) {
	tool := New()
	tool.appendLog(LogMsg{Type: "publish", Payload: "a"})
	tool.appendLog(LogMsg{Type: "publish", Payload: "b"})
	tool.appendLog(LogMsg{Type: "publish", Payload: "c"})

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
	got := raw.(ServerStatus)
	if len(got.Logs) != 2 || got.Logs[0].ID != full.Logs[1].ID {
		t.Fatalf("Run status sinceId 应返回 2 条增量日志，实际 %+v", got.Logs)
	}
}
