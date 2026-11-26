// Package tcpdebugger: TCP 客户端模式网络连接、后台异步读取、断开与数据发送
package tcpdebugger

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// connectClient 连接远程 TCP 服务端
func (t *Tool) connectClient(host string, port int) (OverallStatus, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		host = "127.0.0.1"
	}
	if port <= 0 || port > 65535 {
		return t.getOverallStatus(), fmt.Errorf("无效端口号 %d（有效范围 1-65535）", port)
	}
	addr := net.JoinHostPort(host, strconv.Itoa(port))

	t.mu.Lock()
	if t.clientConnected || t.clientConn != nil {
		t.disconnectClientLocked()
	}
	myConnectSeq := t.clientConnectSeq.Add(1)
	t.mu.Unlock()

	// 拨号操作放在锁外执行，绝不阻塞后台并发与状态轮询
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.mu.Lock()
		t.addLogLocked("sys", addr, "client", "text", fmt.Sprintf("连接失败 [%s]: %v", addr, err), nil)
		res := t.getOverallStatusLocked()
		t.mu.Unlock()
		return res, fmt.Errorf("连接 %s 失败: %w", addr, err)
	}

	t.mu.Lock()
	if t.clientConnectSeq.Load() != myConnectSeq {
		t.mu.Unlock()
		_ = conn.Close()
		return t.getOverallStatus(), fmt.Errorf("连接已被取消")
	}
	if t.clientConnected || t.clientConn != nil {
		t.disconnectClientLocked()
	}
	t.clientConn = conn
	t.clientConnected = true
	t.clientHost = host
	t.clientPort = port
	t.clientTargetAddr = addr
	t.clientLocalAddr = conn.LocalAddr().String()
	t.addLogLocked("sys", addr, "client", "text", fmt.Sprintf("已成功建立 TCP 连接 -> %s (本地: %s)", addr, t.clientLocalAddr), nil)
	t.mu.Unlock()

	// 开启异步后台读取循环
	go t.clientReadLoop(conn, addr)

	// 稍微等待 25ms，若对端是本地服务，让服务端的 Accept 协程完成握手入表，返回时直接呈现最新双向状态
	time.Sleep(25 * time.Millisecond)

	return t.getOverallStatus(), nil
}

func (t *Tool) clientReadLoop(conn net.Conn, addr string) {
	buf := make([]byte, 8192)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			t.mu.Lock()
			if t.clientConn == conn {
				t.clientConnected = false
				t.clientConn = nil
				t.addLogLocked("sys", addr, "client", "text", fmt.Sprintf("TCP 连接中断: %s (%v)", addr, err), nil)
			}
			t.mu.Unlock()
			return
		}

		if n > 0 {
			data := make([]byte, n)
			copy(data, buf[:n])

			atomic.AddInt64(&t.clientRxBytes, int64(n))

			t.mu.Lock()
			t.addLogLocked("rx", addr, "client", "hex/text", string(data), data)
			t.mu.Unlock()
		}
	}
}

func (t *Tool) disconnectClient() (OverallStatus, error) {
	t.clientConnectSeq.Add(1)
	t.mu.Lock()
	t.disconnectClientLocked()
	t.mu.Unlock()

	// 稍微等待 20ms，让对端读取协程收到 EOF 并执行退出注销
	time.Sleep(20 * time.Millisecond)

	return t.getOverallStatus(), nil
}

func (t *Tool) disconnectClientLocked() {
	if t.clientConn != nil {
		_ = t.clientConn.Close()
		t.clientConn = nil
	}
	if t.clientConnected {
		t.clientConnected = false
		t.addLogLocked("sys", t.clientTargetAddr, "client", "text", fmt.Sprintf("客户端主动断开连接: %s", t.clientTargetAddr), nil)
	}
}

// sendClientData 客户端模式发送数据
func (t *Tool) sendClientData(raw string, dataType string, appendCRLF bool) (OverallStatus, error) {
	bytesToSend, err := prepareBytes(raw, dataType, appendCRLF)
	if err != nil {
		return t.getOverallStatus(), err
	}

	t.mu.RLock()
	connected := t.clientConnected
	conn := t.clientConn
	targetAddr := t.clientTargetAddr
	t.mu.RUnlock()

	if !connected || conn == nil {
		return t.getOverallStatus(), fmt.Errorf("客户端未连接")
	}

	n, writeErr := conn.Write(bytesToSend)
	if writeErr != nil {
		t.mu.Lock()
		if t.clientConn == conn {
			t.disconnectClientLocked()
		}
		res := t.getOverallStatusLocked()
		t.mu.Unlock()
		return res, fmt.Errorf("数据发送失败: %w", writeErr)
	}

	atomic.AddInt64(&t.clientTxBytes, int64(n))

	t.mu.Lock()
	t.addLogLocked("tx", targetAddr, "client", dataType, string(bytesToSend), bytesToSend)
	res := t.getOverallStatusLocked()
	t.mu.Unlock()

	return res, nil
}
