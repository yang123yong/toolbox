// portinspector.go: 端口占用排查与管理工具核心入口与 Action 路由调度器
package portinspector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"toolbox/internal/tools"
)

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "端口占用排查",
		Description: "查询本机 TCP/UDP 端口占用状态、监听地址与关联进程 PID，支持按端口或进程名检索，并支持安全结束占用进程",
		Category:    tools.CatNetwork,
		Tags:        []string{"端口", "网络", "系统", "pid", "进程", "netstat", "tcp", "udp"},
		Keywords: []string{
			"端口", "端口占用", "端口排查", "netstat", "kill", "杀进程", "pid",
			"8080", "3306", "tcp", "udp", "listening", "port", "inspector",
		},
		Icon:     "cpu",
		Order:    70,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/端口占用排查使用说明.md",
		Degraded: "本工具仅查询本地网络套接字与进程，离线可完全正常使用",
	}
}

func (t *Tool) Run(ctx context.Context, payloadJSON string) (any, error) {
	if strings.TrimSpace(payloadJSON) == "" {
		return nil, errors.New("参数格式错误: 请求参数不能为空")
	}
	var payload Payload
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		return nil, fmt.Errorf("参数格式错误: %w", err)
	}

	switch payload.Action {
	case ActionListPorts:
		return listPorts(ctx, payload)
	case ActionKillProcess:
		return killProcess(payload.PID)
	case ActionOpenLocation:
		return openLocation(payload.Path, payload.PID)
	case ActionOpenBrowser:
		return openBrowser(payload.URL)
	default:
		return nil, fmt.Errorf("未知操作: %s", payload.Action)
	}
}
