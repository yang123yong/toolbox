// Package websocketdebugger: WebSocket 调试工具内置模块入口，实现 tools.Tool 接口与调度路由
package websocketdebugger

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"toolbox/internal/tools"
)

// Tool 实现 tools.Tool 接口
type Tool struct {
	mu                sync.RWMutex
	clientWriteMu     sync.Mutex
	serverLifecycleMu sync.Mutex // 串行化服务端 start/stop，避免停止过程中重启引发竞态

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
	clientConnectSeq   atomic.Int64
	clientLastConfig   Payload

	// 服务端相关
	serverListener   net.Listener
	serverHTTP       *http.Server
	serverRunning    bool
	serverListenAddr string
	serverPath       string
	serverClients    map[string]*internalServerClient
	serverClientSeq  int64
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
		logs:          make([]LogMsg, 0, 500),
		maxLogs:       500,
	}
}

// Close 在应用或独立窗口退出时优雅断开 WebSocket 客户端并停止 Mock 服务端。
func (t *Tool) Close() error {
	_, _ = t.disconnectClient()
	_, err := t.stopServer()
	return err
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
	if strings.TrimSpace(payload) != "" {
		if err := json.Unmarshal([]byte(payload), &p); err != nil {
			return nil, fmt.Errorf("参数解析失败: %w", err)
		}
	}

	action := strings.TrimSpace(p.Action)
	if action == "" {
		action = ActionStatus
	}

	switch action {
	case ActionStatus:
		return t.getOverallStatusSince(p.SinceLogID), nil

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
	return t.getOverallStatusSince(0)
}

// getOverallStatusSince 按 sinceID 返回全量或增量日志状态（带读锁）
func (t *Tool) getOverallStatusSince(sinceID int64) OverallStatus {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.getOverallStatusLockedSince(sinceID)
}

// getOverallStatusLocked 组装整体汇总状态（假设已持有锁）
func (t *Tool) getOverallStatusLocked() OverallStatus {
	return t.getOverallStatusLockedSince(0)
}

// getOverallStatusLockedSince 组装整体汇总状态；sinceID > 0 时仅拷贝新增日志，避免高频轮询重复传输历史大日志
func (t *Tool) getOverallStatusLockedSince(sinceID int64) OverallStatus {
	clientStat := ClientStatus{
		Connected:          t.clientConnected,
		TargetURL:          t.clientTargetURL,
		LocalAddr:          t.clientLocalAddr,
		HandshakeLatencyMs: t.clientHandshakeLat,
		ConnectedAt:        t.clientConnectedAt,
		RxBytes:            atomic.LoadInt64(&t.clientRxBytes),
		TxBytes:            atomic.LoadInt64(&t.clientTxBytes),
		RxCount:            atomic.LoadInt64(&t.clientRxCount),
		TxCount:            atomic.LoadInt64(&t.clientTxCount),
		LastError:          t.clientLastError,
	}

	clients := make([]ServerClientInfo, 0, len(t.serverClients))
	for _, c := range t.serverClients {
		clients = append(clients, ServerClientInfo{
			ID:          c.id,
			RemoteAddr:  c.remoteAddr,
			ConnectedAt: c.connectedAt,
			RxBytes:     atomic.LoadInt64(&c.rxBytes),
			TxBytes:     atomic.LoadInt64(&c.txBytes),
		})
	}
	// 按连接时间与客户端序号稳定排序，避免遍历 map 导致前端客户端列表每次轮询随机跳位
	sort.Slice(clients, func(i, j int) bool {
		if clients[i].ConnectedAt != clients[j].ConnectedAt {
			return clients[i].ConnectedAt < clients[j].ConnectedAt
		}
		if len(clients[i].ID) != len(clients[j].ID) {
			return len(clients[i].ID) < len(clients[j].ID)
		}
		return clients[i].ID < clients[j].ID
	})

	serverStat := ServerStatus{
		Running:     t.serverRunning,
		ListenAddr:  t.serverListenAddr,
		Path:        t.serverPath,
		ClientCount: len(clients),
		Clients:     clients,
		RxBytes:     atomic.LoadInt64(&t.serverRxBytes),
		TxBytes:     atomic.LoadInt64(&t.serverTxBytes),
		RxCount:     atomic.LoadInt64(&t.serverRxCount),
		TxCount:     atomic.LoadInt64(&t.serverTxCount),
		LastError:   t.serverLastError,
	}

	// 浅拷贝 logs 切片以保证并发只读安全；增量轮询时只返回新增日志
	var logCopies []LogMsg
	if sinceID > 0 {
		logCopies = make([]LogMsg, 0, 8)
		for _, l := range t.logs {
			if l.ID > sinceID {
				logCopies = append(logCopies, l)
			}
		}
	} else {
		logCopies = make([]LogMsg, len(t.logs))
		copy(logCopies, t.logs)
	}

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

	if len(t.logs) >= t.maxLogs {
		copy(t.logs, t.logs[1:])
		t.logs[len(t.logs)-1] = msg
		return
	}
	t.logs = append(t.logs, msg)
}

// parseWSHexPayload 清洗并解码 Binary/Hex 发送帧（支持空格、换行、逗号、分号及 0x 前缀）。
func parseWSHexPayload(raw string) ([]byte, error) {
	tokens := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\r' || r == '\n' || r == ',' || r == ';'
	})
	var b strings.Builder
	for _, tok := range tokens {
		if strings.HasPrefix(tok, "0x") || strings.HasPrefix(tok, "0X") {
			tok = tok[2:]
		}
		if tok != "" {
			b.WriteString(tok)
		}
	}
	cleanHex := b.String()
	if cleanHex == "" {
		return nil, fmt.Errorf("发送内容不能为空")
	}
	if len(cleanHex)%2 != 0 {
		return nil, fmt.Errorf("十六进制数据长度必须为偶数（当前有效字符数 %d）", len(cleanHex))
	}
	decoded, err := hex.DecodeString(cleanHex)
	if err != nil {
		return nil, fmt.Errorf("无效的十六进制数据: %w", err)
	}
	return decoded, nil
}
