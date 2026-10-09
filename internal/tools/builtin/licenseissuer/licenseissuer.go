// Package licenseissuer 提供商业软件离线授权签发与密钥管理工具模块：
//   - 填入客户名称、绑定目标机器码（或 * 通用）、选择有效期或永久授权，一键生成 Ed25519 签名许可证
//   - 支持在线下载 .lic 授权文件、一键复制授权 JSON 代码
//   - 支持生成全新的 Ed25519 根密钥对（Public Key / Private Key）
//   - 支持一键将生成的授权凭证直接应用并激活本机（方便开发与自测）
package licenseissuer

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"toolbox/internal/license"
	"toolbox/internal/tools"
)

const ToolID = "license-issuer"

const (
	ActionIssue         = "issue"
	ActionKeygen        = "keygen"
	ActionGetCurMachine = "get-current-machine"
	ActionGetBuiltinKey = "get-builtin-key"
	ActionApplyToSelf   = "apply-to-self"
	ActionSaveFile      = "save-file"
)

type Payload struct {
	Action      string `json:"action"`
	Customer    string `json:"customer,omitempty"`
	MachineID   string `json:"machineId,omitempty"`
	Days        int    `json:"days,omitempty"`
	IsPermanent bool   `json:"isPermanent,omitempty"`
	Tier        string `json:"tier,omitempty"`
	MaxVersion  string `json:"maxVersion,omitempty"`
	PrivateKey  string `json:"privateKey,omitempty"`
	LicContent  string `json:"licContent,omitempty"`
	FileName    string `json:"fileName,omitempty"`
}

type IssueResult struct {
	LicenseID       string `json:"licenseId"`
	Customer        string `json:"customer"`
	MachineID       string `json:"machineId"`
	IssuedAt        string `json:"issuedAt"`
	ExpireAt        string `json:"expireAt"`
	IsPermanent     bool   `json:"isPermanent"`
	Tier            string `json:"tier"`
	RawJSON         string `json:"rawJson"`
	PayloadBase64   string `json:"payloadBase64"`
	SignatureBase64 string `json:"signatureBase64"`
}

type KeygenResult struct {
	PublicKey  string `json:"publicKey"`
	PrivateKey string `json:"privateKey"`
}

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
		return map[string]string{
			"machineId": license.GetMachineID(),
		}, nil

	case ActionGetBuiltinKey, "get-master-key":
		return map[string]string{
			"publicKey":  license.BuiltinPublicKeyBase64,
			"privateKey": license.BuiltinPrivateKeyBase64,
			"machineId":  license.GetMachineID(),
		}, nil

	case ActionKeygen:
		pub, priv, err := license.GenerateKeyPair()
		if err != nil {
			return nil, err
		}
		return KeygenResult{
			PublicKey:  pub,
			PrivateKey: priv,
		}, nil

	case ActionIssue:
		customer := strings.TrimSpace(p.Customer)
		if customer == "" {
			customer = "商业授权用户"
		}

		machineID := strings.TrimSpace(p.MachineID)
		if machineID == "" {
			machineID = "*"
		}

		tier := strings.TrimSpace(p.Tier)
		if tier == "" {
			tier = "enterprise"
		}

		maxVersion := strings.TrimSpace(p.MaxVersion)
		if maxVersion == "" {
			maxVersion = "*"
		}

		now := time.Now()
		rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
		licenseID := fmt.Sprintf("LIC-%s-%04d", now.Format("20060102"), rnd.Intn(9000)+1000)

		expireAtStr := "permanent"
		if !p.IsPermanent {
			days := p.Days
			if days <= 0 {
				days = 365
			}
			expireAtStr = now.AddDate(0, 0, days).Format(time.RFC3339)
		}

		licData := license.LicenseData{
			LicenseID:   licenseID,
			Customer:    customer,
			MachineID:   machineID,
			IssuedAt:    now.Format(time.RFC3339),
			ExpireAt:    expireAtStr,
			IsPermanent: p.IsPermanent,
			Tier:        tier,
			MaxVersion:  maxVersion,
		}

		fileObj, rawJSON, err := license.SignLicense(p.PrivateKey, licData)
		if err != nil {
			return nil, fmt.Errorf("生成签名许可证失败: %w", err)
		}

		return IssueResult{
			LicenseID:       licenseID,
			Customer:        customer,
			MachineID:       machineID,
			IssuedAt:        licData.IssuedAt,
			ExpireAt:        licData.ExpireAt,
			IsPermanent:     licData.IsPermanent,
			Tier:            licData.Tier,
			RawJSON:         rawJSON,
			PayloadBase64:   fileObj.Payload,
			SignatureBase64: fileObj.Signature,
		}, nil

	case ActionApplyToSelf:
		if strings.TrimSpace(p.LicContent) == "" {
			return nil, fmt.Errorf("许可证内容为空")
		}
		status, err := license.Default().ImportLicense(p.LicContent)
		if err != nil {
			return nil, fmt.Errorf("本机激活失败: %w", err)
		}
		return status, nil

	case ActionSaveFile:
		content := strings.TrimSpace(p.LicContent)
		if content == "" {
			return nil, fmt.Errorf("无有效保存内容")
		}

		defaultFileName := strings.TrimSpace(p.FileName)
		if defaultFileName == "" {
			defaultFileName = "toolbox.lic"
		}

		// 优先弹出系统原生保存文件对话框
		var savePath string
		if ctx != nil {
			var err error
			savePath, err = wailsRuntime.SaveFileDialog(ctx, wailsRuntime.SaveDialogOptions{
				DefaultFilename: defaultFileName,
				Title:           "保存许可证授权文件",
				Filters: []wailsRuntime.FileFilter{
					{DisplayName: "许可证文件 (*.lic)", Pattern: "*.lic"},
					{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
				},
			})
			if err != nil {
				return nil, fmt.Errorf("调用保存对话框失败: %w", err)
			}
		}

		// 用户取消
		if savePath == "" {
			return map[string]any{"cancelled": true}, nil
		}

		if err := os.WriteFile(savePath, []byte(content), 0644); err != nil {
			return nil, fmt.Errorf("写入文件失败: %w", err)
		}

		return map[string]any{
			"cancelled": false,
			"path":      savePath,
			"fileName":  filepath.Base(savePath),
		}, nil

	default:
		return nil, fmt.Errorf("未知指令 action: %s", p.Action)
	}
}
