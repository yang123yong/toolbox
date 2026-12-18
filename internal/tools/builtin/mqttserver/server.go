package mqttserver

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sort"
	"strconv"
	"strings"
	"time"

	mqtt "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/listeners"
	"github.com/mochi-mqtt/server/v2/packets"
)

func validateAndNormalizeConfig(cfg Config) (Config, string, string, error) {
	cfg.Host = strings.TrimSpace(cfg.Host)
	if cfg.Host == "" {
		cfg.Host = "0.0.0.0"
	}
	if cfg.Port == 0 {
		cfg.Port = 1883
	} else if cfg.Port < 1 || cfg.Port > 65535 {
		return cfg, "", "", fmt.Errorf("无效的 TCP 端口号 %d（有效范围 1-65535）", cfg.Port)
	}

	var wsAddr string
	if cfg.EnableWs {
		if cfg.WsPort == 0 {
			cfg.WsPort = 8083
		} else if cfg.WsPort < 1 || cfg.WsPort > 65535 {
			return cfg, "", "", fmt.Errorf("无效的 WebSocket 端口号 %d（有效范围 1-65535）", cfg.WsPort)
		}
		if cfg.WsPort == cfg.Port {
			return cfg, "", "", fmt.Errorf("WebSocket 端口 (%d) 不能与 TCP 端口 (%d) 相同", cfg.WsPort, cfg.Port)
		}
		wsAddr = net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.WsPort))
	}

	if !cfg.AllowAnonymous && strings.TrimSpace(cfg.AuthUser) == "" {
		return cfg, "", "", errors.New("关闭匿名访问时，认证用户名不能为空")
	}

	tcpAddr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	return cfg, tcpAddr, wsAddr, nil
}

