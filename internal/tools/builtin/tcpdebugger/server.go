// Package tcpdebugger: TCP 服务端模式网络监听、多客户端会话管理、数据单发广播与断开剔除
package tcpdebugger

import (
	"errors"
	"fmt"
	"net"
	"sync/atomic"
	"time"
)

// startServer 启动 TCP 监听服务
func (t *Tool) startServer(host string, port int) (OverallStatus, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.serverRunning {
		t.stopServerLocked()
	}

	if host == "" {
		host = "0.0.0.0"
	}
	if port <= 0 || port > 65535 {
		port = 9000
	}

	bindAddr := fmt.Sprintf("%s:%d", host, port)

	// 若监听 0.0.0.0，预先检测 127.0.0.1:port 是否已被其它进程独占绑定。
	// Windows 机制允许通配 0.0.0.0 与具体 IP (127.0.0.1) 重叠绑定，但具体 IP 会优先抢占全部回环流量，
	// 导致用户本地客户端连接被第三方进程劫持拦截，调试服务端收不到任何请求。
	if host == "0.0.0.0" || host == "" {
		testL, testErr := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if testErr != nil {
			conflictMsg := fmt.Sprintf("端口冲突: 本地 127.0.0.1:%d 已被系统其它进程占用！本地客户端连接将被该进程抢占拦截，请更换端口（如 9000、8888）后再试", port)
			t.addLogLocked("sys", bindAddr, "server", "text", conflictMsg, nil)
			return t.getOverallStatusLocked(), errors.New(conflictMsg)
		}
		_ = testL.Close()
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
		clientID := fmt.Sprintf("client_%d", time.Now().UnixNano())

		clientObj := &internalClient{
			id:         clientID,
			remoteAddr: remoteAddr,
			connTime:   time.Now(),
			conn:       conn,
		}

		t.mu.Lock()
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
			delete(t.serverClients, c.id)
			t.addLogLocked("sys", c.remoteAddr, "server", "text", fmt.Sprintf("客户端断开连接: %s", c.remoteAddr), nil)
			t.mu.Unlock()
			_ = c.conn.Close()
			return
		}

		if n > 0 {
			data := make([]byte, n)
			copy(data, buf[:n])

			atomic.AddInt64(&c.rxBytes, int64(n))

			t.mu.Lock()
			t.serverRxBytes += int64(n)
			t.addLogLocked("rx", c.remoteAddr, "server", "hex/text", string(data), data)
			t.mu.Unlock()
		}
	}
}

func (t *Tool) stopServer() (OverallStatus, error) {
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
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.serverRunning {
		return t.getOverallStatusLocked(), fmt.Errorf("服务端未启动")
	}

	if len(t.serverClients) == 0 {
		return t.getOverallStatusLocked(), fmt.Errorf("当前没有已连接的客户端")
	}

	bytesToSend, err := prepareBytes(raw, dataType, appendCRLF)
	if err != nil {
		return t.getOverallStatusLocked(), err
	}

	if targetClientID == "" || targetClientID == "all" {
		// 广播给所有连入的客户端
		sentCount := 0
		for _, c := range t.serverClients {
			n, writeErr := c.conn.Write(bytesToSend)
			if writeErr == nil {
				atomic.AddInt64(&c.txBytes, int64(n))
				t.serverTxBytes += int64(n)
				sentCount++
			}
		}
		t.addLogLocked("tx", fmt.Sprintf("广播 (%d个客户端)", sentCount), "server", dataType, string(bytesToSend), bytesToSend)
	} else {
		// 单发给特定客户端
		c, ok := t.serverClients[targetClientID]
		if !ok {
			return t.getOverallStatusLocked(), fmt.Errorf("指定客户端 %s 已离线", targetClientID)
		}
		n, writeErr := c.conn.Write(bytesToSend)
		if writeErr != nil {
			_ = c.conn.Close()
			delete(t.serverClients, c.id)
			return t.getOverallStatusLocked(), fmt.Errorf("向客户端 %s 发送数据失败: %w", c.remoteAddr, writeErr)
		}
		atomic.AddInt64(&c.txBytes, int64(n))
		t.serverTxBytes += int64(n)
		t.addLogLocked("tx", c.remoteAddr, "server", dataType, string(bytesToSend), bytesToSend)
	}

	return t.getOverallStatusLocked(), nil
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
