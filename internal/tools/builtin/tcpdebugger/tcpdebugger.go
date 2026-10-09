// Package tcpdebugger 提供「TCP 调试工具」内置模块：
//
//   - 支持 TCP Client（客户端）：连接指定远程主机与端口、实时收发数据、HEX/ASCII 格式切换、定时循环发送
//   - 支持 TCP Server（服务端）：监听本地端口、多客户端并发连接管理、指定客户端单发/全员广播发送、断开指定连接
//   - 支持十六进制 HEX 与 UTF-8 字符串互转发送与接收高亮解析
//   - 支持收发数据统计（包计数、字节计数）与全流程访问日志记录
package tcpdebugger

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"toolbox/internal/tools"
)

const ToolID = "tcp-debugger"

// Action 常量定义
const (
	ActionStatus           = "status"
	ActionClientConnect    = "client-connect"
	ActionClientDisconnect = "client-disconnect"
	ActionClientSend       = "client-send"
	ActionServerStart      = "server-start"
	ActionServerStop       = "server-stop"
	ActionServerSend       = "server-send"
	ActionServerKick       = "server-kick"
	ActionClearLogs        = "clear-logs"
)

// LogMsg 存储单条收发日志
type LogMsg struct {
	ID        int64  `json:"id"`
	Time      string `json:"time"`
	Direction string `json:"direction"` // "rx" (接收) 或 "tx" (发送) 或 "sys" (系统提示)
	Remote    string `json:"remote"`    // 对端地址
	Mode      string `json:"mode"`      // "client" 或 "server"
	Format    string `json:"format"`    // "text" 或 "hex"
	Text      string `json:"text"`      // 文本形式
	Hex       string `json:"hex"`       // 16进制形式
	Size      int    `json:"size"`      // 字节数
}

// ClientInfo 服务端视角下的连入客户端元信息
type ClientInfo struct {
	ID         string `json:"id"`
	RemoteAddr string `json:"remoteAddr"`
	ConnTime   string `json:"connTime"`
	RxBytes    int64  `json:"rxBytes"`
	TxBytes    int64  `json:"txBytes"`
}

// ClientStatus 客户端状态
type ClientStatus struct {
	Connected  bool   `json:"connected"`
	TargetAddr string `json:"targetAddr"`
	LocalAddr  string `json:"localAddr"`
	RxBytes    int64  `json:"rxBytes"`
	TxBytes    int64  `json:"txBytes"`
}

// ServerStatus 服务端状态
type ServerStatus struct {
	Running   bool         `json:"running"`
	LocalAddr string       `json:"localAddr"`
	Clients   []ClientInfo `json:"clients"`
	RxBytes   int64        `json:"rxBytes"`
	TxBytes   int64        `json:"txBytes"`
}

// OverallStatus 返回给前端的整体汇总状态
type OverallStatus struct {
	Client ClientStatus `json:"client"`
	Server ServerStatus `json:"server"`
	Logs   []LogMsg     `json:"logs"`
}

// Payload 前端入参
type Payload struct {
	Action     string `json:"action"`
	Host       string `json:"host"`       // 客户端目标 Host
	Port       int    `json:"port"`       // 端口
	Data       string `json:"data"`       // 发送的数据内容
	DataType   string `json:"dataType"`   // "text" 或 "hex"
	AppendCRLF bool   `json:"appendCrlf"` // 是否追加 \r\n
	ClientID   string `json:"clientId"`   // 服务端发送的目标客户端 ID ("all" 表示全员)
}

// internalClient 代表服务端维护的一个连入客户端连接
type internalClient struct {
	id         string
	remoteAddr string
	connTime   time.Time
	conn       net.Conn
	rxBytes    int64
	txBytes    int64
}

// Tool 实现 tools.Tool 接口
type Tool struct {
	mu sync.RWMutex

	// 客户端相关
	clientConn       net.Conn
	clientConnected  bool
	clientTargetAddr string
	clientLocalAddr  string
	clientRxBytes    int64
	clientTxBytes    int64

	// 服务端相关
	serverListener net.Listener
	serverRunning  bool
	serverAddr     string
	serverClients  map[string]*internalClient
	serverRxBytes  int64
	serverTxBytes  int64

	// 日志相关
	logIDCounter int64
	logs         []LogMsg
	maxLogs      int
}

func New() *Tool {
	return &Tool{
		serverClients: make(map[string]*internalClient),
		logs:          make([]LogMsg, 0),
		maxLogs:       300,
	}
}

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
		Icon:     "terminal",
		Order:    12,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		Degraded: "支持本地与远程 TCP Socket 通信调试",
	}
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	switch p.Action {
	case ActionStatus:
		return t.getOverallStatus(), nil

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
		t.logs = make([]LogMsg, 0)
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
		Connected:  t.clientConnected,
		TargetAddr: t.clientTargetAddr,
		LocalAddr:  t.clientLocalAddr,
		RxBytes:    t.clientRxBytes,
		TxBytes:    t.clientTxBytes,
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

	serverStat := ServerStatus{
		Running:   t.serverRunning,
		LocalAddr: t.serverAddr,
		Clients:   clientInfos,
		RxBytes:   t.serverRxBytes,
		TxBytes:   t.serverTxBytes,
	}

	logsCopy := make([]LogMsg, len(t.logs))
	copy(logsCopy, t.logs)

	return OverallStatus{
		Client: clientStat,
		Server: serverStat,
		Logs:   logsCopy,
	}
}