// startServer 启动 MQTT 服务端（通过 lifecycleMu 串行化启停，失败时回滚已绑定监听）
func (t *Tool) startServer(rawCfg Config) error {
	t.lifecycleMu.Lock()
	defer t.lifecycleMu.Unlock()

	cfg, tcpAddr, wsAddr, err := validateAndNormalizeConfig(rawCfg)
	if err != nil {
		return err
	}

	t.mu.RLock()
	alreadyRunning := t.running
	t.mu.RUnlock()
	if alreadyRunning {
		return errors.New("MQTT 服务端已处于运行状态")
	}

	// 0. 启动前在锁外做端口占用预检
	if ln, err := net.Listen("tcp", tcpAddr); err != nil {
		return fmt.Errorf("TCP 监听端口 %d 已被占用或无权限监听: %w", cfg.Port, err)
	} else {
		_ = ln.Close()
	}
	if cfg.EnableWs {
		if ln, err := net.Listen("tcp", wsAddr); err != nil {
			return fmt.Errorf("WebSocket 端口 %d 已被占用 (如后台 EMQX/WSL 等服务)，请更换其他端口 (如 8085 或 18084): %w", cfg.WsPort, err)
		} else {
			_ = ln.Close()
		}
	}

	// 1. 初始化 Broker 实例（开启 InlineClient 供服务端主动发布，静音默认日志）
	server := mqtt.New(&mqtt.Options{
		InlineClient: true,
		Logger:       slog.New(slog.NewTextHandler(io.Discard, nil)),
	})

	// 2. 挂载自定义事件与鉴权 Hook
	hook := newServerHook(t)
	if err := server.AddHook(hook, nil); err != nil {
		_ = server.Close()
		return fmt.Errorf("挂载事件处理器失败: %w", err)
	}

	// 3. 配置 TCP 监听器
	tcpListener := listeners.NewTCP(listeners.Config{
		ID:      "tcp",
		Address: tcpAddr,
	})
	if err := server.AddListener(tcpListener); err != nil {
		_ = server.Close()
		return fmt.Errorf("添加 TCP 监听失败 (%s): %w", tcpAddr, err)
	}

	// 4. 配置 WebSocket 监听器（可选）
	if cfg.EnableWs {
		wsListener := listeners.NewWebsocket(listeners.Config{
			ID:      "ws",
			Address: wsAddr,
		})
		if err := server.AddListener(wsListener); err != nil {
			// 若前面已成功绑定 tcpListener，必须关闭 server 以释放 TCP 端口
			_ = server.Close()
			return fmt.Errorf("添加 WebSocket 监听失败 (%s): %w", wsAddr, err)
		}
	}

	// 5. 写入状态并异步运行 Broker 事件循环
	t.mu.Lock()
	if t.running {
		t.mu.Unlock()
		_ = server.Close()
		return errors.New("MQTT 服务端已处于运行状态")
	}

	t.server = server
	t.running = true
	t.startTime = time.Now()
	t.config = cfg
	t.clients = make(map[string]*trackedClient)

	modeDesc := "允许匿名"
	if !cfg.AllowAnonymous {
		modeDesc = fmt.Sprintf("账号密码鉴权 (用户: %s)", cfg.AuthUser)
	}
	wsDesc := ""
	if cfg.EnableWs {
		wsDesc = fmt.Sprintf("，WebSocket: %d", cfg.WsPort)
	}
	t.mu.Unlock()

	go func() {
		_ = server.Serve()
	}()

	// mochi-mqtt 的监听器在 Serve 内部的 goroutine 中才真正开始监听（TCP 在 AddListener 时已绑定，
	// WebSocket 的 http.Server 要等 ListenAndServe 才绑定）。这里等待全部监听端口可连通后再返回，
	// 避免调用方（尤其是测试或前端启动后立即连接）遇到 connection refused。
	addrs := []string{tcpAddr}
	if cfg.EnableWs {
		addrs = append(addrs, wsAddr)
	}
	if err := waitForListeners(addrs, listenerReadyTimeout); err != nil {
		t.mu.Lock()
		if t.server == server {
			t.running = false
			t.server = nil
			t.clients = make(map[string]*trackedClient)
		}
		t.mu.Unlock()
		_ = server.Close()
		return fmt.Errorf("MQTT 监听端口未能就绪: %w", err)
	}

	t.appendLog(LogMsg{
		Type:     "connect",
		ClientID: "server",
		IsServer: true,
		Detail:   fmt.Sprintf("MQTT Broker 已启动在 %s (TCP: %d%s，%s)", cfg.Host, cfg.Port, wsDesc, modeDesc),
	})

	return nil
}

// listenerReadyTimeout 等待 Broker 全部监听端口进入可连接状态的最长时间。
const listenerReadyTimeout = 2 * time.Second

