// Package serialdebugger conn.go: 串口打开、关闭、硬件流控引脚 (DTR/RTS) 设置与生命周期维护。
package serialdebugger

import (
	"fmt"
	"strings"
	"time"

	"go.bug.st/serial"
)

// handleOpen 打开指定串口并配置通信参数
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

// handleClose 关闭当前已打开的串口连接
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
	t.mu.Lock()
	t.dtr = req.DTR
	p := t.port
	t.mu.Unlock()
	if p != nil {
		_ = p.SetDTR(req.DTR)
	}
	return t.getOverallStatus(), nil
}

// handleSetRTS 设置 RTS 硬件流控电平
func (t *Tool) handleSetRTS(req RequestPayload) (any, error) {
	t.mu.Lock()
	t.rts = req.RTS
	p := t.port
	t.mu.Unlock()
	if p != nil {
		_ = p.SetRTS(req.RTS)
	}
	return t.getOverallStatus(), nil
}
