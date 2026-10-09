// scripts/genlicense/main.go 是管理员专用的许可证签发脚本。
//
// 使用方法：
//
//  1. 生成授权文件（指定客户、绑定机器码、指定有效天数）：
//     go run ./scripts/genlicense -customer "北京某某科技有限公司" -machine "TBX-XXXX-XXXX-XXXX-XXXX" -days 365 -out "toolbox.lic"
//
//  2. 生成永久全机器通用授权文件：
//     go run ./scripts/genlicense -customer "企业通用版" -machine "*" -permanent -out "toolbox_permanent.lic"
//
//  3. 重新生成并打印新的密钥对（若需更换主根密钥）：
//     go run ./scripts/genlicense -keygen
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

// 内置默认签发主私钥（Base64 编码，与客户端内置公钥完全配对）
// 管理员可通过 -keygen 自由生成专属私钥，也可直接使用内置私钥
const DefaultPrivateKeyBase64 = "8nULY6vtmxxgRtBIVS7mPZzTbc+xf1JRLyp8Zmfj+uVtG9Vlv/2/xCEbZhpzyyb5W7xWioNKLAq++LWJdjB/sw=="
const DefaultPublicKeyBase64 = "bRvVZb/9v8QhG2Yac8sm+Vu8VoqDSiwKvvi1iXYwf7M="

// LicenseData 授权凭证结构
type LicenseData struct {
	LicenseID   string `json:"licenseId"`   // 证书唯一编号
	Customer    string `json:"customer"`    // 授权客户/机构名称
	MachineID   string `json:"machineId"`   // 绑定的机器码 ("*" 表示不限制机器)
	IssuedAt    string `json:"issuedAt"`    // 签发时间 ISO8601
	ExpireAt    string `json:"expireAt"`    // 过期时间 ("permanent" 或 ISO8601)
	IsPermanent bool   `json:"isPermanent"` // 是否永久有效
	Tier        string `json:"tier"`        // 授权版本 (standard / enterprise / professional)
	MaxVersion  string `json:"maxVersion"`  // 支持的最高软件版本 ("*" 表示全部)
}

// LicenseFile 最终保存并导入的 .lic 文件数据格式
type LicenseFile struct {
	Header    string `json:"header"`
	Payload   string `json:"payload"`   // JSON LicenseData 的 Base64
	Signature string `json:"signature"` // Ed25519 签名的 Base64
}

func main() {
	var (
		keygenFlag    = flag.Bool("keygen", false, "生成新的公私钥对并打印")
		customerFlag  = flag.String("customer", "Toolbox Enterprise User", "被授权人或客户名称")
		machineFlag   = flag.String("machine", "*", "绑定的目标机器码（若填 * 则允许任意机器）")
		daysFlag      = flag.Int("days", 365, "授权有效期天数（从今天起计算）")
		permanentFlag = flag.Bool("permanent", false, "是否签发永久有效授权")
		tierFlag      = flag.String("tier", "enterprise", "授权等级（standard / enterprise）")
		outFlag       = flag.String("out", "toolbox.lic", "输出授权文件路径")
		privKeyFlag   = flag.String("privkey", DefaultPrivateKeyBase64, "签发使用的 Ed25519 私钥 (Base64)")
	)
	flag.Parse()

	if *keygenFlag {
		pub, priv, err := ed25519.GenerateKey(nil)
		if err != nil {
			fmt.Printf("生成密钥对失败: %v\n", err)
			return
		}
		fmt.Println("=== 生成新的 Ed25519 签名密钥对 ===")
		fmt.Printf("Public Key (公钥，置于客户端验证): %s\n", base64.StdEncoding.EncodeToString(pub))
		fmt.Printf("Private Key (私钥，管理员保管签发): %s\n", base64.StdEncoding.EncodeToString(priv))
		return
	}

	privKeyBytes, err := base64.StdEncoding.DecodeString(*privKeyFlag)
	if err != nil || len(privKeyBytes) != ed25519.PrivateKeySize {
		fmt.Printf("私钥格式无效 (需为长度 64 字节的 Base64 编码私钥): %v\n", err)
		return
	}
	privKey := ed25519.PrivateKey(privKeyBytes)

	now := time.Now()
	licID := fmt.Sprintf("LIC-%s-%d", now.Format("20060102"), now.Unix()%10000)

	var expireAtStr string
	if *permanentFlag {
		expireAtStr = "permanent"
	} else {
		expireAtStr = now.AddDate(0, 0, *daysFlag).Format(time.RFC3339)
	}

	cleanMachine := strings.TrimSpace(*machineFlag)
	if cleanMachine == "" {
		cleanMachine = "*"
	}

	licData := LicenseData{
		LicenseID:   licID,
		Customer:    strings.TrimSpace(*customerFlag),
		MachineID:   cleanMachine,
		IssuedAt:    now.Format(time.RFC3339),
		ExpireAt:    expireAtStr,
		IsPermanent: *permanentFlag,
		Tier:        *tierFlag,
		MaxVersion:  "*",
	}

	payloadJSON, err := json.Marshal(licData)
	if err != nil {
		fmt.Printf("构建凭证数据失败: %v\n", err)
		return
	}

	// 使用 Ed25519 对原始载荷进行非对称数字签名
	sig := ed25519.Sign(privKey, payloadJSON)

	fileObj := LicenseFile{
		Header:    "TOOLBOX-COMMERCIAL-LICENSE-V1",
		Payload:   base64.StdEncoding.EncodeToString(payloadJSON),
		Signature: base64.StdEncoding.EncodeToString(sig),
	}

	outputBytes, err := json.MarshalIndent(fileObj, "", "  ")
	if err != nil {
		fmt.Printf("输出序列化失败: %v\n", err)
		return
	}

	if err := os.WriteFile(*outFlag, outputBytes, 0644); err != nil {
		fmt.Printf("写入文件 [%s] 失败: %v\n", *outFlag, err)
		return
	}

	fmt.Println("---------------------------------------------------------")
	fmt.Printf("✓ 成功签发 Toolbox 许可证文件: %s\n", *outFlag)
	fmt.Printf("  • 证书编号: %s\n", licID)
	fmt.Printf("  • 授权客户: %s\n", licData.Customer)
	fmt.Printf("  • 绑定机器: %s\n", licData.MachineID)
	if *permanentFlag {
		fmt.Println("  • 有效期限: 永久有效 (Permanent)")
	} else {
		fmt.Printf("  • 有效期限: %d 天 (至 %s)\n", *daysFlag, licData.ExpireAt)
	}
	fmt.Println("---------------------------------------------------------")
}
