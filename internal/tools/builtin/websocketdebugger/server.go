// Package websocketdebugger: WebSocket 本地轻量 Mock 服务端实现、客户端连接池与广播管理
package websocketdebugger

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

// internalServerClient 服务端管理的单个已连客户端
type internalServerClient struct {
	id          string
	conn        *websocket.Conn
	remoteAddr  string
	connectedAt string
	rxBytes     int64
	txBytes     int64
	stopChan    chan struct{}
	mu          sync.Mutex
}

// startServer 启动本地 WebSocket Mock 服务
func (t *Tool) startServer(host string, port int, path string) (OverallStatus, error) {
	if host == "" {
		host = "0.0.0.0"
	}
	if port <= 0 || port > 65535 {
		return t.getOverallStatus(), fmt.Errorf("端口号必须在 1~65535 之间")
	}
	path = strings.TrimSpace(path)
	if path == "" {
		path = "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	t.mu.Lock()
	if t.serverRunning {
		t.mu.Unlock()
		return t.getOverallStatus(), fmt.Errorf("WebSocket 服务端已在运行中: %s%s", t.serverListenAddr, t.serverPath)
	}

	listenAddr := fmt.Sprintf("%s:%d", host, port)
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		t.serverLastError = err.Error()
		t.mu.Unlock()
		return t.getOverallStatus(), fmt.Errorf("监听地址 %s 失败: %w", listenAddr, err)
	}

	upgrader := websocket.Upgrader{
		HandshakeTimeout: 10 * time.Second,
		CheckOrigin: func(r *http.Request) bool {
			return true // 允许所有来源跨域连接，方便本地与跨机联调
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		wsConn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		t.handleServerNewClient(wsConn, r)
	})

	// 根路径兜底（如果用户指定的不是 /，根路径返回简要提示）
	if path != "/" {
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = fmt.Fprintf(w, "WebSocket Mock Server is running.\nConnect to: ws://%s%s\n", r.Host, path)
		})
	}

	server := &http.Server{
		Handler: mux,
	}

	t.serverListener = listener
	t.serverHTTP = server
	t.serverRunning = true
	t.serverListenAddr = listenAddr
	t.serverPath = path
	t.serverClients = make(map[string]*internalServerClient)
	t.serverRxBytes = 0
	t.serverTxBytes = 0
	t.serverRxCount = 0
	t.serverTxCount = 0
	t.serverLastError = ""

	t.appendLogLocked(LogMsg{
		Mode:      "server",
		Direction: DirSys,
		Type:      TypeMsgText,
		Data:      fmt.Sprintf("WebSocket 服务端已启动，监听地址: %s，路径: %s", listenAddr, path),
	})
	t.mu.Unlock()

	go func() {
		_ = server.Serve(listener)
	}()

	return t.getOverallStatus(), nil
}

// stopServer 停止 WebSocket 服务端
func (t *Tool) stopServer() (OverallStatus, error) {
	t.mu.Lock()
	if !t.serverRunning {
		t.mu.Unlock()
		return t.getOverallStatus(), nil
	}

	for _, client := range t.serverClients {
		client.mu.Lock()
		close(client.stopChan)
		_ = client.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "Server stopping"))
		_ = client.conn.Close()
		client.mu.Unlock()
	}
	t.serverClients = make(map[string]*internalServerClient)

	if t.serverHTTP != nil {
		_ = t.serverHTTP.Shutdown(context.Background())
		t.serverHTTP = nil
	}
	if t.serverListener != nil {
		_ = t.serverListener.Close()
		t.serverListener = nil
	}
	t.serverRunning = false

	t.appendLogLocked(LogMsg{
		Mode:      "server",
		Direction: DirSys,
		Type:      TypeMsgClose,
		Data:      "WebSocket 服务端已停止",
	})
	t.mu.Unlock()

	return t.getOverallStatus(), nil
}

// handleServerNewClient 处理服务端接入新客户端
func (t *Tool) handleServerNewClient(conn *websocket.Conn, r *http.Request) {
	remoteAddr := conn.RemoteAddr().String()
	clientID := fmt.Sprintf("ws_%d", time.Now().UnixNano()%1000000)

	client := &internalServerClient{
		id:          clientID,
		conn:        conn,
		remoteAddr:  remoteAddr,
		connectedAt: time.Now().Format("2006-01-02 15:04:05"),
		stopChan:    make(chan struct{}),
	}

	t.mu.Lock()
	t.serverClients[clientID] = client
	t.appendLogLocked(LogMsg{
		Mode:       "server",
		Direction:  DirSys,
		Type:       TypeMsgText,
		ClientID:   clientID,
		RemoteAddr: remoteAddr,
		Data:       fmt.Sprintf("客户端接入 [%s] 来自 %s", clientID, remoteAddr),
	})
	t.mu.Unlock()

	go t.serverClientReadPump(client)
}

