// Package websocketdebugger: WebSocket 客户端生命周期、握手拨号、收发循环与心跳保活
package websocketdebugger

import (
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

// closeClientLocked 释放当前客户端连接与心跳通道（须持有 t.mu）。
func (t *Tool) closeClientLocked() {
	if t.clientStopChan != nil {
		close(t.clientStopChan)
		t.clientStopChan = nil
	}
	if t.clientConn != nil {
		_ = t.clientConn.Close()
		t.clientConn = nil
	}
	t.clientConnected = false
}

// connectClient 发起 WebSocket 客户端连接
func (t *Tool) connectClient(p Payload) (OverallStatus, error) {
	rawURL := strings.TrimSpace(p.URL)
	if rawURL == "" {
		return t.getOverallStatus(), fmt.Errorf("WebSocket 目标 URL 不能为空")
	}
	lowerURL := strings.ToLower(rawURL)
	if !strings.HasPrefix(lowerURL, "ws://") && !strings.HasPrefix(lowerURL, "wss://") {
		return t.getOverallStatus(), fmt.Errorf("URL 必须以 ws:// 或 wss:// 开头")
	}

	t.mu.Lock()
	t.closeClientLocked()
	t.clientManualClose = false
	t.clientLastConfig = p
	myConnectSeq := t.clientConnectSeq.Add(1)
	t.mu.Unlock()

	// 构造拨号器
	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: p.SkipTLS,
		},
		Subprotocols: p.Protocols,
	}

	// 构造 HTTP Header
	headers := make(http.Header)
	for k, v := range p.Headers {
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if k != "" {
			headers.Set(k, v)
		}
	}

	start := time.Now()
	conn, resp, err := dialer.Dial(rawURL, headers)
	cost := time.Since(start).Milliseconds()

	if err != nil {
		errDetail := err.Error()
		if resp != nil {
			errDetail = fmt.Sprintf("%s (HTTP %d %s)", errDetail, resp.StatusCode, resp.Status)
		}
		t.mu.Lock()
		t.clientLastError = errDetail
		t.appendLogLocked(LogMsg{
			Mode:      "client",
			Direction: DirSys,
			Type:      TypeMsgError,
			Data:      fmt.Sprintf("连接失败 [%s]: %s", rawURL, errDetail),
		})
		t.mu.Unlock()
		return t.getOverallStatus(), fmt.Errorf("连接失败: %s", errDetail)
	}

	stopChan := make(chan struct{})
	t.mu.Lock()
	// 若拨号阻塞期间用户主动断开或发起更新连接，立即销毁新建连接防止残留
	if t.clientConnectSeq.Load() != myConnectSeq || t.clientManualClose {
		t.mu.Unlock()
		_ = conn.Close()
		return t.getOverallStatus(), fmt.Errorf("连接已被取消")
	}
	t.closeClientLocked()
	t.clientConn = conn
	t.clientConnected = true
	t.clientTargetURL = rawURL
	t.clientLocalAddr = conn.LocalAddr().String()
	t.clientHandshakeLat = cost
	t.clientConnectedAt = time.Now().Format("2006-01-02 15:04:05")
	t.clientLastError = ""
	atomic.StoreInt64(&t.clientRxBytes, 0)
	atomic.StoreInt64(&t.clientTxBytes, 0)
	atomic.StoreInt64(&t.clientRxCount, 0)
	atomic.StoreInt64(&t.clientTxCount, 0)

	t.appendLogLocked(LogMsg{
		Mode:      "client",
		Direction: DirSys,
		Type:      TypeMsgText,
		Data:      fmt.Sprintf("已成功连接至 %s (耗时 %dms)", rawURL, cost),
	})

	t.clientStopChan = stopChan
	t.mu.Unlock()

	go t.clientReadPump(conn, stopChan)
	go t.clientHeartbeatPump(conn, stopChan, p)

	return t.getOverallStatus(), nil
}

// disconnectClient 断开 WebSocket 客户端
func (t *Tool) disconnectClient() (OverallStatus, error) {
	t.clientConnectSeq.Add(1)

	t.mu.Lock()
	t.clientManualClose = true
	conn := t.clientConn
	stopChan := t.clientStopChan
	hadActive := conn != nil || t.clientConnected
	t.clientStopChan = nil
	t.clientConn = nil
	t.clientConnected = false
	if stopChan != nil {
		close(stopChan)
	}
	if hadActive {
		t.appendLogLocked(LogMsg{
			Mode:      "client",
			Direction: DirSys,
			Type:      TypeMsgClose,
			Data:      "客户端连接已手动关闭",
		})
	}
	t.mu.Unlock()

	if conn != nil {
		t.clientWriteMu.Lock()
		_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "Client disconnected"), time.Now().Add(time.Second))
		t.clientWriteMu.Unlock()
		_ = conn.Close()
	}

	return t.getOverallStatus(), nil
}

