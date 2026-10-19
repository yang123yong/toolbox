// Package licenseissuer licenseissuer_test.go: 授权签发工具全量业务逻辑与指令调度自动化单测
package licenseissuer

import (
	"context"
	"encoding/json"
	"testing"
)

func TestLicenseIssuer_Run(t *testing.T) {
	tool := New()

	// 1. 测试获取本机机器码
	res, err := tool.Run(context.Background(), `{"action":"get-current-machine"}`)
	if err != nil {
		t.Fatalf("get-current-machine 失败: %v", err)
	}
	mMap, ok := res.(map[string]string)
	if !ok || mMap["machineId"] == "" {
		t.Fatalf("machineId 返回格式异常: %v", res)
	}

	// 2. 测试签发许可证
	issuePayload := Payload{
		Action:      ActionIssue,
		Customer:    "测试科技有限公司",
		MachineID:   mMap["machineId"],
		IsPermanent: true,
		Tier:        "enterprise",
	}
	pBytes, _ := json.Marshal(issuePayload)
	res, err = tool.Run(context.Background(), string(pBytes))
	if err != nil {
		t.Fatalf("issue 失败: %v", err)
	}
	issueRes, ok := res.(IssueResult)
	if !ok || issueRes.RawJSON == "" {
		t.Fatalf("issue 结果异常: %v", res)
	}

	// 3. 测试本机自激活
	applyPayload := Payload{
		Action:     ActionApplyToSelf,
		LicContent: issueRes.RawJSON,
	}
	aBytes, _ := json.Marshal(applyPayload)
	res, err = tool.Run(context.Background(), string(aBytes))
	if err != nil {
		t.Fatalf("apply-to-self 失败: %v", err)
	}

	// 4. 测试密钥对生成
	res, err = tool.Run(context.Background(), `{"action":"keygen"}`)
	if err != nil {
		t.Fatalf("keygen 失败: %v", err)
	}
	keyRes, ok := res.(KeygenResult)
	if !ok || keyRes.PublicKey == "" || keyRes.PrivateKey == "" {
		t.Fatalf("keygen 返回异常: %v", res)
	}
}
