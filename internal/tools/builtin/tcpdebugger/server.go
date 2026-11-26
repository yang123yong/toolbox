// Package tcpdebugger: TCP 服务端模式网络监听、多客户端会话管理、数据单发广播与断开剔除
package tcpdebugger

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// startServer 启动 TCP 监听服务
func (t *Tool) startServer(host string, port int) (OverallStatus, error) {
	t.serverLifecycleMu.Lock()
	defer t.serverLifecycleMu.Unlock()

	host = strings.TrimSpace(host)
	if host == "" {
		host = "0.0.0.0"
	}
	if port <= 0 || port > 65535 {
		return t.getOverallStatus(), fmt.Errorf("无效监听端口号 %d（有效范围 1-65535）", port)
	}

	bindAddr := net.JoinHostPort(host, strconv.Itoa(port))

	// 若监听 0.0.0.0，预先检测 127.0.0.1:port 是否已被其它进程独占绑定（放在锁外探测）
	if host == "0.0.0.0" {
		testL, testErr := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
		if testErr != nil {
			conflictMsg := fmt.Sprintf("端口冲突: 本地 127.0.0.1:%d 已被系统其它进程占用！本地客户端连接将被该进程抢占拦截，请更换端口（如 9000、8888）后再试", port)
			t.mu.Lock()
			t.addLogLocked("sys", bindAddr, "server", "text", conflictMsg, nil)
			res := t.getOverallStatusLocked()
			t.mu.Unlock()
			return res, errors.New(conflictMsg)
		}
		_ = testL.Close()
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.serverRunning {
		t.stopServerLocked()
	}

	listener, err := net.Listen("tcp", bindAddr)
	if err != nil {
		t.addLogLocked("sys", bindAddr, "server", "text", fmt.Sprintf("启动 TCP 监听失败 [%s]: %v", bindAddr, err), nil)
		return t.getOverallStatusLocked(), fmt.Errorf("绑定地址 %s 失败: %w", bindAddr, err)
	}

	t.serverListener = listener
	t.serverRunning = true
	t.serverHost = host
	t.serverPort = port
	if tcpAddr, ok := listener.Addr().(*net.TCPAddr); ok && tcpAddr.Port > 0 {
		t.serverPort = tcpAddr.Port
	}
	t.serverAddr = listener.Addr().String()
	t.serverClients = make(map[string]*internalClient)

	t.addLogLocked("sys", t.serverAddr, "server", "text", fmt.Sprintf("TCP 服务端已开启监听 -> %s", t.serverAddr), nil)

	go t.serverAcceptLoop(listener)

	return t.getOverallStatusLocked(), nil
}

func (t *Tool) serverAcceptLoop(listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			t.mu.Lock()
			if t.serverListener == listener {
				t.serverRunning = false
				t.serverListener = nil
				t.addLogLocked("sys", t.serverAddr, "server", "text", "TCP 监听服务已关闭", nil)
			}
			t.mu.Unlock()
			return
		}

		remoteAddr := conn.RemoteAddr().String()
		seq := atomic.AddInt64(&t.serverClientSeq, 1)
		clientID := fmt.Sprintf("client_%d", seq)

		clientObj := &internalClient{
			id:         clientID,
			remoteAddr: remoteAddr,
			connTime:   time.Now(),
			conn:       conn,
		}

		t.mu.Lock()
		if t.serverListener != listener {
			t.mu.Unlock()
			_ = conn.Close()
			return
		}
		t.serverClients[clientID] = clientObj
		t.addLogLocked("sys", remoteAddr, "server", "text", fmt.Sprintf("新客户端已连入: %s (ID: %s)", remoteAddr, clientID), nil)
		t.mu.Unlock()

		go t.serverClientReadLoop(clientObj)
	}
}

func (t *Tool) serverClientReadLoop(c *internalClient) {
	buf := make([]byte, 8192)
	for {
		n, err := c.conn.Read(buf)
		if err != nil {
			t.mu.Lock()
			if existing, ok := t.serverClients[c.id]; ok && existing == c {
				delete(t.serverClients, c.id)
				t.addLogLocked("sys", c.remoteAddr, "server", "text", fmt.Sprintf("客户端断开连接: %s", c.remoteAddr), nil)
			}
			t.mu.Unlock()
			_ = c.conn.Close()
			return
		}

		if n > 0 {
			data := make([]byte, n)
			copy(data, buf[:n])

			atomic.AddInt64(&c.rxBytes, int64(n))
			atomic.AddInt64(&t.serverRxBytes, int64(n))

			t.mu.Lock()
			t.addLogLocked("rx", c.remoteAddr, "server", "hex/text", string(data), data)
			t.mu.Unlock()
		}
	}
}