// sendClientData 发送客户端数据
func (t *Tool) sendClientData(data string, dataType string, isPing bool) (OverallStatus, error) {
	t.mu.RLock()
	conn := t.clientConn
	connected := t.clientConnected
	t.mu.RUnlock()

	if !connected || conn == nil {
		return t.getOverallStatus(), fmt.Errorf("客户端未连接")
	}

	now := time.Now()
	if isPing {
		t.clientWriteMu.Lock()
		err := conn.WriteControl(websocket.PingMessage, []byte(data), now.Add(5*time.Second))
		t.clientWriteMu.Unlock()
		if err != nil {
			return t.getOverallStatus(), fmt.Errorf("发送 Ping 失败: %w", err)
		}
		atomic.AddInt64(&t.clientTxCount, 1)
		t.mu.Lock()
		t.appendLogLocked(LogMsg{
			Mode:      "client",
			Direction: DirTX,
			Type:      TypeMsgPing,
			Data:      data,
			Length:    len(data),
		})
		t.mu.Unlock()
		return t.getOverallStatus(), nil
	}

	var msgType int
	var payload []byte
	isHex := strings.EqualFold(dataType, "binary") || strings.EqualFold(dataType, "hex")

	if isHex {
		b, err := parseWSHexPayload(data)
		if err != nil {
			return t.getOverallStatus(), err
		}
		payload = b
		msgType = websocket.BinaryMessage
	} else {
		if data == "" {
			return t.getOverallStatus(), fmt.Errorf("发送内容不能为空")
		}
		payload = []byte(data)
		msgType = websocket.TextMessage
	}

	t.clientWriteMu.Lock()
	err := conn.WriteMessage(msgType, payload)
	t.clientWriteMu.Unlock()
	if err != nil {
		return t.getOverallStatus(), fmt.Errorf("发送失败: %w", err)
	}

	t.mu.Lock()
	atomic.AddInt64(&t.clientTxBytes, int64(len(payload)))
	atomic.AddInt64(&t.clientTxCount, 1)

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

	t.appendLogLocked(LogMsg{
		Mode:      "client",
		Direction: DirTX,
		Type:      logType,
		Data:      data,
		Length:    len(payload),
		IsJSON:    isJSON,
	})
	t.mu.Unlock()

	return t.getOverallStatus(), nil
}

// clientReadPump 客户端读取循环
func (t *Tool) clientReadPump(conn *websocket.Conn, stopChan chan struct{}) {
	defer func() {
		t.mu.Lock()
		// 只有当前活跃连接异常退出才触发自动重连；若已被手动断开或被新连接取代，
		// 不应再为旧连接启动重连协程（否则会误用新配置或重复建连）
		wasCurrent := t.clientConn == conn
		if wasCurrent {
			t.closeClientLocked()
		}
		manualClose := t.clientManualClose
		cfg := t.clientLastConfig
		t.mu.Unlock()

		if wasCurrent && !manualClose && cfg.AutoReconnect {
			go t.clientAutoReconnect(cfg)
		}
	}()

	conn.SetPingHandler(func(appData string) error {
		t.mu.Lock()
		t.appendLogLocked(LogMsg{
			Mode:      "client",
			Direction: DirRX,
			Type:      TypeMsgPing,
			Data:      appData,
			Length:    len(appData),
		})
		t.mu.Unlock()
		t.clientWriteMu.Lock()
		err := conn.WriteControl(websocket.PongMessage, []byte(appData), time.Now().Add(5*time.Second))
		t.clientWriteMu.Unlock()
		return err
	})

	conn.SetPongHandler(func(appData string) error {
		t.mu.Lock()
		t.appendLogLocked(LogMsg{
			Mode:      "client",
			Direction: DirRX,
			Type:      TypeMsgPong,
			Data:      appData,
			Length:    len(appData),
		})
		t.mu.Unlock()
		return nil
	})

	for {
		select {
		case <-stopChan:
			return
		default:
		}

		msgType, message, err := conn.ReadMessage()
		if err != nil {
			t.mu.Lock()
			if !t.clientManualClose {
				t.clientLastError = err.Error()
				t.appendLogLocked(LogMsg{
					Mode:      "client",
					Direction: DirSys,
					Type:      TypeMsgClose,
					Data:      fmt.Sprintf("连接已断开: %v", err),
				})
			}
			t.mu.Unlock()
			return
		}

		t.mu.Lock()
		atomic.AddInt64(&t.clientRxBytes, int64(len(message)))
		atomic.AddInt64(&t.clientRxCount, 1)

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
			Mode:      "client",
			Direction: DirRX,
			Type:      logType,
			Data:      logData,
			Length:    len(message),
			IsJSON:    isJSON,
		})
		t.mu.Unlock()
	}
}