// waitForListeners 轮询探测给定地址，直到全部可建立 TCP 连接或超时。
func waitForListeners(addrs []string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for _, addr := range addrs {
		for {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				return fmt.Errorf("等待 %s 监听超时 (%v)", addr, timeout)
			}
			dialTimeout := 200 * time.Millisecond
			if remaining < dialTimeout {
				dialTimeout = remaining
			}
			conn, err := net.DialTimeout("tcp", addr, dialTimeout)
			if err == nil {
				_ = conn.Close()
				break
			}
			if time.Until(deadline) <= 0 {
				return fmt.Errorf("等待 %s 监听超时 (%v): %w", addr, timeout, err)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	return nil
}

// stopServer 停止 MQTT 服务端（串行启停保护 + 锁外限时关闭所有连接，防止死锁或僵尸连接卡住界面）
func (t *Tool) stopServer() error {
	t.lifecycleMu.Lock()
	defer t.lifecycleMu.Unlock()

	t.mu.Lock()
	if !t.running || t.server == nil {
		t.running = false
		t.server = nil
		t.mu.Unlock()
		return nil
	}

	srv := t.server
	t.running = false
	t.server = nil
	t.clients = make(map[string]*trackedClient)

	t.appendLogLocked(LogMsg{
		Type:     "disconnect",
		ClientID: "server",
		IsServer: true,
		Detail:   "MQTT Broker 已停止服务",
	})
	t.mu.Unlock()

	if srv.Clients != nil {
		for _, cl := range srv.Clients.GetAll() {
			// 先设定极短写超时并关闭底层连接，再通知 Stop，避免失效 TCP/WS 发送缓冲阻塞 DisconnectClient
			if !cl.Net.Inline && cl.Net.Conn != nil {
				_ = cl.Net.Conn.SetWriteDeadline(time.Now().Add(150 * time.Millisecond))
				_ = srv.DisconnectClient(cl, packets.ErrServerShuttingDown)
				_ = cl.Net.Conn.Close()
			}
			cl.Stop(packets.ErrServerShuttingDown)
		}
	}

	// srv.Close() 内部会关闭监听套接字并等待 ClientsWg，加上超时兜底以防异常半开连接无限期阻塞 UI
	closeDone := make(chan error, 1)
	go func() {
		closeDone <- srv.Close()
	}()

	select {
	case err := <-closeDone:
		return err
	case <-time.After(2 * time.Second):
		return nil
	}
}

// kickClient 强制断开指定客户端（锁内移除追踪，锁外执行关闭避免与 OnDisconnect 互锁）
func (t *Tool) kickClient(clientID string) error {
	t.mu.Lock()
	if !t.running || t.server == nil {
		t.mu.Unlock()
		return errors.New("MQTT 服务端未运行")
	}

	tc, ok := t.clients[clientID]
	if !ok || tc.rawClient == nil {
		t.mu.Unlock()
		return fmt.Errorf("未找到客户端 %q 或该客户端已离线", clientID)
	}

	srv := t.server
	rawClient := tc.rawClient
	delete(t.clients, clientID)

	t.appendLogLocked(LogMsg{
		Type:     "disconnect",
		ClientID: clientID,
		Detail:   "已被管理员强制断开连接",
	})
	t.mu.Unlock()

	if rawClient.Net.Conn != nil {
		_ = rawClient.Net.Conn.SetWriteDeadline(time.Now().Add(150 * time.Millisecond))
		_ = srv.DisconnectClient(rawClient, packets.CodeDisconnect)
		_ = rawClient.Net.Conn.Close()
	} else {
		_ = srv.DisconnectClient(rawClient, packets.CodeDisconnect)
	}
	rawClient.Stop(errors.New("kicked by administrator"))

	return nil
}

// publishMessage 服务端直接发布消息到指定主题
func (t *Tool) publishMessage(topic string, qos byte, retain bool, payload []byte) error {
	t.mu.RLock()
	running := t.running
	server := t.server
	t.mu.RUnlock()

	if !running || server == nil {
		return errors.New("MQTT 服务端未运行")
	}

	if qos > 2 {
		return fmt.Errorf("无效的 QoS 级别 %d（仅支持 0/1/2）", qos)
	}

	// 发布到 Broker 核心（如果 retain=true，mochi-mqtt 会自动将其保存在 Topics.Retained 中）
	err := server.Publish(topic, payload, retain, qos)
	if err != nil {
		return fmt.Errorf("发布消息失败: %w", err)
	}

	t.mu.Lock()
	t.totalTx++
	t.appendLogLocked(LogMsg{
		Type:     "publish",
		ClientID: "server",
		Topic:    topic,
		QoS:      qos,
		Retained: retain,
		Payload:  string(payload),
		Size:     len(payload),
		IsServer: true,
	})
	t.mu.Unlock()

	return nil
}

// clearRetained 清除指定主题的保留消息
func (t *Tool) clearRetained(topic string) error {
	if strings.HasPrefix(topic, "$SYS/") || strings.HasPrefix(topic, "$") {
		return errors.New("系统内置监控指标 ($SYS) 由 Broker 核心自动维护，无法手动清除")
	}
	return t.publishMessage(topic, 0, true, []byte{})
}

// appendLog 添加一条日志到缓冲区（内部调用，自带写锁）
func (t *Tool) appendLog(msg LogMsg) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.appendLogLocked(msg)
}

// appendLogLocked 添加一条日志到缓冲区（调用前必须已持有锁）
func (t *Tool) appendLogLocked(msg LogMsg) {
	t.logIDCounter++
	msg.ID = t.logIDCounter
	if msg.Time == "" {
		msg.Time = time.Now().Format("15:04:05.000")
	}

	if len(t.logs) >= t.maxLogs {
		copy(t.logs, t.logs[1:])
		t.logs[len(t.logs)-1] = msg
		return
	}
	t.logs = append(t.logs, msg)
}

// getStatus 组装当前服务端的汇总快照
func (t *Tool) getStatus() ServerStatus {
	return t.getStatusSince(0)
}

// getStatusSince 组装当前服务端的汇总快照；sinceID > 0 时仅返回新增日志，避免轮询重复传输历史日志
func (t *Tool) getStatusSince(sinceID int64) ServerStatus {
	t.mu.RLock()
	defer t.mu.RUnlock()

	var uptime int64
	if t.running && !t.startTime.IsZero() {
		uptime = int64(time.Since(t.startTime).Seconds())
	}

	clients := make([]ClientInfo, 0, len(t.clients))
	now := time.Now()
	for _, tc := range t.clients {
		subs := make([]SubTopic, 0, len(tc.subscriptions))
		for topic, qos := range tc.subscriptions {
			subs = append(subs, SubTopic{Topic: topic, QoS: qos})
		}
		sort.Slice(subs, func(i, j int) bool {
			return subs[i].Topic < subs[j].Topic
		})

		protoName := "v3.1.1"
		if tc.protocol == 5 {
			protoName = "v5.0"
		} else if tc.protocol == 3 {
			protoName = "v3.1"
		}

		clients = append(clients, ClientInfo{
			ID:            tc.id,
			Remote:        tc.remote,
			Listener:      tc.listener,
			Protocol:      protoName,
			Username:      tc.username,
			KeepAlive:     tc.keepAlive,
			Clean:         tc.clean,
			ConnectedAt:   tc.connectedAt.Format("15:04:05"),
			UptimeSeconds: int64(now.Sub(tc.connectedAt).Seconds()),
			Subscriptions: subs,
			RxMessages:    tc.rxMessages,
			TxMessages:    tc.txMessages,
		})
	}
	sort.Slice(clients, func(i, j int) bool {
		return clients[i].ID < clients[j].ID
	})

	// 提取当前 Broker 中所有生效的保留消息（过滤掉空 payload 的已清除项）
	retainedList := make([]RetainedMsg, 0)
	if t.server != nil && t.server.Topics != nil && t.server.Topics.Retained != nil {
		for topic, pk := range t.server.Topics.Retained.GetAll() {
			if len(pk.Payload) > 0 {
				isSys := strings.HasPrefix(topic, "$SYS/") || strings.HasPrefix(topic, "$")
				retainedList = append(retainedList, RetainedMsg{
					Topic:    topic,
					QoS:      pk.FixedHeader.Qos,
					Payload:  string(pk.Payload),
					Size:     len(pk.Payload),
					IsSystem: isSys,
				})
			}
		}
	}

	// 排序：业务保留消息排在最前，系统 $SYS 指标排在后；同类按主题名称升序排序
	sort.Slice(retainedList, func(i, j int) bool {
		if retainedList[i].IsSystem != retainedList[j].IsSystem {
			return !retainedList[i].IsSystem
		}
		return retainedList[i].Topic < retainedList[j].Topic
	})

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

	return ServerStatus{
		Running:          t.running,
		Config:           t.config,
		Uptime:           uptime,
		ClientsCount:     len(clients),
		TotalRx:          t.totalRx,
		TotalTx:          t.totalTx,
		Clients:          clients,
		Logs:             logsCopy,
		RetainedMessages: retainedList,
	}
}
