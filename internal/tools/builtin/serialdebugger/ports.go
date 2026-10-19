// Package serialdebugger ports.go: 串口自动扫描与端口列表枚举管理。
package serialdebugger

import (
	"fmt"

	"go.bug.st/serial"
)

// handleGetPorts 扫描当前系统中所有可用的串口
func (t *Tool) handleGetPorts() (any, error) {
	ports, err := serial.GetPortsList()
	if err != nil {
		return nil, fmt.Errorf("扫描串口列表失败: %w", err)
	}
	t.mu.Lock()
	t.cachedPorts = ports
	t.mu.Unlock()
	return map[string]any{"ports": ports}, nil
}