// clientHeartbeatPump 心跳定时发送任务
func (t *Tool) clientHeartbeatPump(conn *websocket.Conn, stopChan chan struct{}, cfg Payload) {
	if cfg.HeartbeatType == "none" || cfg.HeartbeatInterval <= 0 {
		return
	}
	interval := time.Duration(cfg.HeartbeatInterval) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-stopChan:
			return
		case <-ticker.C:
			t.mu.RLock()
			isConnected := t.clientConnected && t.clientConn == conn
			t.mu.RUnlock()
			if !isConnected {
				return
			}

			if cfg.HeartbeatType == "ping" {
				t.clientWriteMu.Lock()
				err := conn.WriteControl(websocket.PingMessage, []byte("ping"), time.Now().Add(5*time.Second))
				t.clientWriteMu.Unlock()
				if err != nil {
					return
				}
				atomic.AddInt64(&t.clientTxCount, 1)
				t.mu.Lock()
				t.appendLogLocked(LogMsg{
					Mode:      "client",
					Direction: DirTX,
					Type:      TypeMsgPing,
					Data:      "ping",
					Length:    4,
				})
				t.mu.Unlock()
			} else if cfg.HeartbeatType == "text" && cfg.HeartbeatText != "" {
				t.clientWriteMu.Lock()
				err := conn.WriteMessage(websocket.TextMessage, []byte(cfg.HeartbeatText))
				t.clientWriteMu.Unlock()
				if err != nil {
					return
				}
				atomic.AddInt64(&t.clientTxBytes, int64(len(cfg.HeartbeatText)))
				atomic.AddInt64(&t.clientTxCount, 1)
				t.mu.Lock()
				t.appendLogLocked(LogMsg{
					Mode:      "client",
					Direction: DirTX,
					Type:      TypeMsgText,
					Data:      cfg.HeartbeatText,
					Length:    len(cfg.HeartbeatText),
				})
				t.mu.Unlock()
			}
		}
	}
}

// clientAutoReconnect 异常断开自动重连
func (t *Tool) clientAutoReconnect(cfg Payload) {
	mySeq := t.clientConnectSeq.Load()
	delays := []time.Duration{1 * time.Second, 2 * time.Second, 3 * time.Second, 5 * time.Second, 5 * time.Second}
	for i, delay := range delays {
		t.mu.RLock()
		manual := t.clientManualClose
		connected := t.clientConnected
		t.mu.RUnlock()

		if manual || connected || t.clientConnectSeq.Load() != mySeq {
			return
		}

		time.Sleep(delay)

		t.mu.RLock()
		manual = t.clientManualClose
		connected = t.clientConnected
		t.mu.RUnlock()
		if manual || connected || t.clientConnectSeq.Load() != mySeq {
			return
		}

		t.mu.Lock()
		t.appendLogLocked(LogMsg{
			Mode:      "client",
			Direction: DirSys,
			Type:      TypeMsgText,
			Data:      fmt.Sprintf("尝试第 %d/5 次自动重连...", i+1),
		})
		t.mu.Unlock()

		if _, err := t.connectClient(cfg); err == nil {
			return
		}
		mySeq = t.clientConnectSeq.Load()
	}

	t.mu.RLock()
	manual := t.clientManualClose
	t.mu.RUnlock()
	if manual {
		return
	}

	t.mu.Lock()
	t.appendLogLocked(LogMsg{
		Mode:      "client",
		Direction: DirSys,
		Type:      TypeMsgError,
		Data:      "自动重连超过最大尝试次数，停止重连",
	})
	t.mu.Unlock()
}
