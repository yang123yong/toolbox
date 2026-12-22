// Package qrcode 提供「二维码工具」模块：
//   - 二维码生成：把文本、网址、WiFi 配置等编码为二维码图片并下载
//   - 二维码解析：上传、拖拽或粘贴图片识别二维码内容
//
// 生成与识别均在浏览器端本地完成（纯前端执行），不依赖网络与后端计算。
package qrcode

import (
	"context"
	"fmt"

	"toolbox/internal/tools"
)

const ToolID = "qrcode"

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "二维码工具",
		Description: "二维码生成与解析：文本/链接生成二维码图片并下载，上传、拖拽或粘贴图片识别二维码内容",
		Category:    tools.CatConvert,
		Tags:        []string{"二维码", "qrcode", "qr", "生成", "解析", "识别"},
		Keywords: []string{
			"二维码", "qrcode", "qr", "qr码", "生成二维码", "二维码生成",
			"识别二维码", "解析二维码", "扫码", "条码",
		},
		Icon:     "qrcode",
		Order:    35,
		Runtime:  tools.RuntimeFrontend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/二维码工具使用说明.md",
		Degraded: "纯前端离线生成与识别，无需联网",
	}
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	return nil, fmt.Errorf("二维码生成与解析在浏览器端本地完成，无需后端计算")
}
