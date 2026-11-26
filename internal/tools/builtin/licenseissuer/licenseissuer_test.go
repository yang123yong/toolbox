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

	// 5. 自定义密钥模式留空私钥应报错，非空应标记 SignedByCustom=true
	emptyCustomBytes, _ := json.Marshal(Payload{
		Action:      ActionIssue,
		Customer:    "CustomUser",
		IsPermanent: true,
		KeyMode:     "custom",
		PrivateKey:  "",
	})
	if _, err := tool.Run(context.Background(), string(emptyCustomBytes)); err == nil {
		t.Fatalf("自定义私钥模式留空私钥应返回错误")
	}

	customIssueBytes, _ := json.Marshal(Payload{
		Action:      ActionIssue,
		Customer:    "CustomUser",
		IsPermanent: false,
		Days:        30,
		KeyMode:     "custom",
		PrivateKey:  keyRes.PrivateKey,
	})
	customRes, err := tool.Run(context.Background(), string(customIssueBytes))
	if err != nil {
		t.Fatalf("自定义私钥签发失败: %v", err)
	}
	customIssue := customRes.(IssueResult)
	if !customIssue.SignedByCustom {
		t.Fatalf("期望 SignedByCustom=true")
	}

	// 6. 非永久授权 days<=0 或超上限应报错
	for _, badDays := range []int{0, -1, 36501} {
		invalidDaysBytes, _ := json.Marshal(Payload{
			Action:      ActionIssue,
			Customer:    "BadDays",
			IsPermanent: false,
			Days:        badDays,
		})
		if _, err := tool.Run(context.Background(), string(invalidDaysBytes)); err == nil {
			t.Fatalf("非永久授权 days=%d 应返回错误", badDays)
		}
	}
}
