// Package licenseissuer types.go: 授权签发工具的 Action 常量、请求载荷与数据模型定义
package licenseissuer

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
	KeyMode     string `json:"keyMode,omitempty"` // "builtin" | "custom"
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
	SignedByCustom  bool   `json:"signedByCustom"`
	RawJSON         string `json:"rawJson"`
	PayloadBase64   string `json:"payloadBase64"`
	SignatureBase64 string `json:"signatureBase64"`
}

type KeygenResult struct {
	PublicKey  string `json:"publicKey"`
	PrivateKey string `json:"privateKey"`
}
