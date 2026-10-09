// Package serialdebugger 提供「串口调试工具」内置模块：
//
//   - 支持串口 (COM/RS232/RS485/TTL) 自动扫描与枚举
//   - 支持波特率 (1200~921600+自定义)、数据位 (5/6/7/8)、停止位 (1/1.5/2)、校验位 (None/Odd/Even/Mark/Space)
//   - 支持 UTF-8 文本与 HEX 十六进制数据收发
//   - 实时后台协程监听读取串口缓冲区并推送到日志队列
//   - 实时 RX/TX 字节统计与状态监控
package serialdebugger

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.bug.st/serial"
	"toolbox/internal/tools"
)

const ToolID = "serial-debugger"

// Action 常量定义
const (
	ActionStatus     = "status"
	ActionGetPorts   = "get-ports"
	ActionOpen       = "open"
	ActionClose      = "close"
	ActionSend       = "send"
	ActionClearLogs  = "clear-logs"
	ActionResetCount = "reset-counts"
	ActionSetDTR     = "set-dtr"
	ActionSetRTS     = "set-rts"
)

// LogMsg 单条收发日志
type LogMsg struct {
	ID        int64  `json:"id"`
	Time      string `json:"time"`
	Direction string `json:"direction"` // "rx" (接收) | "tx" (发送) | "sys" (系统提示)
	Port      string `json:"port"`      // 串口名
	Format    string `json:"format"`    // "text" | "hex"
	Text      string `json:"text"`      // 文本形式
	Hex       string `json:"hex"`       // 16进制形式
	Size      int    `json:"size"`      // 字节数
}

// PortConfig 串口参数结构
type PortConfig struct {
	Port     string  `json:"port"`     // COM 端口名，如 COM3
	BaudRate int     `json:"baudRate"` // 波特率，如 9600, 115200
	DataBits int     `json:"dataBits"` // 数据位：5, 6, 7, 8
	StopBits float64 `json:"stopBits"` // 停止位：1, 1.5, 2
	Parity   string  `json:"parity"`   // 校验位："none", "odd", "even", "mark", "space"
}

// StatusResult 当前状态返回结果
type StatusResult struct {
	Connected bool       `json:"connected"`
	Config    PortConfig `json:"config"`
	Ports     []string   `json:"ports"`
	DTR       bool       `json:"dtr"`
	RTS       bool       `json:"rts"`
	RxBytes   int64      `json:"rxBytes"`
	TxBytes   int64      `json:"txBytes"`
	Logs      []LogMsg   `json:"logs"`
}

// RequestPayload 统一请求入参
type RequestPayload struct {
	Action     string  `json:"action"`
	Port       string  `json:"port"`
	BaudRate   int     `json:"baudRate"`
	DataBits   int     `json:"dataBits"`
	StopBits   float64 `json:"stopBits"`
	Parity     string  `json:"parity"`
	DTR        bool    `json:"dtr"`
	RTS        bool    `json:"rts"`
	DataType   string  `json:"dataType"` // "text" | "hex"
	Data       string  `json:"data"`
	AppendCrlf bool    `json:"appendCrlf"`
}

// Tool 串口调试工具实现
type Tool struct {
	mu        sync.RWMutex
	port      serial.Port
	connected bool
	dtr       bool
	rts       bool
	config    PortConfig
	stopChan  chan struct{}

	rxBytes int64
	txBytes int64

	logs        []LogMsg
	nextID      int64
	cachedPorts []string
}

