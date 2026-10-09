package license

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	TrialDurationDays = 14
	saltSecret        = "TOOLBOX_SECURE_TRIAL_PEPPER_2026_X9"
)

// State 常量
const (
	StateLicensed = "licensed" // 已获得商业授权
	StateTrial    = "trial"    // 试用中
	StateExpired  = "expired"  // 试用已到期
	StateTampered = "tampered" // 时钟异常/防篡改触发
)

// LicenseStatus 汇总返回给前端展示与权限裁决的状态对象
type LicenseStatus struct {
	State         string `json:"state"`         // "licensed" | "trial" | "expired" | "tampered"
	CanUse        bool   `json:"canUse"`        // 当前是否允许进入/使用工具
	TrialDaysLeft int    `json:"trialDaysLeft"` // 试用剩余天数 (0-14)
	MachineID     string `json:"machineId"`     // 本机唯一机器码
	Customer      string `json:"customer"`      // 授权企业/被授权人
	LicenseID     string `json:"licenseId"`     // 证书编号
	ExpireAt      string `json:"expireAt"`      // 到期日期字符串
	IsPermanent   bool   `json:"isPermanent"`   // 是否为永久有效授权
	Tier          string `json:"tier"`          // 授权版本
	Message       string `json:"message"`       // 状态描述提示文案
}

// trialRecord 本地保存的防篡改试用追踪记录
type trialRecord struct {
	FirstRunUnix int64  `json:"firstRun"`
	LastRunUnix  int64  `json:"lastRun"`
	RunCount     int64  `json:"runCount"`
	Checksum     string `json:"checksum"`
}

// Manager 许可证管理器
type Manager struct {
	mu         sync.Mutex
	dataDir    string
	machineID  string
	stateFile  string
	licFile    string
	activeLic  *LicenseData
	firstRun   time.Time
	lastRun    time.Time
	isTampered bool
}

var (
	defaultManager *Manager
	once           sync.Once
)

// Default 返回全局管理器单例
func Default() *Manager {
	once.Do(func() {
		m := &Manager{
			machineID: GetMachineID(),
		}
		m.initPaths()
		m.loadAndCheck()
		defaultManager = m
	})
	return defaultManager
}

func (m *Manager) initPaths() {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = os.TempDir()
	}
	m.dataDir = filepath.Join(configDir, "Toolbox")
	_ = os.MkdirAll(m.dataDir, 0755)

	m.stateFile = filepath.Join(m.dataDir, "trial_record.dat")
	m.licFile = filepath.Join(m.dataDir, "license.lic")
}

