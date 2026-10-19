// Package serialdebugger transfer.go: 串口数据收发、后台流监听、日志记录与 RX/TX 统计。
package serialdebugger

import (
	"encoding/hex"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"go.bug.st/serial"
)

// handleSend 发送数据到已连接的串口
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

// readLoop 后台异步监听串口接收缓冲区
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

// appendLogLocked 插入一条收发日志记录（内部方法，须在持有 t.mu 锁时调用）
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

// handleClearLogs 清空历史日志记录
func (t *Tool) handleClearLogs() (any, error) {
	t.mu.Lock()
	t.logs = make([]LogMsg, 0, 500)
	t.mu.Unlock()
	return t.getOverallStatus(), nil
}

// handleResetCounts 复位 RX/TX 统计字节数
func (t *Tool) handleResetCounts() (any, error) {
	atomic.StoreInt64(&t.rxBytes, 0)
	atomic.StoreInt64(&t.txBytes, 0)
	return t.getOverallStatus(), nil
}

// getOverallStatus 获取串口调试器的当前完整状态快照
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
