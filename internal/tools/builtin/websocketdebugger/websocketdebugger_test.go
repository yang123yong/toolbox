package websocketdebugger

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"testing"
	"time"
)

func TestWebSocketDebuggerLifecycle(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 1. 验证元信息
	info := tool.Info()
	if info.ID != ToolID {
		t.Fatalf("期望 ID 为 %q，实际为 %q", ToolID, info.ID)
	}

	// 2. 初始状态
	statusPayload, _ := json.Marshal(Payload{Action: ActionStatus})
	rawRes, err := tool.Run(ctx, string(statusPayload))
	if err != nil {
		t.Fatalf("查询初始状态失败: %v", err)
	}
	overall, ok := rawRes.(OverallStatus)
	if !ok || overall.Server.Running || overall.Client.Connected {
		t.Fatalf("初始状态应为未连接/未运行: %+v", overall)
	}

	// 3. 启动 Mock 服务端 (找一个空闲端口，如 18991)
	port := 18991
	startPayload, _ := json.Marshal(Payload{
		Action: ActionServerStart,
		Host:   "127.0.0.1",
		Port:   port,
		Path:   "/ws",
	})
	resStart, err := tool.Run(ctx, string(startPayload))
	if err != nil {
		t.Fatalf("启动 WebSocket 服务端失败: %v", err)
	}
	startStatus := resStart.(OverallStatus)
	if !startStatus.Server.Running {
		t.Fatalf("服务端应处于运行中: %+v", startStatus.Server)
	}

	defer func() {
		stopPayload, _ := json.Marshal(Payload{Action: ActionServerStop})
		_, _ = tool.Run(ctx, string(stopPayload))
	}()

	// 4. 客户端连接本地 Mock 服务
	connectPayload, _ := json.Marshal(Payload{
		Action: ActionClientConnect,
		URL:    fmt.Sprintf("ws://127.0.0.1:%d/ws", port),
		Headers: map[string]string{
			"X-Client-Tag": "UnitTester",
		},
	})
	resConn, err := tool.Run(ctx, string(connectPayload))
	if err != nil {
		t.Fatalf("客户端连接失败: %v", err)
	}
	connStatus := resConn.(OverallStatus)
	if !connStatus.Client.Connected {
		t.Fatalf("客户端应当处于已连接状态: %+v", connStatus.Client)
	}

	time.Sleep(100 * time.Millisecond)

	// 5. 客户端发送文本消息至服务端
	testMsg := "Hello WebSocket Server!"
	sendPayload, _ := json.Marshal(Payload{
		Action:   ActionClientSend,
		Data:     testMsg,
		DataType: "text",
	})
	_, err = tool.Run(ctx, string(sendPayload))
	if err != nil {
		t.Fatalf("客户端发送消息失败: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	// 检查状态与日志
	resAfterSend, _ := tool.Run(ctx, string(statusPayload))
	statAfterSend := resAfterSend.(OverallStatus)
	if statAfterSend.Client.TxBytes <= 0 {
		t.Fatalf("客户端 TxBytes 应大于 0，实际 %d", statAfterSend.Client.TxBytes)
	}
	if statAfterSend.Server.RxBytes <= 0 {
		t.Fatalf("服务端 RxBytes 应大于 0，实际 %d", statAfterSend.Server.RxBytes)
	}

	// 6. 服务端广播回送给客户端
	serverReply := "{\"status\":\"ok\",\"reply\":\"echo\"}"
	srvSendPayload, _ := json.Marshal(Payload{
		Action:   ActionServerSend,
		ClientID: "all",
		Data:     serverReply,
		DataType: "text",
	})
	_, err = tool.Run(ctx, string(srvSendPayload))
	if err != nil {
		t.Fatalf("服务端发送消息失败: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	// 7. 发送 Ping 帧
	pingPayload, _ := json.Marshal(Payload{
		Action: ActionClientSend,
		Data:   "ping-data",
		IsPing: true,
	})
	_, err = tool.Run(ctx, string(pingPayload))
	if err != nil {
		t.Fatalf("发送 Ping 帧失败: %v", err)
	}

	// 8. 客户端主动断开
	disconnPayload, _ := json.Marshal(Payload{Action: ActionClientDisconnect})
	resDisconn, err := tool.Run(ctx, string(disconnPayload))
	if err != nil {
		t.Fatalf("客户端断开连接失败: %v", err)
	}
	disconnStatus := resDisconn.(OverallStatus)
	if disconnStatus.Client.Connected {
		t.Fatalf("客户端应当已断开: %+v", disconnStatus.Client)
	}

	// 9. 清理日志
	clearPayload, _ := json.Marshal(Payload{Action: ActionClearLogs})
	resClear, err := tool.Run(ctx, string(clearPayload))
	if err != nil {
		t.Fatalf("清理日志失败: %v", err)
	}
	clearStatus := resClear.(OverallStatus)
	if len(clearStatus.Logs) != 0 {
		t.Fatalf("日志应当被清空，实际还剩 %d 条", len(clearStatus.Logs))
	}
}

func TestWebSocketDebugger_ValidationAndHex(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 空 payload 默认查 status
	if res, err := tool.Run(ctx, ""); err != nil {
		t.Fatalf("Run empty payload failed: %v", err)
	} else if _, ok := res.(OverallStatus); !ok {
		t.Fatalf("expected OverallStatus, got %T", res)
	}

	// Binary/Hex 解码与校验
	got, err := parseWSHexPayload("0x01, 0x03\t00;FF")
	if err != nil {
		t.Fatalf("parseWSHexPayload failed: %v", err)
	}
	if !bytes.Equal(got, []byte{0x01, 0x03, 0x00, 0xFF}) {
		t.Fatalf("parseWSHexPayload = %X, want 010300FF", got)
	}
	for _, invalid := range []string{"   ", "1", "01 ZZ"} {
		if _, err := parseWSHexPayload(invalid); err == nil {
			t.Errorf("expected parseWSHexPayload(%q) to fail", invalid)
		}
	}

	// 非法 URL 校验
	badConn, _ := json.Marshal(Payload{Action: ActionClientConnect, URL: "http://127.0.0.1:8080/ws"})
	if _, err := tool.Run(ctx, string(badConn)); err == nil {
		t.Fatalf("expected non-ws URL error")
	}

	// 非法端口校验
	badSrv, _ := json.Marshal(Payload{Action: ActionServerStart, Host: "::1", Port: 70000, Path: "/ws"})
	if _, err := tool.Run(ctx, string(badSrv)); err == nil {
		t.Fatalf("expected invalid port error")
	}

	// 验证服务端在线客户端列表排序稳定，不随 Go map 遍历顺序随机抖动
	tool.mu.Lock()
	tool.serverClients["ws_10"] = &internalServerClient{id: "ws_10", remoteAddr: "127.0.0.1:10010", connectedAt: "2026-11-26 14:00:01"}
	tool.serverClients["ws_2"] = &internalServerClient{id: "ws_2", remoteAddr: "127.0.0.1:10002", connectedAt: "2026-11-26 14:00:01"}
	tool.serverClients["ws_1"] = &internalServerClient{id: "ws_1", remoteAddr: "127.0.0.1:10001", connectedAt: "2026-11-26 14:00:00"}
	tool.mu.Unlock()

	for i := 0; i < 10; i++ {
		st := tool.getOverallStatus().Server
		if len(st.Clients) != 3 || st.Clients[0].ID != "ws_1" || st.Clients[1].ID != "ws_2" || st.Clients[2].ID != "ws_10" {
			t.Fatalf("round %d client order unstable: %+v", i, st.Clients)
		}
	}
}

func TestWebSocketDebugger_CloseCleanupAndRestart(t *testing.T) {
	tool := New()
	ctx := context.Background()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("alloc free port failed: %v", err)
	}
	portNum := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	// 先启动服务端并连入内置客户端，再验证 Close() 可同时断开双方并支持同端口立刻重启
	startPayload, _ := json.Marshal(Payload{Action: ActionServerStart, Host: "127.0.0.1", Port: portNum, Path: "/ws"})
	resStart, err := tool.Run(ctx, string(startPayload))
	if err != nil {
		t.Fatalf("start server failed: %v", err)
	}
	addr := resStart.(OverallStatus).Server.ListenAddr

	connPayload, _ := json.Marshal(Payload{
		Action:        ActionClientConnect,
		URL:           fmt.Sprintf("ws://%s/ws", addr),
		HeartbeatType: "none",
		AutoReconnect: true,
	})
	if _, err := tool.Run(ctx, string(connPayload)); err != nil {
		t.Fatalf("connect client failed: %v", err)
	}

	if err := tool.Close(); err != nil {
		t.Fatalf("Close() failed: %v", err)
	}
	st := tool.getOverallStatus()
	if st.Client.Connected || st.Server.Running {
		t.Fatalf("expected client and server closed after Close(): client=%v server=%v", st.Client.Connected, st.Server.Running)
	}

	// 验证端口已释放，可立即同端口重启
	reStartPayload, _ := json.Marshal(Payload{Action: ActionServerStart, Host: "127.0.0.1", Port: portNum, Path: "/ws"})
	if _, err := tool.Run(ctx, string(reStartPayload)); err != nil {
		t.Fatalf("restart on same port %d failed after Close(): %v", portNum, err)
	}
	_ = tool.Close()
}

func TestWebSocketDebugger_IncrementalLogs(t *testing.T) {
	tool := New()
	tool.mu.Lock()
	tool.appendLogLocked(LogMsg{Mode: "client", Direction: "rx", Type: "text", Data: "a"})
	tool.appendLogLocked(LogMsg{Mode: "client", Direction: "tx", Type: "text", Data: "b"})
	tool.appendLogLocked(LogMsg{Mode: "server", Direction: "rx", Type: "text", Data: "c"})
	tool.mu.Unlock()

	full := tool.getOverallStatusSince(0)
	if len(full.Logs) != 3 {
		t.Fatalf("全量日志应为 3 条，实际 %d", len(full.Logs))
	}
	delta := tool.getOverallStatusSince(full.Logs[1].ID)
	if len(delta.Logs) != 1 || delta.Logs[0].ID != full.Logs[2].ID || delta.Logs[0].Data != "c" {
		t.Fatalf("增量日志应只返回最后一条，实际 %+v", delta.Logs)
	}
	if len(tool.getOverallStatusSince(full.Logs[2].ID).Logs) != 0 {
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
