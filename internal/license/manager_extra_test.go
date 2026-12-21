package license

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestManager(t *testing.T) *Manager {
	t.Helper()
	dir := t.TempDir()
	return &Manager{
		dataDir:   dir,
		machineID: "TBX-TEST-0000-0000-0000",
		stateFile: filepath.Join(dir, "trial_record.dat"),
		licFile:   filepath.Join(dir, "license.lic"),
	}
}

func TestManagerTrialLifecycle(t *testing.T) {
	m := newTestManager(t)
	m.loadAndCheck()
	if m.isTampered {
		t.Fatal("首次运行不应判定篡改")
	}
	if _, err := os.Stat(m.stateFile); err != nil {
		t.Fatalf("首次运行应写入试用记录: %v", err)
	}
	status := m.GetStatus()
	if status.State != StateTrial || !status.CanUse || status.TrialDaysLeft != TrialDurationDays {
		t.Fatalf("首次运行试用状态异常: %+v", status)
	}
	if status.MachineID != m.machineID || status.ExpireAt == "" {
		t.Fatalf("试用状态字段缺失: %+v", status)
	}

	// 第二次加载应校验签名并递增运行次数
	m2 := newTestManager(t)
	m2.dataDir = m.dataDir
	m2.stateFile = m.stateFile
	m2.licFile = m.licFile
	m2.machineID = m.machineID
	m2.loadAndCheck()
	if m2.isTampered {
		t.Fatal("合法试用记录不应判定篡改")
	}
	var rec trialRecord
	raw, err := os.ReadFile(m.stateFile)
	if err != nil {
		t.Fatalf("读取试用记录失败: %v", err)
	}
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatalf("解析试用记录失败: %v", err)
	}
	if rec.RunCount != 2 {
		t.Fatalf("运行次数应递增到 2，实际 %d", rec.RunCount)
	}
}

func TestManagerTamperedAndExpiredTrial(t *testing.T) {
	// 1. 非法 JSON
	m := newTestManager(t)
	if err := os.WriteFile(m.stateFile, []byte("{bad"), 0600); err != nil {
		t.Fatalf("写入损坏记录失败: %v", err)
	}
	m.loadAndCheck()
	if !m.isTampered || m.GetStatus().State != StateTampered || m.GetStatus().CanUse {
		t.Fatalf("损坏试用记录应判定篡改: %+v", m.GetStatus())
	}

	// 2. 校验和不匹配
	m = newTestManager(t)
	now := time.Now()
	rec := trialRecord{FirstRunUnix: now.Add(-time.Hour).Unix(), LastRunUnix: now.Unix(), RunCount: 3, Checksum: "deadbeef"}
	raw, _ := json.Marshal(rec)
	_ = os.WriteFile(m.stateFile, raw, 0600)
	m.loadAndCheck()
	if !m.isTampered || m.GetStatus().State != StateTampered {
		t.Fatalf("校验和不匹配应判定篡改: %+v", m.GetStatus())
	}

	// 3. 时钟回退超过 2 小时
	m = newTestManager(t)
	future := now.Add(3 * time.Hour).Unix()
	rec = trialRecord{
		FirstRunUnix: now.Add(-48 * time.Hour).Unix(),
		LastRunUnix:  future,
		RunCount:     4,
		Checksum:     m.calcChecksum(now.Add(-48*time.Hour).Unix(), future, 4),
	}
	raw, _ = json.Marshal(rec)
	_ = os.WriteFile(m.stateFile, raw, 0600)
	m.loadAndCheck()
	if !m.isTampered || m.GetStatus().State != StateTampered {
		t.Fatalf("时钟回退应判定篡改: %+v", m.GetStatus())
	}

	// 4. 试用到期
	m = newTestManager(t)
	m.firstRun = now.Add(-time.Duration(TrialDurationDays+1) * 24 * time.Hour)
	expired := m.GetStatus()
	if expired.State != StateExpired || expired.CanUse || expired.TrialDaysLeft != 0 {
		t.Fatalf("试用到期状态异常: %+v", expired)
	}
	if !strings.Contains(expired.Message, "14 天") {
		t.Fatalf("到期提示文案异常: %q", expired.Message)
	}

	// 5. 临近到期仍剩 1 天
	m.firstRun = now.Add(-(time.Duration(TrialDurationDays)*24*time.Hour - time.Hour))
	near := m.GetStatus()
	if near.State != StateTrial || near.TrialDaysLeft != 1 {
		t.Fatalf("临近到期应剩 1 天: %+v", near)
	}
}