// New 实例化串口调试工具
func New() *Tool {
	return &Tool{
		config: PortConfig{
			BaudRate: 115200,
			DataBits: 8,
			StopBits: 1,
			Parity:   "none",
		},
		logs: make([]LogMsg, 0, 500),
	}
}

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "串口调试工具",
		Description: "串口 (COM/RS232/RS485) 通信调试，支持端口扫描、波特率设置、数据收发与 HEX 格式切换",
		Category:    tools.CatCommunication,
		Stage:       tools.StageStable,
		Runtime:     tools.RuntimeBackend,
		Icon:        "plug",
		Keywords:    []string{"串口", "serial", "com", "rs232", "rs485", "ttl", "波特率", "uart"},
		Tags:        []string{"硬件", "嵌入式", "协议调试"},
		Version:     "1.0.0",
	}
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var req RequestPayload
	if strings.TrimSpace(payload) != "" {
		if err := json.Unmarshal([]byte(payload), &req); err != nil {
			return nil, fmt.Errorf("解析请求参数失败: %w", err)
		}
	}

	action := strings.TrimSpace(req.Action)
	if action == "" {
		action = ActionStatus
	}

	switch action {
	case ActionGetPorts:
		ports, err := serial.GetPortsList()
		if err != nil {
			return nil, fmt.Errorf("扫描串口列表失败: %w", err)
		}
		t.mu.Lock()
		t.cachedPorts = ports
		t.mu.Unlock()
		return map[string]any{"ports": ports}, nil

	case ActionOpen:
		return t.handleOpen(req)

	case ActionClose:
		return t.handleClose()

	case ActionSend:
		return t.handleSend(req)

	case ActionClearLogs:
		t.mu.Lock()
		t.logs = make([]LogMsg, 0, 500)
		t.mu.Unlock()
		return t.getOverallStatus(), nil

	case ActionResetCount:
		atomic.StoreInt64(&t.rxBytes, 0)
		atomic.StoreInt64(&t.txBytes, 0)
		return t.getOverallStatus(), nil

	case ActionSetDTR:
		t.mu.Lock()
		t.dtr = req.DTR
		p := t.port
		t.mu.Unlock()
		if p != nil {
			_ = p.SetDTR(req.DTR)
		}
		return t.getOverallStatus(), nil

	case ActionSetRTS:
		t.mu.Lock()
		t.rts = req.RTS
		p := t.port
		t.mu.Unlock()
		if p != nil {
			_ = p.SetRTS(req.RTS)
		}
		return t.getOverallStatus(), nil

	case ActionStatus:
		return t.getOverallStatus(), nil

	default:
		return nil, fmt.Errorf("未知操作类型: %s", action)
	}
}

func (t *Tool) handleOpen(req RequestPayload) (any, error) {
	targetPort := strings.TrimSpace(req.Port)
	if targetPort == "" {
		return nil, fmt.Errorf("请选择或输入要打开的 COM 端口")
	}

	baudRate := req.BaudRate
	if baudRate <= 0 {
		baudRate = 115200
	}

	dataBits := req.DataBits
	if dataBits == 0 {
		dataBits = 8
	}

	stopBitsVal := req.StopBits
	if stopBitsVal == 0 {
		stopBitsVal = 1
	}

	parityVal := strings.ToLower(strings.TrimSpace(req.Parity))
	if parityVal == "" {
		parityVal = "none"
	}

	mode := &serial.Mode{
		BaudRate: baudRate,
		DataBits: dataBits,
	}

	switch parityVal {
	case "odd":
		mode.Parity = serial.OddParity
	case "even":
		mode.Parity = serial.EvenParity
	case "mark":
		mode.Parity = serial.MarkParity
	case "space":
		mode.Parity = serial.SpaceParity
	default:
		mode.Parity = serial.NoParity
		parityVal = "none"
	}

	if stopBitsVal == 1.5 {
		mode.StopBits = serial.OnePointFiveStopBits
	} else if stopBitsVal == 2 {
		mode.StopBits = serial.TwoStopBits
	} else {
		mode.StopBits = serial.OneStopBit
		stopBitsVal = 1
	}

	// 先关闭旧的端口
	t.closePortLocked()

	// 打开新端口（不阻塞锁）
	p, err := serial.Open(targetPort, mode)
	if err != nil {
		return nil, fmt.Errorf("打开串口 %s 失败: %w", targetPort, err)
	}

	// 设置 100ms 超时，确保可正常被中断
	_ = p.SetReadTimeout(100 * time.Millisecond)
	_ = p.SetDTR(req.DTR)
	_ = p.SetRTS(req.RTS)

	cfg := PortConfig{
		Port:     targetPort,
		BaudRate: baudRate,
		DataBits: dataBits,
		StopBits: stopBitsVal,
		Parity:   parityVal,
	}

	t.mu.Lock()
	t.port = p
	t.connected = true
	t.dtr = req.DTR
	t.rts = req.RTS
	t.config = cfg
	t.stopChan = make(chan struct{})
	t.appendLogLocked("sys", targetPort, fmt.Sprintf("串口 %s 打开成功 (Baud: %d, Data: %d, Stop: %v, Parity: %s)", targetPort, baudRate, dataBits, stopBitsVal, parityVal), nil)
	stopChan := t.stopChan
	t.mu.Unlock()

	// 启动后台读取协程
	go t.readLoop(targetPort, p, stopChan)

	return t.getOverallStatus(), nil
}

func (t *Tool) handleClose() (any, error) {
	t.mu.Lock()
	if !t.connected {
		t.mu.Unlock()
		return t.getOverallStatus(), nil
	}
	portName := t.config.Port
	t.closePortLocked()
	t.appendLogLocked("sys", portName, fmt.Sprintf("串口 %s 已关闭", portName), nil)
	t.mu.Unlock()

	return t.getOverallStatus(), nil
}

