// Package websocketdebugger: WebSocket 调试工具内置模块入口，实现 tools.Tool 接口与调度路由
package websocketdebugger

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"toolbox/internal/tools"
)

// Tool 实现 tools.Tool 接口
type Tool struct {
	mu sync.RWMutex

	// 客户端相关
	clientConn         *websocket.Conn
	clientConnected    bool
	clientTargetURL    string
	clientLocalAddr    string
	clientHandshakeLat int64
	clientConnectedAt  string
	clientLastError    string
	clientRxBytes      int64
	clientTxBytes      int64
	clientRxCount      int64
	clientTxCount      int64
	clientStopChan     chan struct{}
	clientManualClose  bool
	clientLastConfig   Payload

	// 服务端相关
	serverListener   net.Listener
	serverHTTP       *http.Server
	serverRunning    bool
	serverListenAddr string
	serverPath       string
	serverClients    map[string]*internalServerClient
	serverRxBytes    int64
	serverTxBytes    int64
	serverRxCount    int64
	serverTxCount    int64
	serverLastError  string

	// 消息日志
	logIDCounter int64
	logs         []LogMsg
	maxLogs      int
}

// New 创建 WebSocket 调试工具实例
func New() *Tool {
	return &Tool{
		serverClients: make(map[string]*internalServerClient),
		logs:          make([]LogMsg, 0),
		maxLogs:       500,
	}
}

// Info 返回工具元信息
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "WebSocket 调试",
		Description: "全能 WebSocket 双工长连接调试利器：支持客户端与 Mock 服务端、自定义 Headers/握手协议、心跳保活、Hex/文本收发与 JSON 高亮",
		Category:    tools.CatCommunication,
		Tags:        []string{"WebSocket", "ws", "wss", "Socket", "MockServer", "长连接", "通信调试", "心跳保活"},
		Keywords: []string{
			"websocket", "ws", "wss", "socket", "长连接", "客户端", "服务端",
			"mock", "心跳", "ping", "pong", "通信调试", "websocket-debugger",
		},
		Icon:     "network",
		Order:    14,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		Degraded: "支持本地与远程 WebSocket (ws:// / wss://) 全双工协议通信调试",
		DocPath:  "docs/WebSocket调试工具使用说明.md",
	}
}

// Run 处理前端 Action 请求
func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	switch p.Action {
	case ActionStatus:
		return t.getOverallStatus(), nil

	case ActionClientConnect:
		return t.connectClient(p)

	case ActionClientDisconnect:
		return t.disconnectClient()

	case ActionClientSend:
		return t.sendClientData(p.Data, p.DataType, p.IsPing)

	case ActionServerStart:
		return t.startServer(p.Host, p.Port, p.Path)

	case ActionServerStop:
		return t.stopServer()

	case ActionServerSend:
		return t.sendServerData(p.ClientID, p.Data, p.DataType)

	case ActionServerKick:
		return t.kickServerClient(p.ClientID)

	case ActionClearLogs:
		t.mu.Lock()
		if p.Mode == "client" || p.Mode == "server" {
			filtered := make([]LogMsg, 0, len(t.logs))
			for _, l := range t.logs {
				if l.Mode != p.Mode {
					filtered = append(filtered, l)
				}
			}
			t.logs = filtered
		} else {
			t.logs = make([]LogMsg, 0)
		}
		t.mu.Unlock()
		return t.getOverallStatus(), nil

	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}

// getOverallStatus 组装整体汇总状态（带读锁）
func (t *Tool) getOverallStatus() OverallStatus {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.getOverallStatusLocked()
}

// getOverallStatusLocked 组装整体汇总状态（假设已持有锁）
func (t *Tool) getOverallStatusLocked() OverallStatus {
	clientStat := ClientStatus{
		Connected:          t.clientConnected,
		TargetURL:          t.clientTargetURL,
		LocalAddr:          t.clientLocalAddr,
		HandshakeLatencyMs: t.clientHandshakeLat,
		ConnectedAt:        t.clientConnectedAt,
		RxBytes:            t.clientRxBytes,
		TxBytes:            t.clientTxBytes,
		RxCount:            t.clientRxCount,
		TxCount:            t.clientTxCount,
		LastError:          t.clientLastError,
	}

	clients := make([]ServerClientInfo, 0, len(t.serverClients))
	for _, c := range t.serverClients {
		clients = append(clients, ServerClientInfo{
			ID:          c.id,
			RemoteAddr:  c.remoteAddr,
			ConnectedAt: c.connectedAt,
			RxBytes:     c.rxBytes,
			TxBytes:     c.txBytes,
		})
	}

	serverStat := ServerStatus{
		Running:     t.serverRunning,
		ListenAddr:  t.serverListenAddr,
		Path:        t.serverPath,
		ClientCount: len(clients),
		Clients:     clients,
		RxBytes:     t.serverRxBytes,
		TxBytes:     t.serverTxBytes,
		RxCount:     t.serverRxCount,
		TxCount:     t.serverTxCount,
		LastError:   t.serverLastError,
	}

	// 浅拷贝 logs 切片以保证并发只读安全
	logCopies := make([]LogMsg, len(t.logs))
	copy(logCopies, t.logs)

	return OverallStatus{
		Client: clientStat,
		Server: serverStat,
		Logs:   logCopies,
	}
}

// appendLogLocked 插入一条日志（假设已持有写锁）
func (t *Tool) appendLogLocked(msg LogMsg) {
	t.logIDCounter++
	now := time.Now()
	msg.ID = t.logIDCounter
	msg.Time = now.Format("15:04:05.000")
	msg.Timestamp = now.UnixMilli()

	t.logs = append(t.logs, msg)
	if len(t.logs) > t.maxLogs {
		// 移除最早的多余日志
		t.logs = t.logs[len(t.logs)-t.maxLogs:]
	}
}
