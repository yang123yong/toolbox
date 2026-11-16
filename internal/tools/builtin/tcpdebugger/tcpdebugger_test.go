package tcpdebugger

import (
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

	// 7. 测试剔除客户端
	clientID := status.Server.Clients[0].ID
	kickPayload := fmt.Sprintf(`{"action":"server-kick", "clientId":"%q"}`, clientID)
	_, _ = tool.Run(context.Background(), kickPayload)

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

// 确保测试引入 net
var _ = net.Dial
