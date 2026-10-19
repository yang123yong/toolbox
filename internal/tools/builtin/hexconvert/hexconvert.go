// Package hexconvert hexconvert.go: Hex 进制转换核心入口与请求路由调度。
package hexconvert

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"toolbox/internal/tools"
)

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "Hex 进制转换",
		Description: "16进制/大小端数值转换、Base64与Hex互转、字符串与Hex编解码及多进制换算",
		Category:    tools.CatConvert, // 归入「转换与格式化」分类
		Tags:        []string{"Hex", "16进制", "大小端", "Base64", "进制转换", "浮点数", "字节序", "编解码"},
		Keywords: []string{
			"hex", "base64", "byte", "endian", "大小端", "16进制", "二进制", "十进制",
			"float32", "float64", "int32", "gbk", "utf8", "ascii", "crc", "checksum",
		},
		Icon:     "shuffle",
		Order:    10,
		Runtime:  tools.RuntimeHybrid,
		Stage:    tools.StageStable,
		DocPath:  "docs/Hex进制转换使用说明.md",
		Version:  "1.0.0",
		Degraded: "纯本地算法，完全离线单机可用",
	}
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var req RequestPayload
	if strings.TrimSpace(payload) != "" {
		if err := json.Unmarshal([]byte(payload), &req); err != nil {
			return nil, fmt.Errorf("解析请求参数失败: %w", err)
		}
	}

	switch req.Action {
	case ActionHexToNum:
		return handleHexToNum(req.Hex, req.Endian)
	case ActionNumToHex:
		return handleNumToHex(req.Number, req.NumType)
	case ActionBase64ToHex:
		return handleBase64ToHex(req.Base64)
	case ActionHexToBase64:
		return handleHexToBase64(req.Hex)
	case ActionStrToHex:
		return handleStrToHex(req.Text, req.Encoding)
	case ActionHexToStr:
		return handleHexToStr(req.Hex, req.Encoding)
	case ActionRadixConvert:
		return handleRadixConvert(req.RadixVal, req.FromBase)
	default:
		return nil, fmt.Errorf("未知操作: %s", req.Action)
	}
}
