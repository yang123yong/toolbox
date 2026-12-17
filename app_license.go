package main

import (
	"toolbox/internal/applog"
	"toolbox/internal/license"
)

// GetLicenseStatus 返回当前软件许可证状态（激活状态、试用剩余天数、机器码等）
func (a *App) GetLicenseStatus() license.LicenseStatus {
	return license.Default().GetStatus()
}

// ImportLicense 导入并验证 .lic 许可证文件内容
func (a *App) ImportLicense(content string) (license.LicenseStatus, error) {
	status, err := license.Default().ImportLicense(content)
	if err != nil {
		applog.Warn("导入许可证失败", "err", err.Error())
		return status, err
	}
	applog.Info("导入许可证成功",
		"licenseId", status.LicenseID,
		"customer", status.Customer,
		"state", status.State,
	)
	return status, nil
}

// RemoveLicense 清除当前已安装的许可证（重置为试用或未激活）
func (a *App) RemoveLicense() license.LicenseStatus {
	status := license.Default().RemoveLicense()
	applog.Info("已移除许可证", "state", status.State)
	return status
}