// connectClient 连接远程 TCP 服务端
func (t *Tool) connectClient(host string, port int) (OverallStatus, error) {
	t.mu.Lock()
	if t.clientConnected {
		t.disconnectClientLocked()
	}
	t.mu.Unlock()

	if host == "" {
		host = "127.0.0.1"
	}
	if port <= 0 || port > 65535 {
		port = 8080
	}
	addr := fmt.Sprintf("%s:%d", host, port)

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
	t.clientConn = conn
	t.clientConnected = true
	t.clientTargetAddr = addr
	t.clientLocalAddr = conn.LocalAddr().String()

	t.addLogLocked("sys", addr, "client", "text", fmt.Sprintf("已成功建立 TCP 连接 -> %s (本地: %s)", addr, t.clientLocalAddr), nil)
	res := t.getOverallStatusLocked()
	t.mu.Unlock()

	// 开启异步后台读取循环
	go t.clientReadLoop(conn, addr)

	return res, nil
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

			t.mu.Lock()
			t.clientRxBytes += int64(n)
			t.addLogLocked("rx", addr, "client", "hex/text", string(data), data)
			t.mu.Unlock()
		}
	}
}

func (t *Tool) disconnectClient() (OverallStatus, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.disconnectClientLocked()
	return t.getOverallStatusLocked(), nil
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
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.clientConnected || t.clientConn == nil {
		return t.getOverallStatusLocked(), fmt.Errorf("客户端未连接")
	}

	bytesToSend, err := prepareBytes(raw, dataType, appendCRLF)
	if err != nil {
		return t.getOverallStatusLocked(), err
	}

	n, err := t.clientConn.Write(bytesToSend)
	if err != nil {
		t.disconnectClientLocked()
		return t.getOverallStatusLocked(), fmt.Errorf("数据发送失败: %w", err)
	}

	t.clientTxBytes += int64(n)
	t.addLogLocked("tx", t.clientTargetAddr, "client", dataType, string(bytesToSend), bytesToSend)

	return t.getOverallStatusLocked(), nil
}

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
	defer t.mu.Unlock()
	t.stopServerLocked()
	return t.getOverallStatusLocked(), nil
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
	defer t.mu.Unlock()

	c, ok := t.serverClients[targetClientID]
	if ok {
		_ = c.conn.Close()
		delete(t.serverClients, targetClientID)
		t.addLogLocked("sys", c.remoteAddr, "server", "text", fmt.Sprintf("管理员剔除了客户端: %s", c.remoteAddr), nil)
	}

	return t.getOverallStatusLocked(), nil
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

	t.logs = append(t.logs, entry)
	if len(t.logs) > t.maxLogs {
		t.logs = t.logs[len(t.logs)-t.maxLogs:]
	}
}

// prepareBytes 工具解析入参为字节流
func prepareBytes(raw string, dataType string, appendCRLF bool) ([]byte, error) {
	var b []byte
	var err error

	if dataType == "hex" {
		// 转换 HEX 字符串（自动过滤空格与换行，例如 "48 65 6C 6C 6F"）
		cleanHex := strings.ReplaceAll(raw, " ", "")
		cleanHex = strings.ReplaceAll(cleanHex, "\n", "")
		cleanHex = strings.ReplaceAll(cleanHex, "\r", "")
		cleanHex = strings.ReplaceAll(cleanHex, "\t", "")
		cleanHex = strings.ReplaceAll(cleanHex, "0x", "")
		cleanHex = strings.ReplaceAll(cleanHex, "0X", "")

		if len(cleanHex)%2 != 0 {
			return nil, fmt.Errorf("HEX 字符串长度必须为偶数（当前有效字符数: %d）", len(cleanHex))
		}
		b, err = hex.DecodeString(cleanHex)
		if err != nil {
			return nil, fmt.Errorf("非法 HEX 格式: %w", err)
		}
	} else {
		// 普通文本 UTF-8
		b = []byte(raw)
	}

	if appendCRLF {
		b = append(b, []byte("\r\n")...)
	}

	return b, nil
}

// formatHex 格式化字节为美化的 HEX 空格分隔形式 (例: "48 65 6C 6C 6F")
func formatHex(buf []byte) string {
	var builder strings.Builder
	for i, b := range buf {
		if i > 0 {
			builder.WriteString(" ")
		}
		builder.WriteString(fmt.Sprintf("%02X", b))
	}
	return builder.String()
}

// Ensure unused import checks
var _ io.Reader
