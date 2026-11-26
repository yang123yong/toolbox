// Package serialdebugger conn.go: 串口打开、关闭、硬件流控引脚 (DTR/RTS) 设置与生命周期维护。
package serialdebugger

import (
	"fmt"
	"strings"
	"time"

	"go.bug.st/serial"
)

// parsePortMode 校验并构造底层串口模式配置。
func parsePortMode(req RequestPayload) (string, *serial.Mode, PortConfig, error) {
	targetPort := strings.TrimSpace(req.Port)
	if targetPort == "" {
		return "", nil, PortConfig{}, fmt.Errorf("请选择或输入要打开的 COM 端口")
	}

	baudRate := req.BaudRate
	if baudRate == 0 {
		baudRate = 115200
	} else if baudRate < 0 {
		return "", nil, PortConfig{}, fmt.Errorf("无效的波特率: %d", req.BaudRate)
	}

	dataBits := req.DataBits
	if dataBits == 0 {
		dataBits = 8
	}
	if dataBits < 5 || dataBits > 8 {
		return "", nil, PortConfig{}, fmt.Errorf("无效的数据位 %d，仅支持 5/6/7/8", dataBits)
	}

	stopBitsVal := req.StopBits
	if stopBitsVal == 0 {
		stopBitsVal = 1
	}

	var stopBits serial.StopBits
	switch stopBitsVal {
	case 1:
		stopBits = serial.OneStopBit
	case 1.5:
		stopBits = serial.OnePointFiveStopBits
	case 2:
		stopBits = serial.TwoStopBits
	default:
		return "", nil, PortConfig{}, fmt.Errorf("无效的停止位 %v，仅支持 1/1.5/2", stopBitsVal)
	}

	parityVal := strings.ToLower(strings.TrimSpace(req.Parity))
	if parityVal == "" {
		parityVal = "none"
	}

	var parity serial.Parity
	switch parityVal {
	case "none":
		parity = serial.NoParity
	case "odd":
		parity = serial.OddParity
	case "even":
		parity = serial.EvenParity
	case "mark":
		parity = serial.MarkParity
	case "space":
		parity = serial.SpaceParity
	default:
		return "", nil, PortConfig{}, fmt.Errorf("无效的校验位 %q，仅支持 none/odd/even/mark/space", req.Parity)
	}

	mode := &serial.Mode{
		BaudRate: baudRate,
		DataBits: dataBits,
		Parity:   parity,
		StopBits: stopBits,
	}
	cfg := PortConfig{
		Port:     targetPort,
		BaudRate: baudRate,
		DataBits: dataBits,
		StopBits: stopBitsVal,
		Parity:   parityVal,
	}
	return targetPort, mode, cfg, nil
}

// handleOpen 打开指定串口并配置通信参数
func (t *Tool) handleOpen(req RequestPayload) (any, error) {
	t.portLifecycleMu.Lock()
	defer t.portLifecycleMu.Unlock()

	targetPort, mode, cfg, err := parsePortMode(req)
	if err != nil {
		return nil, err
	}

	// 先在锁保护下关闭旧端口，避免与 readLoop/其他操作并发竞态
	t.mu.Lock()
	t.closePortLocked()
	myOpenSeq := t.openSeq.Add(1)
	t.mu.Unlock()

	// 打开新端口（不阻塞锁）
	p, err := serial.Open(targetPort, mode)
	if err != nil {
		return nil, fmt.Errorf("打开串口 %s 失败: %w", targetPort, err)
	}

	// 设置 100ms 超时，确保可正常被中断
	_ = p.SetReadTimeout(100 * time.Millisecond)
	_ = p.SetDTR(req.DTR)
	_ = p.SetRTS(req.RTS)

	t.mu.Lock()
	if t.openSeq.Load() != myOpenSeq {
		t.mu.Unlock()
		_ = p.Close()
		return nil, fmt.Errorf("打开串口操作已取消")
	}
	// 防止并发打开导致前一个句柄泄漏
	t.closePortLocked()
	t.port = p
	t.connected = true
	t.dtr = req.DTR
	t.rts = req.RTS
	t.config = cfg
	t.stopChan = make(chan struct{})
	t.appendLogLocked("sys", targetPort, "text", fmt.Sprintf("串口 %s 打开成功 (Baud: %d, Data: %d, Stop: %v, Parity: %s)", targetPort, cfg.BaudRate, cfg.DataBits, cfg.StopBits, cfg.Parity), nil)
	stopChan := t.stopChan
	t.mu.Unlock()

	// 启动后台读取协程
	go t.readLoop(targetPort, p, stopChan)

	return t.getOverallStatus(), nil
}

// handleClose 关闭当前已打开的串口连接
func (t *Tool) handleClose() (any, error) {
	t.portLifecycleMu.Lock()
	defer t.portLifecycleMu.Unlock()

	t.openSeq.Add(1)

	t.mu.Lock()
	if !t.connected && t.port == nil {
		t.mu.Unlock()
		return t.getOverallStatus(), nil
	}
	portName := t.config.Port
	t.closePortLocked()
	t.appendLogLocked("sys", portName, "text", fmt.Sprintf("串口 %s 已关闭", portName), nil)
	t.mu.Unlock()

	return t.getOverallStatus(), nil
}

// closePortLocked 释放并关闭底层串口句柄（须在持有锁或初始化时调用）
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

// handleSetDTR 设置 DTR 硬件流控电平
func (t *Tool) handleSetDTR(req RequestPayload) (any, error) {
	t.mu.RLock()
	p := t.port
	t.mu.RUnlock()

	if p != nil {
		if err := p.SetDTR(req.DTR); err != nil {
			return nil, fmt.Errorf("设置 DTR 引脚失败: %w", err)
		}
	}

	t.mu.Lock()
	if t.port == p {
		t.dtr = req.DTR
	}
	t.mu.Unlock()
	return t.getOverallStatus(), nil
}

// handleSetRTS 设置 RTS 硬件流控电平
func (t *Tool) handleSetRTS(req RequestPayload) (any, error) {
	t.mu.RLock()
	p := t.port
	t.mu.RUnlock()

	if p != nil {
		if err := p.SetRTS(req.RTS); err != nil {
			return nil, fmt.Errorf("设置 RTS 引脚失败: %w", err)
		}
	}

	t.mu.Lock()
	if t.port == p {
		t.rts = req.RTS
	}
	t.mu.Unlock()
	return t.getOverallStatus(), nil
}
