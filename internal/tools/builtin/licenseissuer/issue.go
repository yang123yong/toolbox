// Package licenseissuer issue.go: 许可证参数校验、Ed25519签名生成、本机激活与文件保存逻辑
package licenseissuer

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"toolbox/internal/license"
)

func nextLicenseRandSuffix() int64 {
	n, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		return time.Now().UnixNano()%9000 + 1000
	}
	return n.Int64() + 1000
}

func handleIssue(p *Payload) (any, error) {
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

	privKey := strings.TrimSpace(p.PrivateKey)
	if p.KeyMode == "custom" && privKey == "" {
		return nil, fmt.Errorf("自定义私钥模式下私钥不能为空，请填写或生成新密钥对")
	}

	now := time.Now()
	licenseID := fmt.Sprintf("LIC-%s-%04d", now.Format("20060102"), nextLicenseRandSuffix())

	expireAtStr := "permanent"
	if !p.IsPermanent {
		if p.Days <= 0 || p.Days > 36500 {
			return nil, fmt.Errorf("指定有限天数时，有效天数必须在 1 到 36500 天之间")
		}
		expireAtStr = now.AddDate(0, 0, p.Days).Format(time.RFC3339)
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

	fileObj, rawJSON, err := license.SignLicense(privKey, licData)
	if err != nil {
		return nil, fmt.Errorf("生成签名许可证失败: %w", err)
	}

	signedByCustom := p.KeyMode == "custom" || (privKey != "" && privKey != license.BuiltinPrivateKeyBase64)

	return IssueResult{
		LicenseID:       licenseID,
		Customer:        customer,
		MachineID:       machineID,
		IssuedAt:        licData.IssuedAt,
		ExpireAt:        licData.ExpireAt,
		IsPermanent:     licData.IsPermanent,
		Tier:            licData.Tier,
		SignedByCustom:  signedByCustom,
		RawJSON:         rawJSON,
		PayloadBase64:   fileObj.Payload,
		SignatureBase64: fileObj.Signature,
	}, nil
}

func handleApplyToSelf(p *Payload) (any, error) {
	if strings.TrimSpace(p.LicContent) == "" {
		return nil, fmt.Errorf("许可证内容为空")
	}
	status, err := license.Default().ImportLicense(p.LicContent)
	if err != nil {
		return nil, fmt.Errorf("本机激活失败: %w", err)
	}
	return status, nil
}

func handleSaveFile(ctx context.Context, p *Payload) (any, error) {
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
}
