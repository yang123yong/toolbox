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

const maxSerialLogs = 500

// parseHexFrame 将常见分隔格式（空格/制表符/逗号/分号/换行及可选 0x 前缀）的十六进制文本解析为字节切片。
func parseHexFrame(raw string) ([]byte, error) {
	tokens := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\r' || r == '\n' || r == ',' || r == ';'
	})
	var b strings.Builder
	for _, tok := range tokens {
		if strings.HasPrefix(tok, "0x") || strings.HasPrefix(tok, "0X") {
			tok = tok[2:]
		}
		if tok != "" {
			b.WriteString(tok)
		}
	}
	cleanHex := b.String()
	if cleanHex == "" {
		return nil, fmt.Errorf("发送内容不能为空")
	}
	if len(cleanHex)%2 != 0 {
		return nil, fmt.Errorf("HEX 十六进制数据长度必须为偶数位（当前有效字符数 %d）", len(cleanHex))
	}
	out, err := hex.DecodeString(cleanHex)
	if err != nil {
		return nil, fmt.Errorf("HEX 十六进制数据格式无效: %w", err)
	}
	return out, nil
}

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
	dataType := strings.ToLower(strings.TrimSpace(req.DataType))
	format := "text"

	if dataType == "hex" {
		format = "hex"
		sendBytes, err = parseHexFrame(req.Data)
		if err != nil {
			return nil, err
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
	t.appendLogLocked("tx", portName, format, string(sendBytes), sendBytes)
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
			if t.connected && t.port == p {
				t.closePortLocked()
				t.appendLogLocked("sys", portName, "text", fmt.Sprintf("串口读取中断: %v", err), nil)
			}
			t.mu.Unlock()
			return
		}

		if n > 0 {
			raw := make([]byte, n)
			copy(raw, buf[:n])

			atomic.AddInt64(&t.rxBytes, int64(n))

			t.mu.Lock()
			t.appendLogLocked("rx", portName, "text", string(raw), raw)
			t.mu.Unlock()
		}
	}
}

// appendLogLocked 插入一条收发日志记录（内部方法，须在持有 t.mu 锁时调用）
func (t *Tool) appendLogLocked(direction, port, format, text string, raw []byte) {
	t.nextID++
	var hexStr string
	if len(raw) > 0 {
		hexStr = strings.ToUpper(hex.EncodeToString(raw))
		var b strings.Builder
		b.Grow(len(hexStr) + len(hexStr)/2)
		for i := 0; i < len(hexStr); i += 2 {
			if i > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(hexStr[i : i+2])
		}
		hexStr = b.String()
	}
	if format == "" {
		format = "text"
	}

	msg := LogMsg{
		ID:        t.nextID,
		Time:      time.Now().Format("15:04:05.000"),
		Direction: direction,
		Port:      port,
		Format:    format,
		Text:      text,
		Hex:       hexStr,
		Size:      len(raw),
	}

	if len(t.logs) >= maxSerialLogs {
		copy(t.logs, t.logs[1:])
		t.logs[len(t.logs)-1] = msg
		return
	}
	t.logs = append(t.logs, msg)
}

// handleClearLogs 清空历史日志记录
func (t *Tool) handleClearLogs() (any, error) {
	t.mu.Lock()
	t.logs = make([]LogMsg, 0, maxSerialLogs)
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
	return t.getOverallStatusSince(0)
}

// getOverallStatusSince 获取状态快照；sinceID > 0 时仅返回新增日志，避免高频轮询重复传输历史大日志
func (t *Tool) getOverallStatusSince(sinceID int64) StatusResult {
	t.mu.RLock()
	needScan := t.cachedPorts == nil
	t.mu.RUnlock()

	if needScan {
		ports, _ := serial.GetPortsList()
		if ports == nil {
			ports = []string{}
		}
		t.mu.Lock()
		if t.cachedPorts == nil {
			t.cachedPorts = ports
		}
		t.mu.Unlock()
	}

	t.mu.RLock()
	portsCopy := make([]string, len(t.cachedPorts))
	copy(portsCopy, t.cachedPorts)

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
	t.mu.RUnlock()
	return res
}