func (t *Tool) stopServer() (OverallStatus, error) {
	t.serverLifecycleMu.Lock()
	defer t.serverLifecycleMu.Unlock()

	t.mu.Lock()
	t.stopServerLocked()
	t.mu.Unlock()

	// 稍微等待 20ms，让所有被关闭的客户端读取协程检测到 EOF 并更新自身状态
	time.Sleep(20 * time.Millisecond)

	return t.getOverallStatus(), nil
}

func (t *Tool) stopServerLocked() {
	if t.serverListener != nil {
		_ = t.serverListener.Close()
		t.serverListener = nil
	}

	for _, c := range t.serverClients {
		_ = c.conn.Close()
	}
	t.serverClients = make(map[string]*internalClient)

	if t.serverRunning {
		t.serverRunning = false
		t.addLogLocked("sys", t.serverAddr, "server", "text", "TCP 服务端已停止运行", nil)
	}
}

// sendServerData 服务端向指定客户端或全员广播数据
func (t *Tool) sendServerData(targetClientID string, raw string, dataType string, appendCRLF bool) (OverallStatus, error) {
	bytesToSend, err := prepareBytes(raw, dataType, appendCRLF)
	if err != nil {
		return t.getOverallStatus(), err
	}

	t.mu.RLock()
	if !t.serverRunning {
		t.mu.RUnlock()
		return t.getOverallStatus(), fmt.Errorf("服务端未启动")
	}
	if len(t.serverClients) == 0 {
		t.mu.RUnlock()
		return t.getOverallStatus(), fmt.Errorf("当前没有已连接的客户端")
	}

	isBroadcast := targetClientID == "" || targetClientID == "all"
	var targets []*internalClient
	if isBroadcast {
		targets = make([]*internalClient, 0, len(t.serverClients))
		for _, c := range t.serverClients {
			targets = append(targets, c)
		}
	} else {
		c, ok := t.serverClients[targetClientID]
		if !ok {
			t.mu.RUnlock()
			return t.getOverallStatus(), fmt.Errorf("指定客户端 %s 已离线", targetClientID)
		}
		targets = []*internalClient{c}
	}
	t.mu.RUnlock()

	// 锁外执行网络写入，防止慢客户端阻塞其它请求与状态同步
	sentCount := 0
	var totalWritten int64
	var failed []*internalClient
	var singleWriteErr error

	for _, c := range targets {
		n, writeErr := c.conn.Write(bytesToSend)
		if writeErr != nil {
			failed = append(failed, c)
			singleWriteErr = writeErr
			continue
		}
		atomic.AddInt64(&c.txBytes, int64(n))
		totalWritten += int64(n)
		sentCount++
	}

	if totalWritten > 0 {
		atomic.AddInt64(&t.serverTxBytes, totalWritten)
	}

	t.mu.Lock()
	for _, fc := range failed {
		if existing, ok := t.serverClients[fc.id]; ok && existing == fc {
			_ = fc.conn.Close()
			delete(t.serverClients, fc.id)
			t.addLogLocked("sys", fc.remoteAddr, "server", "text", fmt.Sprintf("写入失败并移除断开客户端: %s", fc.remoteAddr), nil)
		}
	}
	if sentCount > 0 {
		remoteLabel := targets[0].remoteAddr
		if isBroadcast {
			remoteLabel = fmt.Sprintf("广播 (%d个客户端)", sentCount)
		}
		t.addLogLocked("tx", remoteLabel, "server", dataType, string(bytesToSend), bytesToSend)
	}
	res := t.getOverallStatusLocked()
	t.mu.Unlock()

	if !isBroadcast && sentCount == 0 {
		return res, fmt.Errorf("向客户端 %s 发送数据失败: %w", targets[0].remoteAddr, singleWriteErr)
	}
	if isBroadcast && sentCount == 0 && len(failed) > 0 {
		return res, fmt.Errorf("广播失败，全部目标客户端均已断开: %w", singleWriteErr)
	}

	return res, nil
}

// kickServerClient 强行剔除特定客户端
func (t *Tool) kickServerClient(targetClientID string) (OverallStatus, error) {
	t.mu.Lock()
	c, ok := t.serverClients[targetClientID]
	if ok {
		_ = c.conn.Close()
		delete(t.serverClients, targetClientID)
		t.addLogLocked("sys", c.remoteAddr, "server", "text", fmt.Sprintf("管理员剔除了客户端: %s", c.remoteAddr), nil)
	}
	t.mu.Unlock()

	// 稍微等待 15ms 让对端完成感知
	time.Sleep(15 * time.Millisecond)

	return t.getOverallStatus(), nil
}
