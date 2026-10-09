package license

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestMachineID(t *testing.T) {
	id := GetMachineID()
	if !strings.HasPrefix(id, "TBX-") {
		t.Fatalf("expected TBX- prefix, got %s", id)
	}
}

func TestVerifyLicense_Valid(t *testing.T) {
	// 1. 生成临时密钥对
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("generate key error: %v", err)
	}

	data := LicenseData{
		LicenseID:   "LIC-TEST-001",
		Customer:    "测试公司",
		MachineID:   "*",
		IssuedAt:    time.Now().Format(time.RFC3339),
		ExpireAt:    time.Now().AddDate(1, 0, 0).Format(time.RFC3339),
		IsPermanent: false,
		Tier:        "enterprise",
		MaxVersion:  "*",
	}

	payloadJSON, _ := json.Marshal(data)
	sig := ed25519.Sign(priv, payloadJSON)

	// 伪装测试：验证使用正确内置公钥
	// 为了验证内置公钥签名流程，我们测试使用真正的 BuiltinPublicKeyBase64
	privKeyBytes, _ := base64.StdEncoding.DecodeString("8nULY6vtmxxgRtBIVS7mPZzTbc+xf1JRLyp8Zmfj+uVtG9Vlv/2/xCEbZhpzyyb5W7xWioNKLAq++LWJdjB/sw==")
	realSig := ed25519.Sign(ed25519.PrivateKey(privKeyBytes), payloadJSON)

	licFile := LicenseFile{
		Header:    "TOOLBOX-COMMERCIAL-LICENSE-V1",
		Payload:   base64.StdEncoding.EncodeToString(payloadJSON),
		Signature: base64.StdEncoding.EncodeToString(realSig),
	}
	licFileBytes, _ := json.Marshal(licFile)

	res, err := VerifyLicenseRaw(string(licFileBytes), "TBX-1122-3344-5566-7788")
	if err != nil {
		t.Fatalf("verify license failed: %v", err)
	}
	if res.Customer != "测试公司" {
		t.Fatalf("expected customer %s, got %s", "测试公司", res.Customer)
	}

	_ = pub
	_ = sig
}

func TestVerifyLicense_MachineMismatch(t *testing.T) {
	privKeyBytes, _ := base64.StdEncoding.DecodeString("8nULY6vtmxxgRtBIVS7mPZzTbc+xf1JRLyp8Zmfj+uVtG9Vlv/2/xCEbZhpzyyb5W7xWioNKLAq++LWJdjB/sw==")

	data := LicenseData{
		LicenseID:   "LIC-TEST-002",
		Customer:    "特定绑定客户",
		MachineID:   "TBX-AAAA-BBBB-CCCC-DDDD",
		IssuedAt:    time.Now().Format(time.RFC3339),
		ExpireAt:    "permanent",
		IsPermanent: true,
	}

	payloadJSON, _ := json.Marshal(data)
	sig := ed25519.Sign(ed25519.PrivateKey(privKeyBytes), payloadJSON)

	licFile := LicenseFile{
		Header:    "TOOLBOX-COMMERCIAL-LICENSE-V1",
		Payload:   base64.StdEncoding.EncodeToString(payloadJSON),
		Signature: base64.StdEncoding.EncodeToString(sig),
	}
	licFileBytes, _ := json.Marshal(licFile)

	// 使用不匹配的机器码验证
	_, err := VerifyLicenseRaw(string(licFileBytes), "TBX-9999-8888-7777-6666")
	if err == nil {
		t.Fatalf("expected machine mismatch error, got nil")
	}
}

func TestVerifyLicense_Tampered(t *testing.T) {
	privKeyBytes, _ := base64.StdEncoding.DecodeString("8nULY6vtmxxgRtBIVS7mPZzTbc+xf1JRLyp8Zmfj+uVtG9Vlv/2/xCEbZhpzyyb5W7xWioNKLAq++LWJdjB/sw==")

	data := LicenseData{
		LicenseID: "LIC-TEST-003",
		Customer:  "原始客户",
		MachineID: "*",
	}
	payloadJSON, _ := json.Marshal(data)
	sig := ed25519.Sign(ed25519.PrivateKey(privKeyBytes), payloadJSON)

	// 篡改 Payload
	tamperedData := LicenseData{
		LicenseID: "LIC-TEST-003",
		Customer:  "篡改者客户",
		MachineID: "*",
	}
	tamperedJSON, _ := json.Marshal(tamperedData)

	licFile := LicenseFile{
		Header:    "TOOLBOX-COMMERCIAL-LICENSE-V1",
		Payload:   base64.StdEncoding.EncodeToString(tamperedJSON),
		Signature: base64.StdEncoding.EncodeToString(sig),
	}
	licFileBytes, _ := json.Marshal(licFile)

	_, err := VerifyLicenseRaw(string(licFileBytes), "TBX-1234")
	if err == nil {
		t.Fatalf("expected signature verification failure for tampered payload, got nil")
	}
}

func TestManager_TrialStatus(t *testing.T) {
	m := Default()
	status := m.GetStatus()
	if status.MachineID == "" {
		t.Fatalf("expected non-empty machine ID")
	}
	if !status.CanUse && status.State == StateTrial {
		t.Fatalf("trial state should allow use")
	}
}
