// Package licenseissuer issue.go: 许可证参数校验、Ed25519签名生成、本机激活与文件保存逻辑
package licenseissuer

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"toolbox/internal/license"
)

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