func TestManagerImportRemoveLicense(t *testing.T) {
	m := newTestManager(t)
	m.loadAndCheck()
	if _, err := os.Stat(m.licFile); err == nil {
		t.Fatal("初始不应存在许可证文件")
	}

	_, raw, err := SignLicense("", LicenseData{
		LicenseID: "LIC-IMPORT-001",
		Customer:  "测试客户",
		MachineID: m.machineID,
		IssuedAt:  time.Now().Format(time.RFC3339),
		ExpireAt:  time.Now().AddDate(1, 0, 0).Format(time.RFC3339),
		Tier:      "enterprise",
	})
	if err != nil {
		t.Fatalf("签发测试许可证失败: %v", err)
	}
	status, err := m.ImportLicense(raw)
	if err != nil {
		t.Fatalf("导入许可证失败: %v", err)
	}
	if status.State != StateLicensed || !status.CanUse || status.Customer != "测试客户" || status.Tier != "enterprise" {
		t.Fatalf("导入后授权状态异常: %+v", status)
	}
	if status.IsPermanent || status.ExpireAt == "永久有效" {
		t.Fatalf("限期授权不应标记永久: %+v", status)
	}
	if _, err := os.Stat(m.licFile); err != nil {
		t.Fatalf("导入后应写入许可证文件: %v", err)
	}

	// 导入无效许可证不应覆盖当前状态
	if _, err := m.ImportLicense("not-a-license"); err == nil {
		t.Fatal("无效许可证应导入失败")
	}
	if m.GetStatus().State != StateLicensed {
		t.Fatal("无效导入后应保留原有授权")
	}

	// 永久授权
	_, permRaw, err := SignLicense("", LicenseData{
		LicenseID:   "LIC-PERM-001",
		Customer:    "永久客户",
		MachineID:   "*",
		ExpireAt:    "permanent",
		IsPermanent: true,
		Tier:        "ultimate",
	})
	if err != nil {
		t.Fatalf("签发永久许可证失败: %v", err)
	}
	status, err = m.ImportLicense(permRaw)
	if err != nil {
		t.Fatalf("导入永久许可证失败: %v", err)
	}
	if status.State != StateLicensed || !status.IsPermanent || status.ExpireAt != "永久有效" {
		t.Fatalf("永久授权状态异常: %+v", status)
	}

	// 移除授权后恢复试用态
	status = m.RemoveLicense()
	if status.State != StateTrial || !status.CanUse {
		t.Fatalf("移除授权后应恢复试用态: %+v", status)
	}
	if _, err := os.Stat(m.licFile); err == nil {
		t.Fatal("移除授权后应删除许可证文件")
	}

	// 已过期的授权文件在 loadAndCheck 时不会被激活
	_, expiredRaw, err := SignLicense("", LicenseData{
		LicenseID: "LIC-EXPIRED-001",
		Customer:  "过期客户",
		MachineID: "*",
		ExpireAt:  time.Now().Add(-time.Hour).Format(time.RFC3339),
	})
	if err != nil {
		t.Fatalf("签发过期许可证失败: %v", err)
	}
	_ = os.WriteFile(m.licFile, []byte(expiredRaw), 0644)
	m2 := newTestManager(t)
	m2.dataDir = m.dataDir
	m2.stateFile = m.stateFile
	m2.licFile = m.licFile
	m2.machineID = m.machineID
	m2.loadAndCheck()
	if m2.activeLic != nil {
		t.Fatal("过期许可证不应被激活")
	}
}

