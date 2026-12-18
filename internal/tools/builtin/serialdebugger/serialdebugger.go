// Package serialdebugger serialdebugger.go: 串口调试工具核心入口与请求路由调度。
package serialdebugger

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"toolbox/internal/tools"

	"go.bug.st/serial"
)

// Tool 串口调试工具实现
type Tool struct {
	mu              sync.RWMutex
	portLifecycleMu sync.Mutex // 串行化串口 open / close，避免关闭过程中并发打开泄漏句柄
	openSeq         atomic.Int64
	port            serial.Port
	connected       bool
	dtr             bool
	rts             bool
	config          PortConfig
	stopChan        chan struct{}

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

// Close 在应用或窗口退出时关闭已打开的串口句柄，释放系统 COM 口资源。
func (t *Tool) Close() error {
	_, err := t.handleClose()
	return err
}

// Info 返回串口调试工具的元数据
func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "串口调试工具",
		Description: "串口 (COM/RS232/RS485) 通信调试，支持端口扫描、波特率设置、数据收发与 HEX 格式切换",
		Category:    tools.CatCommunication,
		Order:       10,
		Stage:       tools.StageStable,
		Runtime:     tools.RuntimeBackend,
		Icon:        "plug",
		Keywords:    []string{"串口", "serial", "com", "rs232", "rs485", "ttl", "波特率", "uart"},
		Tags:        []string{"硬件", "嵌入式", "协议调试"},
		Version:     "1.0.0",
		DocPath:     "docs/串口调试工具使用说明.md",
	}
}

// Run 执行请求分发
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
		return t.handleGetPorts()
	case ActionOpen:
		return t.handleOpen(req)
	case ActionClose:
		return t.handleClose()
	case ActionSend:
		return t.handleSend(req)
	case ActionClearLogs:
		return t.handleClearLogs()
	case ActionResetCount:
		return t.handleResetCounts()
	case ActionSetDTR:
		return t.handleSetDTR(req)
	case ActionSetRTS:
		return t.handleSetRTS(req)
	case ActionStatus:
		return t.getOverallStatusSince(req.SinceLogID), nil
	default:
		return nil, fmt.Errorf("未知操作类型: %s", action)
	}
}
