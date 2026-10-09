package license

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// BuiltinPublicKeyBase64 是客户端内置的 Ed25519 验签公钥
const BuiltinPublicKeyBase64 = "bRvVZb/9v8QhG2Yac8sm+Vu8VoqDSiwKvvi1iXYwf7M="

// BuiltinPrivateKeyBase64 是默认签发主私钥（与内置公钥配对）
const BuiltinPrivateKeyBase64 = "8nULY6vtmxxgRtBIVS7mPZzTbc+xf1JRLyp8Zmfj+uVtG9Vlv/2/xCEbZhpzyyb5W7xWioNKLAq++LWJdjB/sw=="

// LicenseData 授权凭证内容
type LicenseData struct {
	LicenseID   string `json:"licenseId"`
	Customer    string `json:"customer"`
	MachineID   string `json:"machineId"`
	IssuedAt    string `json:"issuedAt"`
	ExpireAt    string `json:"expireAt"`
	IsPermanent bool   `json:"isPermanent"`
	Tier        string `json:"tier"`
	MaxVersion  string `json:"maxVersion"`
}

// LicenseFile .lic 授权文件格式
type LicenseFile struct {
	Header    string `json:"header"`
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
}

// VerifyLicenseRaw 对原始授权文件文本进行公钥数字签名验证与有效性校验
func VerifyLicenseRaw(rawContent string, currentMachineID string) (*LicenseData, error) {
	cleanContent := strings.TrimSpace(rawContent)
	if cleanContent == "" {
		return nil, fmt.Errorf("授权文件内容为空")
	}

	var licFile LicenseFile
	if err := json.Unmarshal([]byte(cleanContent), &licFile); err != nil {
		return nil, fmt.Errorf("无效的许可证文件格式 (JSON 解析失败): %w", err)
	}

	if licFile.Header != "TOOLBOX-COMMERCIAL-LICENSE-V1" {
		return nil, fmt.Errorf("不支持的许可证版本或文件头: %s", licFile.Header)
	}

	payloadBytes, err := base64.StdEncoding.DecodeString(licFile.Payload)
	if err != nil {
		return nil, fmt.Errorf("许可证载荷解码失败: %w", err)
	}

	sigBytes, err := base64.StdEncoding.DecodeString(licFile.Signature)
	if err != nil {
		return nil, fmt.Errorf("许可证签名解码失败: %w", err)
	}

	pubKeyBytes, err := base64.StdEncoding.DecodeString(BuiltinPublicKeyBase64)
	if err != nil || len(pubKeyBytes) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("内置验签公钥异常")
	}

	// 1. 严格使用 Ed25519 公钥验证数字签名防伪
	if !ed25519.Verify(ed25519.PublicKey(pubKeyBytes), payloadBytes, sigBytes) {
		return nil, fmt.Errorf("许可证签名验证失败：文件可能已被篡改或由非官方私钥签发")
	}

	// 2. 解析明文载荷
	var data LicenseData
	if err := json.Unmarshal(payloadBytes, &data); err != nil {
		return nil, fmt.Errorf("解析凭证主体失败: %w", err)
	}

	// 3. 校验机器码绑定
	if data.MachineID != "*" && strings.ToUpper(strings.TrimSpace(data.MachineID)) != strings.ToUpper(strings.TrimSpace(currentMachineID)) {
		return nil, fmt.Errorf("机器码不匹配：该许可证绑定设备为 [%s]，本机机器码为 [%s]", data.MachineID, currentMachineID)
	}

	// 4. 校验有效期
	if !data.IsPermanent && data.ExpireAt != "permanent" {
		expireTime, err := time.Parse(time.RFC3339, data.ExpireAt)
		if err != nil {
			return nil, fmt.Errorf("许可证有效期限格式异常: %s", data.ExpireAt)
		}
		if time.Now().After(expireTime) {
			return nil, fmt.Errorf("许可证已于 %s 到期，请联系管理员续期", expireTime.Format("2006-01-02 15:04:05"))
		}
	}

	return &data, nil
}

// GenerateKeyPair 生成一套全新的 Ed25519 公私钥对（返回 Base64 编码字符串）
func GenerateKeyPair() (pubKeyBase64, privKeyBase64 string, err error) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		return "", "", fmt.Errorf("生成密钥对失败: %w", err)
	}
	return base64.StdEncoding.EncodeToString(pub), base64.StdEncoding.EncodeToString(priv), nil
}

// SignLicense 使用指定 Ed25519 私钥为载荷签名，输出 LicenseFile 结构体与缩进格式的 JSON 字符串
func SignLicense(privKeyBase64 string, data LicenseData) (*LicenseFile, string, error) {
	keyStr := strings.TrimSpace(privKeyBase64)
	if keyStr == "" {
		keyStr = BuiltinPrivateKeyBase64
	}

	privBytes, err := base64.StdEncoding.DecodeString(keyStr)
	if err != nil || len(privBytes) != ed25519.PrivateKeySize {
		return nil, "", fmt.Errorf("无效的 Ed25519 64字节私钥 (Base64 解码异常)")
	}

	payloadRaw, err := json.Marshal(data)
	if err != nil {
		return nil, "", fmt.Errorf("序列化载荷数据失败: %w", err)
	}

	sigBytes := ed25519.Sign(ed25519.PrivateKey(privBytes), payloadRaw)

	licFile := &LicenseFile{
		Header:    "TOOLBOX-COMMERCIAL-LICENSE-V1",
		Payload:   base64.StdEncoding.EncodeToString(payloadRaw),
		Signature: base64.StdEncoding.EncodeToString(sigBytes),
	}

	jsonBytes, err := json.MarshalIndent(licFile, "", "  ")
	if err != nil {
		return nil, "", fmt.Errorf("格式化输出许可证失败: %w", err)
	}

	return licFile, string(jsonBytes), nil
}
