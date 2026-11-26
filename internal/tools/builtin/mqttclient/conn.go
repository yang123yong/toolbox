// Package mqttclient 负责 MQTT 客户端连接池管理、TLS/TCP 传输鉴权与客户端生命周期维护
package mqttclient

import (
	"crypto/tls"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// buildBrokerURL 校验连接配置并构造支持 IPv6 的 Broker URL。
func buildBrokerURL(cfg ConnConfig) (host string, port int, proto string, brokerURL string, err error) {
	host = strings.TrimSpace(cfg.Broker)
	if host == "" {
		host = "127.0.0.1"
	}
	if cfg.Port < 0 || cfg.Port > 65535 {
		return "", 0, "", "", fmt.Errorf("无效端口号 %d（有效范围 1-65535）", cfg.Port)
	}
	if cfg.WillEnabled && cfg.WillQoS > 2 {
		return "", 0, "", "", fmt.Errorf("无效的遗嘱 QoS 级别 %d（仅支持 0/1/2）", cfg.WillQoS)
	}

	proto = strings.ToLower(strings.TrimSpace(cfg.Protocol))
	port = cfg.Port
	if port == 0 {
		switch proto {
		case "ssl", "tls", "tcps":
			port = 8883
		case "ws":
			port = 8083
		case "wss":
			port = 8084
		default:
			port = 1883
		}
	}

	hostPort := net.JoinHostPort(host, strconv.Itoa(port))
	switch proto {
	case "ssl", "tls", "tcps":
		brokerURL = "ssl://" + hostPort
	case "ws":
		brokerURL = "ws://" + hostPort + "/mqtt"
	case "wss":
		brokerURL = "wss://" + hostPort + "/mqtt"
	default:
		proto = "tcp"
		brokerURL = "tcp://" + hostPort
	}
	return host, port, proto, brokerURL, nil
}

// connect 执行 MQTT 连接
func (t *Tool) connect(cfg ConnConfig) error {
	host, port, proto, brokerURL, err := buildBrokerURL(cfg)
	if err != nil {
		return err
	}

	clientID := strings.TrimSpace(cfg.ClientID)
	if clientID == "" {
		clientID = fmt.Sprintf("toolbox_%d_%d", time.Now().Unix()%10000, t.clientSeq.Add(1))
	}

	t.mu.Lock()
	oldClient := t.client
	t.client = nil
	t.connected = false
	if oldClient != nil {
		t.appendSysLogLocked("MQTT 连接已断开 (重建新连接前清理旧客户端)")
	}
	myConnectSeq := t.connectSeq.Add(1)
	t.mu.Unlock()

	if oldClient != nil {
		oldClient.Disconnect(50)
	}

	opts := mqtt.NewClientOptions()
	opts.AddBroker(brokerURL)
	opts.SetClientID(clientID)

	if cfg.Username != "" {
		opts.SetUsername(cfg.Username)
		opts.SetPassword(cfg.Password)
	}

	keepAlive := cfg.KeepAlive
	if keepAlive <= 0 {
		keepAlive = 60
	}
	opts.SetKeepAlive(time.Duration(keepAlive) * time.Second)
	opts.SetCleanSession(cfg.CleanSession)
	opts.SetAutoReconnect(cfg.AutoReconnect)

	timeout := cfg.ConnectTimeout
	if timeout <= 0 {
		timeout = 10
	}
	opts.SetConnectTimeout(time.Duration(timeout) * time.Second)

	// TLS 配置
	if proto == "ssl" || proto == "tls" || proto == "wss" {
		tlsConfig := &tls.Config{
			InsecureSkipVerify: cfg.TLSInsecure,
		}
		opts.SetTLSConfig(tlsConfig)
	}

	// 遗嘱消息
	if cfg.WillEnabled && strings.TrimSpace(cfg.WillTopic) != "" {
		opts.SetWill(cfg.WillTopic, cfg.WillPayload, cfg.WillQoS, cfg.WillRetain)
	}

	// 回调函数
	opts.SetOnConnectHandler(func(c mqtt.Client) {
		t.mu.Lock()
		t.connected = true
		t.lastError = ""
		t.mu.Unlock()
		t.appendSysLog(fmt.Sprintf("成功连接至 MQTT Broker [%s], ClientID: %s", brokerURL, clientID))

		// 重新恢复所有已有主题订阅
		t.mu.RLock()
		subList := make([]SubInfo, 0, len(t.subs))
		for _, s := range t.subs {
			subList = append(subList, *s)
		}
		t.mu.RUnlock()

		for _, sub := range subList {
			sCopy := sub
			token := c.Subscribe(sCopy.Topic, sCopy.QoS, func(_ mqtt.Client, m mqtt.Message) {
				t.onMessageReceived(m)
			})
			if token.Wait() && token.Error() != nil {
				t.appendSysLog(fmt.Sprintf("重连恢复订阅 [%s] 失败: %v", sCopy.Topic, token.Error()))
			}
		}
	})

	opts.SetConnectionLostHandler(func(_ mqtt.Client, err error) {
		t.mu.Lock()
		t.connected = false
		if err != nil {
			t.lastError = err.Error()
		}
		t.mu.Unlock()
		t.appendSysLog(fmt.Sprintf("与 Broker 的连接已断开: %v", err))
	})

	opts.SetReconnectingHandler(func(_ mqtt.Client, _ *mqtt.ClientOptions) {
		t.appendSysLog("检测到网络波动，正在尝试自动重连 Broker...")
	})

	opts.SetDefaultPublishHandler(func(_ mqtt.Client, msg mqtt.Message) {
		t.onMessageReceived(msg)
	})

	client := mqtt.NewClient(opts)
	token := client.Connect()
	if !token.WaitTimeout(time.Duration(timeout) * time.Second) {
		client.Disconnect(50)
		t.mu.Lock()
		t.lastError = fmt.Sprintf("连接 Broker 超时（超过 %d 秒）", timeout)
		t.mu.Unlock()
		return fmt.Errorf("连接 Broker 超时（超过 %d 秒）", timeout)
	}
	if err := token.Error(); err != nil {
		client.Disconnect(50)
		t.mu.Lock()
		t.lastError = err.Error()
		t.mu.Unlock()
		return fmt.Errorf("连接 Broker 失败: %w", err)
	}

	t.mu.Lock()
	// 若连接等待期间用户发起了断开或发起了更新的 connect，立即销毁本次建立的孤立客户端
	if t.connectSeq.Load() != myConnectSeq {
		t.mu.Unlock()
		client.Disconnect(50)
		return fmt.Errorf("连接已被取消")
	}
	t.client = client
	t.config = cfg
	t.config.Broker = host
	t.config.Port = port
	t.config.Protocol = proto
	t.config.ClientID = clientID
	t.connected = true
	t.connectTime = time.Now()
	t.lastError = ""
	t.mu.Unlock()

	return nil
}

// disconnect 断开当前连接（在锁外执行 paho Disconnect，避免与 ConnectionLostHandler 死锁，并终止后台重连循环）
func (t *Tool) disconnect(reason string) {
	t.connectSeq.Add(1)

	t.mu.Lock()
	cl := t.client
	wasActive := cl != nil || t.connected
	t.client = nil
	t.connected = false
	if wasActive {
		t.appendSysLogLocked(fmt.Sprintf("MQTT 连接已断开 (%s)", reason))
	}
	t.mu.Unlock()

	if cl != nil {
		// 即使当前处于重连过渡期 (!IsConnected)，也必须显式调用 Disconnect 以停止 paho 自动重连协程
		cl.Disconnect(50)
	}
}