func TestVerifyLicenseRawErrorBranches(t *testing.T) {
	if _, err := VerifyLicenseRaw("", "id"); err == nil {
		t.Fatal("空内容应报错")
	}
	if _, err := VerifyLicenseRaw("not-json", "id"); err == nil {
		t.Fatal("非法 JSON 应报错")
	}
	if _, err := VerifyLicenseRaw(`{"header":"WRONG"}`, "id"); err == nil {
		t.Fatal("错误文件头应报错")
	}

	// 使用内置私钥签发，再破坏各个字段
	privKeyBytes, _ := base64.StdEncoding.DecodeString(BuiltinPrivateKeyBase64)
	signRaw := func(data LicenseData) string {
		payload, _ := json.Marshal(data)
		sig := ed25519.Sign(ed25519.PrivateKey(privKeyBytes), payload)
		file := LicenseFile{
			Header:    "TOOLBOX-COMMERCIAL-LICENSE-V1",
			Payload:   base64.StdEncoding.EncodeToString(payload),
			Signature: base64.StdEncoding.EncodeToString(sig),
		}
		b, _ := json.Marshal(file)
		return string(b)
	}

	if _, err := VerifyLicenseRaw(`{"header":"TOOLBOX-COMMERCIAL-LICENSE-V1","payload":"!!!","signature":"!!!"}`, "id"); err == nil {
		t.Fatal("非法 Base64 应报错")
	}

	// 过期许可证
	expired := signRaw(LicenseData{
		LicenseID: "LIC-EXPIRED",
		MachineID: "*",
		ExpireAt:  time.Now().Add(-time.Hour).Format(time.RFC3339),
	})
	if _, err := VerifyLicenseRaw(expired, "id"); err == nil || !strings.Contains(err.Error(), "到期") {
		t.Fatalf("过期许可证应返回到期错误: %v", err)
	}

	// 有效期格式错误
	badExpire := signRaw(LicenseData{
		LicenseID: "LIC-BAD-EXPIRE",
		MachineID: "*",
		ExpireAt:  "2026-01-01",
	})
	if _, err := VerifyLicenseRaw(badExpire, "id"); err == nil || !strings.Contains(err.Error(), "有效期限格式异常") {
		t.Fatalf("有效期格式错误应报错: %v", err)
	}

	// 机器码大小写/空白不敏感匹配
	bound := signRaw(LicenseData{
		LicenseID: "LIC-BOUND",
		MachineID: " tbx-test-0000-0000-0000 ",
		ExpireAt:  "permanent",
	})
	if _, err := VerifyLicenseRaw(bound, "TBX-TEST-0000-0000-0000"); err != nil {
		t.Fatalf("机器码应大小写与空白不敏感: %v", err)
	}
	if _, err := VerifyLicenseRaw(bound, "TBX-OTHER-0000-0000-0000"); err == nil {
		t.Fatal("机器码不匹配应报错")
	}

	// 有效期字段为 permanent 但未标记 IsPermanent 时仍视为永久
	permByExpire := signRaw(LicenseData{
		LicenseID: "LIC-PERM-TEXT",
		MachineID: "*",
		ExpireAt:  "permanent",
	})
	if data, err := VerifyLicenseRaw(permByExpire, "id"); err != nil || data == nil {
		t.Fatalf("ExpireAt=permanent 应通过校验: %v", err)
	}
}

func TestSignLicenseAndKeyPair(t *testing.T) {
	pubB64, privB64, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair 失败: %v", err)
	}
	pub, err := base64.StdEncoding.DecodeString(pubB64)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		t.Fatalf("公钥格式异常: len=%d err=%v", len(pub), err)
	}
	priv, err := base64.StdEncoding.DecodeString(privB64)
	if err != nil || len(priv) != ed25519.PrivateKeySize {
		t.Fatalf("私钥格式异常: len=%d err=%v", len(priv), err)
	}

	data := LicenseData{
		LicenseID:   "LIC-CUSTOM-KEY",
		Customer:    "自定义密钥客户",
		MachineID:   "*",
		ExpireAt:    "permanent",
		IsPermanent: true,
	}
	file, raw, err := SignLicense(privB64, data)
	if err != nil {
		t.Fatalf("SignLicense 失败: %v", err)
	}
	if file.Header != "TOOLBOX-COMMERCIAL-LICENSE-V1" || raw == "" {
		t.Fatalf("签发结果异常: %+v", file)
	}
	// 自定义私钥签发的许可证不匹配内置公钥
	if _, err := VerifyLicenseRaw(raw, "id"); err == nil {
		t.Fatal("非内置私钥签发的许可证不应通过内置公钥校验")
	}

	if _, _, err := SignLicense("invalid-base64", data); err == nil {
		t.Fatal("非法私钥应报错")
	}
	if _, _, err := SignLicense("", data); err != nil {
		t.Fatalf("空私钥应回退内置私钥: %v", err)
	}
}

func TestDefaultManagerSingletonAndChecksum(t *testing.T) {
	m1 := Default()
	m2 := Default()
	if m1 != m2 {
		t.Fatal("Default 应返回同一单例")
	}
	if m1.GetStatus().MachineID == "" {
		t.Fatal("默认管理器机器码不应为空")
	}

	m := newTestManager(t)
	a := m.calcChecksum(1, 2, 3)
	b := m.calcChecksum(1, 2, 3)
	if a != b {
		t.Fatal("校验和应稳定可复现")
	}
	if a == m.calcChecksum(1, 2, 4) {
		t.Fatal("运行次数变化应影响校验和")
	}
	m.machineID = "TBX-OTHER"
	if a == m.calcChecksum(1, 2, 3) {
		t.Fatal("机器码变化应影响校验和")
	}
}