// serverClientReadPump 服务端读取单个客户端数据的循环
func (t *Tool) serverClientReadPump(client *internalServerClient) {
	defer func() {
		t.mu.Lock()
		delete(t.serverClients, client.id)
		t.appendLogLocked(LogMsg{
			Mode:       "server",
			Direction:  DirSys,
			Type:       TypeMsgClose,
			ClientID:   client.id,
			RemoteAddr: client.remoteAddr,
			Data:       fmt.Sprintf("客户端离线 [%s] %s", client.id, client.remoteAddr),
		})
		t.mu.Unlock()

		client.mu.Lock()
		_ = client.conn.Close()
		client.mu.Unlock()
	}()

	client.conn.SetPingHandler(func(appData string) error {
		t.mu.Lock()
		t.appendLogLocked(LogMsg{
			Mode:       "server",
			Direction:  DirRX,
			Type:       TypeMsgPing,
			ClientID:   client.id,
			RemoteAddr: client.remoteAddr,
			Data:       appData,
			Length:     len(appData),
		})
		t.mu.Unlock()
		return client.conn.WriteControl(websocket.PongMessage, []byte(appData), time.Now().Add(5*time.Second))
	})

	for {
		select {
		case <-client.stopChan:
			return
		default:
		}

		msgType, message, err := client.conn.ReadMessage()
		if err != nil {
			return
		}

		t.mu.Lock()
		atomic.AddInt64(&client.rxBytes, int64(len(message)))
		atomic.AddInt64(&t.serverRxBytes, int64(len(message)))
		atomic.AddInt64(&t.serverRxCount, 1)

		var logData string
		var logType string
		isJSON := false

		if msgType == websocket.BinaryMessage {
			logType = TypeMsgBinary
			logData = strings.ToUpper(hex.EncodeToString(message))
		} else {
			logType = TypeMsgText
			logData = string(message)
			trimmed := strings.TrimSpace(logData)
			if (strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}")) ||
				(strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]")) {
				isJSON = json.Valid([]byte(trimmed))
			}
		}

		t.appendLogLocked(LogMsg{
			Mode:       "server",
			Direction:  DirRX,
			Type:       logType,
			ClientID:   client.id,
			RemoteAddr: client.remoteAddr,
			Data:       logData,
			Length:     len(message),
			IsJSON:     isJSON,
		})
		t.mu.Unlock()
	}
}

// sendServerData 服务端广播或单播数据
func (t *Tool) sendServerData(clientID string, data string, dataType string) (OverallStatus, error) {
	t.mu.RLock()
	running := t.serverRunning
	if !running {
		t.mu.RUnlock()
		return t.getOverallStatus(), fmt.Errorf("服务端尚未启动")
	}

	targets := make([]*internalServerClient, 0)
	if clientID == "" || strings.EqualFold(clientID, "all") {
		for _, c := range t.serverClients {
			targets = append(targets, c)
		}
	} else {
		if c, ok := t.serverClients[clientID]; ok {
			targets = append(targets, c)
		} else {
			t.mu.RUnlock()
			return t.getOverallStatus(), fmt.Errorf("未找到客户端 [%s]", clientID)
		}
	}
	t.mu.RUnlock()

	if len(targets) == 0 {
		return t.getOverallStatus(), fmt.Errorf("当前没有已连接的客户端")
	}

	var msgType int
	var payload []byte
	isHex := strings.EqualFold(dataType, "binary") || strings.EqualFold(dataType, "hex")

	if isHex {
		cleanHex := strings.ReplaceAll(data, " ", "")
		cleanHex = strings.ReplaceAll(cleanHex, "\n", "")
		cleanHex = strings.ReplaceAll(cleanHex, "\r", "")
		b, err := hex.DecodeString(cleanHex)
		if err != nil {
			return t.getOverallStatus(), fmt.Errorf("无效的十六进制数据: %w", err)
		}
		payload = b
		msgType = websocket.BinaryMessage
	} else {
		payload = []byte(data)
		msgType = websocket.TextMessage
	}

	sentCount := 0
	for _, target := range targets {
		target.mu.Lock()
		err := target.conn.WriteMessage(msgType, payload)
		target.mu.Unlock()
		if err == nil {
			sentCount++
			atomic.AddInt64(&target.txBytes, int64(len(payload)))
		}
	}

	if sentCount > 0 {
		t.mu.Lock()
		atomic.AddInt64(&t.serverTxBytes, int64(len(payload)*sentCount))
		atomic.AddInt64(&t.serverTxCount, int64(sentCount))

		isJSON := false
		if !isHex {
			trimmed := strings.TrimSpace(data)
			if (strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}")) ||
				(strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]")) {
				isJSON = json.Valid([]byte(trimmed))
			}
		}

		logType := TypeMsgText
		if isHex {
			logType = TypeMsgBinary
		}

		targetLabel := clientID
		if targetLabel == "" || strings.EqualFold(targetLabel, "all") {
			targetLabel = fmt.Sprintf("全部客户端 (%d个)", sentCount)
		}

		t.appendLogLocked(LogMsg{
			Mode:      "server",
			Direction: DirTX,
			Type:      logType,
			ClientID:  targetLabel,
			Data:      data,
			Length:    len(payload),
			IsJSON:    isJSON,
		})
		t.mu.Unlock()
	}

	return t.getOverallStatus(), nil
}

// kickServerClient 服务端主动断开指定客户端
func (t *Tool) kickServerClient(clientID string) (OverallStatus, error) {
	t.mu.Lock()
	client, ok := t.serverClients[clientID]
	if !ok {
		t.mu.Unlock()
		return t.getOverallStatus(), fmt.Errorf("客户端 [%s] 不存在或已断开", clientID)
	}
	delete(t.serverClients, clientID)
	t.mu.Unlock()

	client.mu.Lock()
	close(client.stopChan)
	_ = client.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "Kicked by server"))
	_ = client.conn.Close()
	client.mu.Unlock()

	t.mu.Lock()
	t.appendLogLocked(LogMsg{
		Mode:       "server",
		Direction:  DirSys,
		Type:       TypeMsgClose,
		ClientID:   clientID,
		RemoteAddr: client.remoteAddr,
		Data:       fmt.Sprintf("服务端已踢出客户端 [%s]", clientID),
	})
	t.mu.Unlock()

	return t.getOverallStatus(), nil
}
