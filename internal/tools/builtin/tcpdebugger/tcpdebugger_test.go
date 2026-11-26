package tcpdebugger

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"testing"
	"time"
)

func TestTCPDebuggerTool(t *testing.T) {
	tool := New()

	// 1. 验证初始状态
	res, err := tool.Run(context.Background(), `{"action":"status"}`)
	if err != nil {
		t.Fatalf("查询初始状态失败: %v", err)
	}
	status, ok := res.(OverallStatus)
	if !ok || status.Client.Connected || status.Server.Running {
		t.Fatalf("初始状态不符: %+v", res)
	}

	// 2. 启动本地测试 TCP 服务端监听
	port := 19876
	startPayload := fmt.Sprintf(`{"action":"server-start", "host":"127.0.0.1", "port":%d}`, port)
	res, err = tool.Run(context.Background(), startPayload)
	if err != nil {
		t.Fatalf("启动服务失败: %v", err)
	}
	status = res.(OverallStatus)
	if !status.Server.Running {
		t.Fatalf("服务端启动失败")
	}
	if status.Server.Port != port {
		t.Fatalf("服务端 Port 状态不匹配: 期望 %d, 实际 %d", port, status.Server.Port)
	}
	if status.Server.Host != "127.0.0.1" {
		t.Fatalf("服务端 Host 状态不匹配: 期望 127.0.0.1, 实际 %s", status.Server.Host)
	}

	defer func() {
		_, _ = tool.Run(context.Background(), `{"action":"server-stop"}`)
		_, _ = tool.Run(context.Background(), `{"action":"client-disconnect"}`)
	}()

	// 3. 客户端模式连接服务端
	connPayload := fmt.Sprintf(`{"action":"client-connect", "host":"127.0.0.1", "port":%d}`, port)
	res, err = tool.Run(context.Background(), connPayload)
	if err != nil {
		t.Fatalf("客户端连接失败: %v", err)
	}
	status = res.(OverallStatus)
	if !status.Client.Connected {
		t.Fatalf("客户端未能成功连接")
	}
	if status.Client.Port != port {
		t.Fatalf("客户端 Port 状态不匹配: 期望 %d, 实际 %d", port, status.Client.Port)
	}
	if status.Client.Host != "127.0.0.1" {
		t.Fatalf("客户端 Host 状态不匹配: 期望 127.0.0.1, 实际 %s", status.Client.Host)
	}

	time.Sleep(100 * time.Millisecond)

	// 4. 客户端发送 Text 数据给服务端
	sendPayload := `{"action":"client-send", "data":"Hello Server", "dataType":"text", "appendCrlf":true}`
	res, err = tool.Run(context.Background(), sendPayload)
	if err != nil {
		t.Fatalf("客户端发送失败: %v", err)
	}

	time.Sleep(150 * time.Millisecond)

	// 5. 校验服务端是否成功接收到了该连接与数据
	statusRes, _ := tool.Run(context.Background(), `{"action":"status"}`)
	status = statusRes.(OverallStatus)
	if len(status.Server.Clients) == 0 {
		t.Fatalf("服务端未注册任何客户端连接")
	}

	// 6. 服务端广播发送 HEX 数据给客户端
	serverSendPayload := `{"action":"server-send", "clientId":"all", "data":"48 65 6c 6c 6f", "dataType":"hex"}`
	res, err = tool.Run(context.Background(), serverSendPayload)
	if err != nil {
		t.Fatalf("服务端广播发送失败: %v", err)
	}

	time.Sleep(150 * time.Millisecond)

	// 7. 测试剔除客户端（修正原 %q 双重引号问题并校验客户端确已清空）
	clientID := status.Server.Clients[0].ID
	kickPayload := fmt.Sprintf(`{"action":"server-kick", "clientId":%q}`, clientID)
	kickRes, kickErr := tool.Run(context.Background(), kickPayload)
	if kickErr != nil {
		t.Fatalf("剔除客户端失败: %v", kickErr)
	}
	kickStatus := kickRes.(OverallStatus)
	if len(kickStatus.Server.Clients) != 0 {
		t.Fatalf("剔除客户端后仍残留 %d 个在线客户端", len(kickStatus.Server.Clients))
	}

	// 8. 测试停止服务端
	stopRes, err := tool.Run(context.Background(), `{"action":"server-stop"}`)
	if err != nil {
		t.Fatalf("停止服务失败: %v", err)
	}
	status = stopRes.(OverallStatus)
	if status.Server.Running {
		t.Fatalf("停止服务后 Running 状态未置为 false")
	}
}

func TestTCPDebugger_CodecAndValidation(t *testing.T) {
	// 1. HEX 解析应支持多种分隔符与 0x 前缀
	got, err := prepareBytes("0x48, 0x65\t6C;6C\r\n6F", "hex", false)
	if err != nil {
		t.Fatalf("prepareBytes valid failed: %v", err)
	}
	if !bytes.Equal(got, []byte("Hello")) {
		t.Fatalf("prepareBytes got %X, want %X", got, []byte("Hello"))
	}

	// 空内容、奇数长度或非法 HEX 必须报错
	for _, tc := range []struct {
		raw      string
		dataType string
	}{
		{"", "text"},
		{"   ", "hex"},
		{"48 6", "hex"},
		{"48 ZZ", "hex"},
	} {
		if _, err := prepareBytes(tc.raw, tc.dataType, false); err == nil {
			t.Errorf("expected prepareBytes(%q, %q) error", tc.raw, tc.dataType)
		}
	}

	// 2. 空 JSON payload 兼容默认查 status
	tool := New()
	if res, err := tool.Run(context.Background(), ""); err != nil {
		t.Fatalf("Run empty payload failed: %v", err)
	} else if _, ok := res.(OverallStatus); !ok {
		t.Fatalf("expected OverallStatus, got %T", res)
	}

	// 3. 非法端口必须拒绝而不是静默修改
	for _, p := range []string{
		`{"action":"client-connect","host":"127.0.0.1","port":0}`,
		`{"action":"client-connect","host":"::1","port":70000}`,
		`{"action":"server-start","host":"127.0.0.1","port":-1}`,
		`{"action":"server-start","host":"::1","port":65536}`,
	} {
		if _, err := tool.Run(context.Background(), p); err == nil {
			t.Errorf("expected port validation error for %s", p)
		}
	}

	// 4. 验证 addLogLocked 环形上限
	tool.mu.Lock()
	for i := 1; i <= tool.maxLogs+5; i++ {
		tool.addLogLocked("sys", "127.0.0.1:0", "client", "text", fmt.Sprintf("entry-%d", i), nil)
	}
	if len(tool.logs) != tool.maxLogs || tool.logs[0].Text != "entry-6" {
		tool.mu.Unlock()
		t.Fatalf("unexpected ring buffer state: len=%d first=%q", len(tool.logs), tool.logs[0].Text)
	}
	tool.mu.Unlock()
}

// 确保测试引入 net
var _ = net.Dial