func (t *Tool) closePortLocked() {
	if t.stopChan != nil {
		close(t.stopChan)
		t.stopChan = nil
	}
	if t.port != nil {
		_ = t.port.Close()
		t.port = nil
	}
	t.connected = false
}

func (t *Tool) handleSend(req RequestPayload) (any, error) {
	t.mu.RLock()
	if !t.connected || t.port == nil {
		t.mu.RUnlock()
		return nil, fmt.Errorf("串口未打开，请先打开串口")
	}
	p := t.port
	portName := t.config.Port
	t.mu.RUnlock()

	var sendBytes []byte
	var err error

	if strings.ToLower(req.DataType) == "hex" {
		cleanHex := strings.ReplaceAll(req.Data, " ", "")
		cleanHex = strings.ReplaceAll(cleanHex, "\r", "")
		cleanHex = strings.ReplaceAll(cleanHex, "\n", "")
		if len(cleanHex)%2 != 0 {
			cleanHex = "0" + cleanHex
		}
		sendBytes, err = hex.DecodeString(cleanHex)
		if err != nil {
			return nil, fmt.Errorf("HEX 十六进制数据格式无效: %w", err)
		}
	} else {
		text := req.Data
		if req.AppendCrlf {
			text += "\r\n"
		}
		sendBytes = []byte(text)
	}

	if len(sendBytes) == 0 {
		return nil, fmt.Errorf("发送内容不能为空")
	}

	n, err := p.Write(sendBytes)
	if err != nil {
		return nil, fmt.Errorf("串口写入失败: %w", err)
	}

	atomic.AddInt64(&t.txBytes, int64(n))

	t.mu.Lock()
	t.appendLogLocked("tx", portName, string(sendBytes), sendBytes)
	t.mu.Unlock()

	return t.getOverallStatus(), nil
}

func (t *Tool) readLoop(portName string, p serial.Port, stopChan <-chan struct{}) {
	buf := make([]byte, 1024)
	for {
		select {
		case <-stopChan:
			return
		default:
		}

		n, err := p.Read(buf)
		if err != nil {
			// 如果已主动断开，直接退出
			select {
			case <-stopChan:
				return
			default:
			}
			t.mu.Lock()
			if t.connected {
				t.connected = false
				t.appendLogLocked("sys", portName, fmt.Sprintf("串口读取中断: %v", err), nil)
			}
			t.mu.Unlock()
			return
		}

		if n > 0 {
			raw := make([]byte, n)
			copy(raw, buf[:n])

			atomic.AddInt64(&t.rxBytes, int64(n))

			t.mu.Lock()
			t.appendLogLocked("rx", portName, string(raw), raw)
			t.mu.Unlock()
		}
	}
}

func (t *Tool) appendLogLocked(direction, port, text string, raw []byte) {
	t.nextID++
	var hexStr string
	if len(raw) > 0 {
		hexStr = strings.ToUpper(hex.EncodeToString(raw))
		var b strings.Builder
		for i := 0; i < len(hexStr); i += 2 {
			if i > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(hexStr[i : i+2])
		}
		hexStr = b.String()
	}

	msg := LogMsg{
		ID:        t.nextID,
		Time:      time.Now().Format("15:04:05.000"),
		Direction: direction,
		Port:      port,
		Text:      text,
		Hex:       hexStr,
		Size:      len(raw),
	}

	if len(t.logs) >= 500 {
		t.logs = t.logs[1:]
	}
	t.logs = append(t.logs, msg)
}

func (t *Tool) getOverallStatus() StatusResult {
	t.mu.Lock()
	if t.cachedPorts == nil {
		ports, _ := serial.GetPortsList()
		if ports == nil {
			ports = []string{}
		}
		t.cachedPorts = ports
	}
	portsCopy := make([]string, len(t.cachedPorts))
	copy(portsCopy, t.cachedPorts)

	logsCopy := make([]LogMsg, len(t.logs))
	copy(logsCopy, t.logs)

	res := StatusResult{
		Connected: t.connected,
		Config:    t.config,
		Ports:     portsCopy,
		DTR:       t.dtr,
		RTS:       t.rts,
		RxBytes:   atomic.LoadInt64(&t.rxBytes),
		TxBytes:   atomic.LoadInt64(&t.txBytes),
		Logs:      logsCopy,
	}
	t.mu.Unlock()
	return res
}
