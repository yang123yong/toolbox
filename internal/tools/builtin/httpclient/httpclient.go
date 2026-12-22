package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
	"toolbox/internal/tools"
)

const (
	ID   = "http-client"
	Name = "HTTP 调试"
)

// HTTPClientTool 实现 tools.Tool 接口。
type HTTPClientTool struct {
	mu      sync.Mutex
	cancels map[string]context.CancelFunc
}

// New 创建一个 HTTPClientTool 实例。
func New() *HTTPClientTool {
	return &HTTPClientTool{
		cancels: make(map[string]context.CancelFunc),
	}
}

func (t *HTTPClientTool) Info() tools.Info {
	return tools.Info{
		ID:          ID,
		Name:        Name,
		Description: "高颜值 HTTP 接口请求调试工具，支持多项目多环境、树状目录管理、cURL 导入导出、时序耗时分析",
		Category:    tools.CatCommunication,
		Order:       40,
		Runtime:     tools.RuntimeBackend,
		Keywords:    []string{"http", "api", "rest", "curl", "request", "debug", "接口调试", "网络请求"},
		Tags:        []string{"网络", "接口", "调试"},
		DocPath:     "docs/HTTP接口调试使用说明.md",
	}
}

func (t *HTTPClientTool) Run(ctx context.Context, payloadStr string) (any, error) {
	if strings.TrimSpace(payloadStr) == "" {
		return nil, fmt.Errorf("请求参数不能为空")
	}
	var payload RequestPayload
	if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
		return nil, fmt.Errorf("解析请求参数失败: %w", err)
	}

	if payload.Action == "cancel" {
		t.cancelRequest(payload.RequestID)
		return map[string]any{"ok": true, "canceled": true}, nil
	}

	reqCtx, cancel := context.WithCancel(ctx)
	reqID := payload.RequestID
	if reqID == "" {
		reqID = fmt.Sprintf("req_%d", time.Now().UnixNano())
	}
	t.registerCancel(reqID, cancel)
	defer t.unregisterCancel(reqID)

	return executeHTTPRequest(reqCtx, payload)
}

func (t *HTTPClientTool) registerCancel(id string, cancel context.CancelFunc) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cancels[id] = cancel
}

func (t *HTTPClientTool) unregisterCancel(id string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.cancels, id)
}

func (t *HTTPClientTool) cancelRequest(id string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if id != "" {
		if cancel, ok := t.cancels[id]; ok {
			cancel()
			delete(t.cancels, id)
		}
	} else {
		for _, cancel := range t.cancels {
			cancel()
		}
		t.cancels = make(map[string]context.CancelFunc)
	}
}
