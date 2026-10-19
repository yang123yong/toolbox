// Package licenseissuer licenseissuer.go: 商业软件离线授权签发核心入口与请求路由调度器
package licenseissuer

import (
	"context"
	"encoding/json"
	"fmt"

	"toolbox/internal/tools"
)

type Tool struct{}

func New() *Tool {
	return &Tool{}
}

func (t *Tool) ID() string {
	return ToolID
}

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "授权签发工具",
		Description: "商业软件离线许可证签发与密钥生成工具：支持按客户名称、机器码绑定、有效期天数或永久授权一键签发 Ed25519 签名许可证，支持导出 .lic 文件或一键复制。",
		Category:    tools.CatCrypto,
		Tags:        []string{"授权", "许可证", "Ed25519", "商业化", "机器码"},
		Keywords:    []string{"授权", "许可证", "license", "lic", "机器码", "签发", "密钥", "ed25519"},
		Icon:        "shield",
		Version:     "1.0.0",
		Order:       20,
		DocPath:     "docs/授权签发工具使用说明.md",
		Runtime:     tools.RuntimeBackend,
		Stage:       tools.StageStable,
	}
}

func (t *Tool) Run(ctx context.Context, payloadStr string) (any, error) {
	var p Payload
	if err := json.Unmarshal([]byte(payloadStr), &p); err != nil {
		return nil, fmt.Errorf("解析请求参数失败: %w", err)
	}

	switch p.Action {
	case ActionGetCurMachine:
		return handleGetCurMachine()

	case ActionGetBuiltinKey, "get-master-key":
		return handleGetBuiltinKey()

	case ActionKeygen:
		return handleKeygen()

	case ActionIssue:
		return handleIssue(&p)

	case ActionApplyToSelf:
		return handleApplyToSelf(&p)

	case ActionSaveFile:
		return handleSaveFile(ctx, &p)

	default:
		return nil, fmt.Errorf("未知指令 action: %s", p.Action)
	}
}
