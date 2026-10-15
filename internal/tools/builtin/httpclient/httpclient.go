package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"toolbox/internal/tools"
)

const (
	ID   = "http-client"
	Name = "HTTP 调试 (Apifox)"
)

// HTTPClientTool 实现 tools.Tool 接口。
type HTTPClientTool struct{}

// New 创建一个 HTTPClientTool 实例。
func New() *HTTPClientTool {
	return &HTTPClientTool{}
}

func (t *HTTPClientTool) Info() tools.Info {
	return tools.Info{
		ID:          ID,
		Name:        Name,
		Description: "仿 Apifox 高颜值 HTTP 接口请求调试工具，支持多项目多环境、树状目录管理、cURL 导入导出、时序耗时分析",
		Category:    tools.CatCommunication,
		Order:       82,
		Runtime:     tools.RuntimeBackend,
		Keywords:    []string{"http", "api", "rest", "apifox", "postman", "curl", "request", "debug", "接口调试", "网络请求"},
		Tags:        []string{"网络", "接口", "调试", "Apifox"},
	}
}

func (t *HTTPClientTool) Run(ctx context.Context, payloadStr string) (any, error) {
	var payload RequestPayload
	if err := json.Unmarshal([]byte(payloadStr), &payload); err != nil {
		return nil, fmt.Errorf("解析请求参数失败: %w", err)
	}

	return executeHTTPRequest(ctx, payload)
}
