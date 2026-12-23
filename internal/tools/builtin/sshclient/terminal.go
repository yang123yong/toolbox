// Package sshclient: SSH 交互终端 PTY 输入输出与 Wails 实时事件管道
package sshclient

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// pipeOutput 读取远程输出并通过 Wails 事件推送到前端
func (t *Tool) pipeOutput(sessionID string, r io.Reader) {
	buf := make([]byte, 4096)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			t.mu.RLock()
			currentCtx := t.ctx
			t.mu.RUnlock()

			if currentCtx != nil {
				// 将终端原始 ANSI 字节转成 Base64 传递，避免二进制乱码或截断
				encoded := base64.StdEncoding.EncodeToString(buf[:n])
				wailsRuntime.EventsEmit(currentCtx, "ssh:output:"+sessionID, encoded)
			}
		}
		if err != nil {
			break
		}
	}
}

// writeInput 发送键盘输入到 SSH 终端
func (t *Tool) writeInput(sessionID string, data string) (map[string]any, error) {
	t.mu.RLock()
	sess, ok := t.sessions[sessionID]
	t.mu.RUnlock()

	if !ok || sess == nil || sess.isSessionClosed() {
		return nil, errors.New("会话不存在或已断开")
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()

	if sess.Stdin == nil {
		return nil, errors.New("标准输入不可用")
	}

	_, err := sess.Stdin.Write([]byte(data))
	if err != nil {
		return nil, fmt.Errorf("写入终端失败: %w", err)
	}

	return map[string]any{"success": true}, nil
}

// resizePTY 调整伪终端窗口尺寸
func (t *Tool) resizePTY(sessionID string, cols, rows int) (map[string]any, error) {
	if cols < 30 || rows < 4 {
		// 忽略切页签或隐藏过渡期发生的畸形超小尺寸，防止远端 Bash 重绘产生换行残影
		return map[string]any{"success": false, "ignored": true}, nil
	}

	t.mu.RLock()
	sess, ok := t.sessions[sessionID]
	t.mu.RUnlock()

	if !ok || sess == nil || sess.isSessionClosed() {
		return nil, errors.New("会话不存在或已断开")
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()

	if sess.Session != nil {
		_ = sess.Session.WindowChange(rows, cols)
	}

	return map[string]any{"success": true}, nil
}