func (m *Manager) calcChecksum(first, last, count int64) string {
	mac := hmac.New(sha256.New, []byte(saltSecret))
	data := fmt.Sprintf("%d:%d:%d:%s", first, last, count, m.machineID)
	mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

// loadAndCheck 加载并检查试用记录与 License
func (m *Manager) loadAndCheck() {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()

	// 1. 尝试读取已保存的 .lic 授权文件
	if licDataBytes, err := os.ReadFile(m.licFile); err == nil {
		if licData, err := VerifyLicenseRaw(string(licDataBytes), m.machineID); err == nil {
			m.activeLic = licData
		}
	}

	// 2. 加载或初始化试用记录
	recBytes, err := os.ReadFile(m.stateFile)
	if err != nil {
		// 首次运行，写入初始记录
		rec := trialRecord{
			FirstRunUnix: now.Unix(),
			LastRunUnix:  now.Unix(),
			RunCount:     1,
			Checksum:     m.calcChecksum(now.Unix(), now.Unix(), 1),
		}
		if data, err := json.Marshal(rec); err == nil {
			_ = os.WriteFile(m.stateFile, data, 0600)
		}
		m.firstRun = now
		m.lastRun = now
		return
	}

	var rec trialRecord
	if err := json.Unmarshal(recBytes, &rec); err != nil {
		m.isTampered = true
		return
	}

	// 校验防篡改签名
	expectedChecksum := m.calcChecksum(rec.FirstRunUnix, rec.LastRunUnix, rec.RunCount)
	if rec.Checksum != expectedChecksum {
		m.isTampered = true
		return
	}

	// 检查时钟是否恶意回退 (超过 2 小时)
	if now.Unix() < rec.LastRunUnix-7200 {
		m.isTampered = true
		return
	}

	m.firstRun = time.Unix(rec.FirstRunUnix, 0)
	m.lastRun = now

	// 持续更新最后运行时间
	rec.LastRunUnix = now.Unix()
	rec.RunCount++
	rec.Checksum = m.calcChecksum(rec.FirstRunUnix, rec.LastRunUnix, rec.RunCount)
	if data, err := json.Marshal(rec); err == nil {
		_ = os.WriteFile(m.stateFile, data, 0600)
	}
}

// GetStatus 获取当前完整的授权状态
func (m *Manager) GetStatus() LicenseStatus {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 1. 如果已导入有效 License
	if m.activeLic != nil {
		// 再次校验是否过期
		if !m.activeLic.IsPermanent && m.activeLic.ExpireAt != "permanent" {
			expireTime, err := time.Parse(time.RFC3339, m.activeLic.ExpireAt)
			if err == nil && time.Now().After(expireTime) {
				return LicenseStatus{
					State:       StateExpired,
					CanUse:      false,
					MachineID:   m.machineID,
					Customer:    m.activeLic.Customer,
					LicenseID:   m.activeLic.LicenseID,
					ExpireAt:    expireTime.Format("2006-01-02 15:04:05"),
					IsPermanent: false,
					Tier:        m.activeLic.Tier,
					Message:     fmt.Sprintf("商业许可证已于 %s 到期，请联系管理员续期", expireTime.Format("2006-01-02")),
				}
			}
		}

		expireStr := "永久有效"
		if !m.activeLic.IsPermanent && m.activeLic.ExpireAt != "permanent" {
			if t, err := time.Parse(time.RFC3339, m.activeLic.ExpireAt); err == nil {
				expireStr = t.Format("2006-01-02")
			}
		}

		return LicenseStatus{
			State:       StateLicensed,
			CanUse:      true,
			MachineID:   m.machineID,
			Customer:    m.activeLic.Customer,
			LicenseID:   m.activeLic.LicenseID,
			ExpireAt:    expireStr,
			IsPermanent: m.activeLic.IsPermanent,
			Tier:        m.activeLic.Tier,
			Message:     "商业授权许可证有效，全功能已激活",
		}
	}

	// 2. 检测到时钟篡改
	if m.isTampered {
		return LicenseStatus{
			State:     StateTampered,
			CanUse:    false,
			MachineID: m.machineID,
			Message:   "检测到系统时间异常或防篡改机制触发，请校准系统时间或导入正式许可证文件",
		}
	}

	// 3. 计算 14 天试用期
	trialTotalDuration := time.Duration(TrialDurationDays) * 24 * time.Hour
	elapsed := time.Since(m.firstRun)

	if elapsed <= trialTotalDuration {
		remSec := (trialTotalDuration - elapsed).Seconds()
		daysLeft := int(math.Ceil(remSec / 86400.0))
		if daysLeft <= 0 {
			daysLeft = 1
		}
		return LicenseStatus{
			State:         StateTrial,
			CanUse:        true,
			TrialDaysLeft: daysLeft,
			MachineID:     m.machineID,
			ExpireAt:      m.firstRun.Add(trialTotalDuration).Format("2006-01-02"),
			Message:       fmt.Sprintf("免费试用期剩余 %d 天，功能完整开放", daysLeft),
		}
	}

	// 4. 试用期已过
	return LicenseStatus{
		State:         StateExpired,
		CanUse:        false,
		TrialDaysLeft: 0,
		MachineID:     m.machineID,
		ExpireAt:      m.firstRun.Add(trialTotalDuration).Format("2006-01-02"),
		Message:       "14 天免费试用期已结束，请导入许可证文件继续使用",
	}
}

// ImportLicense 导入并验证新的许可证内容
func (m *Manager) ImportLicense(rawContent string) (LicenseStatus, error) {
	data, err := VerifyLicenseRaw(rawContent, m.machineID)
	if err != nil {
		return m.GetStatus(), err
	}

	m.mu.Lock()
	m.activeLic = data
	// 保存到持久化磁盘文件
	_ = os.WriteFile(m.licFile, []byte(rawContent), 0644)
	m.mu.Unlock()

	return m.GetStatus(), nil
}

// RemoveLicense 移除当前导入的许可证（恢复试用态）
func (m *Manager) RemoveLicense() LicenseStatus {
	m.mu.Lock()
	m.activeLic = nil
	_ = os.Remove(m.licFile)
	m.mu.Unlock()

	return m.GetStatus()
}
