// Package tcpdebugger: TCP 调试工具内置模块入口，实现 tools.Tool 接口与调度路由
package tcpdebugger

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"toolbox/internal/tools"
)

// Tool 实现 tools.Tool 接口
type Tool struct {
	mu                sync.RWMutex
	serverLifecycleMu sync.Mutex // 串行化服务端启停，避免停止过程中立即重启产生竞态

	// 客户端相关
	clientConn       net.Conn
	clientConnected  bool
	clientHost       string
	clientPort       int
	clientTargetAddr string
	clientLocalAddr  string
	clientRxBytes    int64
	clientTxBytes    int64
	clientConnectSeq atomic.Int64

	// 服务端相关
	serverListener  net.Listener
	serverRunning   bool
	serverHost      string
	serverPort      int
	serverAddr      string
	serverClients   map[string]*internalClient
	serverClientSeq int64
	serverRxBytes   int64
	serverTxBytes   int64

	// 日志相关
	logIDCounter int64
	logs         []LogMsg
	maxLogs      int
}

// New 创建 TCP 调试工具实例
func New() *Tool {
	return &Tool{
		clientHost:    "127.0.0.1",
		clientPort:    8080,
		serverHost:    "0.0.0.0",
		serverPort:    9000,
		serverClients: make(map[string]*internalClient),
		logs:          make([]LogMsg, 0, 300),
		maxLogs:       300,
	}
}

// Close 在应用或独立窗口退出时断开 TCP 客户端并停止 TCP 监听服务。
func (t *Tool) Close() error {
	_, _ = t.disconnectClient()
	_, err := t.stopServer()
	return err
}

// Info 返回工具元信息
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "TCP 调试工具",
		Description: "强大的网络 Socket 调试利器：支持 TCP 客户端与服务端双模式、HEX/ASCII 收发高亮、多客户端管理与自动响应",
		Category:    tools.CatCommunication,
		Tags:        []string{"TCP调试", "网络测试", "Socket", "TCP Server", "TCP Client", "HEX发送", "网络工具", "协议调试"},
		Keywords: []string{
			"tcp", "socket", "客户端", "服务端", "网络调试", "hex",
			"十六进制", "网络通信", "tcp-debugger", "tcp-client", "tcp-server", "协议调试",
		},
		Icon:     "network",
		Order:    12,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		Degraded: "支持本地与远程 TCP Socket 通信调试",
		DocPath:  "docs/TCP调试工具使用说明.md",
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
		return t.connectClient(p.Host, p.Port)

	case ActionClientDisconnect:
		return t.disconnectClient()

	case ActionClientSend:
		return t.sendClientData(p.Data, p.DataType, p.AppendCRLF)

	case ActionServerStart:
		return t.startServer(p.Host, p.Port)

	case ActionServerStop:
		return t.stopServer()

	case ActionServerSend:
		return t.sendServerData(p.ClientID, p.Data, p.DataType, p.AppendCRLF)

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
		Connected:  t.clientConnected,
		Host:       t.clientHost,
		Port:       t.clientPort,
		TargetAddr: t.clientTargetAddr,
		LocalAddr:  t.clientLocalAddr,
		RxBytes:    atomic.LoadInt64(&t.clientRxBytes),
		TxBytes:    atomic.LoadInt64(&t.clientTxBytes),
	}

	clientInfos := make([]ClientInfo, 0, len(t.serverClients))
	for _, c := range t.serverClients {
		clientInfos = append(clientInfos, ClientInfo{
			ID:         c.id,
			RemoteAddr: c.remoteAddr,
			ConnTime:   c.connTime.Format("15:04:05"),
			RxBytes:    atomic.LoadInt64(&c.rxBytes),
			TxBytes:    atomic.LoadInt64(&c.txBytes),
		})
	}
	// 稳定排序，避免 Go map 遍历顺序随机导致连接列表在轮询时跳动
	sort.Slice(clientInfos, func(i, j int) bool {
		if clientInfos[i].ConnTime != clientInfos[j].ConnTime {
			return clientInfos[i].ConnTime < clientInfos[j].ConnTime
		}
		if len(clientInfos[i].ID) != len(clientInfos[j].ID) {
			return len(clientInfos[i].ID) < len(clientInfos[j].ID)
		}
		return clientInfos[i].ID < clientInfos[j].ID
	})

	serverStat := ServerStatus{
		Running:   t.serverRunning,
		Host:      t.serverHost,
		Port:      t.serverPort,
		LocalAddr: t.serverAddr,
		Clients:   clientInfos,
		RxBytes:   atomic.LoadInt64(&t.serverRxBytes),
		TxBytes:   atomic.LoadInt64(&t.serverTxBytes),
	}

	var logsCopy []LogMsg
	if sinceID > 0 {
		logsCopy = make([]LogMsg, 0, 8)
		for _, l := range t.logs {
			if l.ID > sinceID {
				logsCopy = append(logsCopy, l)
			}
		}
	} else {
		logsCopy = make([]LogMsg, len(t.logs))
		copy(logsCopy, t.logs)
	}

	return OverallStatus{
		Client: clientStat,
		Server: serverStat,
		Logs:   logsCopy,
	}
}

// addLogLocked 内部记录日志结构体
func (t *Tool) addLogLocked(dir string, remote string, mode string, format string, textVal string, rawBytes []byte) {
	t.logIDCounter++

	hexVal := ""
	if len(rawBytes) > 0 {
		hexVal = formatHex(rawBytes)
	} else if format == "hex" {
		hexVal = textVal
	}

	entry := LogMsg{
		ID:        t.logIDCounter,
		Time:      time.Now().Format("15:04:05.000"),
		Direction: dir,
		Remote:    remote,
		Mode:      mode,
		Format:    format,
		Text:      textVal,
		Hex:       hexVal,
		Size:      len(rawBytes),
	}

	if len(t.logs) >= t.maxLogs {
		copy(t.logs, t.logs[1:])
		t.logs[len(t.logs)-1] = entry
		return
	}
	t.logs = append(t.logs, entry)
}
