package licenseissuer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"toolbox/internal/license"
)

func TestLicenseIssuer_IDInfoAndBuiltinKey(t *testing.T) {
	tool := New()
	if tool.ID() != ToolID {
		t.Fatalf("ID() = %q，期望 %q", tool.ID(), ToolID)
	}
	info := tool.Info()
	if info.ID != ToolID || info.Name == "" || info.DocPath == "" || info.Category == "" {
		t.Fatalf("Info 元数据异常: %+v", info)
	}

	res, err := tool.Run(context.Background(), `{"action":"get-builtin-key"}`)
	if err != nil {
		t.Fatalf("get-builtin-key 失败: %v", err)
	}
	m := res.(map[string]string)
	if m["publicKey"] != license.BuiltinPublicKeyBase64 || m["privateKey"] != license.BuiltinPrivateKeyBase64 || m["machineId"] == "" {
		t.Fatalf("内置密钥返回异常: %+v", m)
	}

	aliasRes, err := tool.Run(context.Background(), `{"action":"get-master-key"}`)
	if err != nil {
		t.Fatalf("get-master-key 别名失败: %v", err)
	}
	if aliasRes.(map[string]string)["publicKey"] != license.BuiltinPublicKeyBase64 {
		t.Fatalf("别名返回异常: %+v", aliasRes)
	}

	if _, err := tool.Run(context.Background(), `{bad`); err == nil {
		t.Fatal("非法 JSON 应报错")
	}
	if _, err := tool.Run(context.Background(), `{"action":"nope"}`); err == nil || !strings.Contains(err.Error(), "未知指令") {
		t.Fatalf("未知 action 应报错，实际: %v", err)
	}

	for i := 0; i < 5; i++ {
		if v := nextLicenseRandSuffix(); v < 1000 || v > 9999 {
			t.Fatalf("随机后缀越界: %d", v)
		}
	}
}

func TestLicenseIssuer_IssueDefaultsAndErrors(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 默认字段：客户/机器码/版本/tier 均回落默认值
	p := Payload{Action: ActionIssue, IsPermanent: true}
	raw, _ := json.Marshal(p)
	res, err := tool.Run(ctx, string(raw))
	if err != nil {
		t.Fatalf("默认参数签发失败: %v", err)
	}
	ir := res.(IssueResult)
	if ir.Customer != "商业授权用户" || ir.MachineID != "*" || ir.Tier != "enterprise" ||
		ir.ExpireAt != "permanent" || !ir.IsPermanent || ir.SignedByCustom {
		t.Fatalf("默认签发结果异常: %+v", ir)
	}
	if !strings.HasPrefix(ir.LicenseID, "LIC-"+time.Now().Format("20060102")+"-") {
		t.Fatalf("LicenseID 格式异常: %q", ir.LicenseID)
	}
	if ir.RawJSON == "" || ir.PayloadBase64 == "" || ir.SignatureBase64 == "" {
		t.Fatalf("签发内容缺失: %+v", ir)
	}
	var envelope struct {
		Header  string `json:"header"`
		Payload string `json:"payload"`
	}
	if err := json.Unmarshal([]byte(ir.RawJSON), &envelope); err != nil {
		t.Fatalf("RawJSON 非合法 JSON: %v", err)
	}
	if envelope.Header == "" || envelope.Payload != ir.PayloadBase64 {
		t.Fatalf("RawJSON 信封异常: %+v", envelope)
	}
	payloadBytes, err := base64.StdEncoding.DecodeString(envelope.Payload)
	if err != nil {
		t.Fatalf("payload 非合法 base64: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(payloadBytes, &decoded); err != nil {
		t.Fatalf("payload 非合法 JSON: %v", err)
	}
	if decoded["customer"] != "商业授权用户" || decoded["machineId"] != "*" || decoded["tier"] != "enterprise" {
		t.Fatalf("RawJSON 字段异常: %+v", decoded)
	}

	// 显式 builtin 模式且未填私钥应使用内置私钥签发
	raw, _ = json.Marshal(Payload{Action: ActionIssue, KeyMode: "builtin", IsPermanent: false, Days: 1})
	res, err = tool.Run(ctx, string(raw))
	if err != nil {
		t.Fatalf("builtin 模式签发失败: %v", err)
	}
	if r := res.(IssueResult); r.SignedByCustom || r.IsPermanent || r.ExpireAt == "permanent" {
		t.Fatalf("builtin 签发结果异常: %+v", r)
	}

	// 非 custom 模式但私钥不等于内置私钥时也应标记自定义签发
	raw, _ = json.Marshal(Payload{Action: ActionIssue, IsPermanent: true, PrivateKey: "some-other-key"})
	if _, err := tool.Run(ctx, string(raw)); err == nil || !strings.Contains(err.Error(), "生成签名许可证失败") {
		t.Fatalf("非法私钥应报错，实际: %v", err)
	}

	// 自定义模式非法私钥报错
	raw, _ = json.Marshal(Payload{Action: ActionIssue, KeyMode: "custom", IsPermanent: true, PrivateKey: "not-base64"})
	if _, err := tool.Run(ctx, string(raw)); err == nil || !strings.Contains(err.Error(), "生成签名许可证失败") {
		t.Fatalf("非法自定义私钥应报错，实际: %v", err)
	}
}

func TestLicenseIssuer_ApplyToSelfAndSaveFileErrors(t *testing.T) {
	tool := New()
	ctx := context.Background()

	if _, err := tool.Run(ctx, `{"action":"apply-to-self"}`); err == nil || !strings.Contains(err.Error(), "许可证内容为空") {
		t.Fatalf("空许可证应报错，实际: %v", err)
	}
	if _, err := tool.Run(ctx, `{"action":"apply-to-self","licContent":"not-a-license"}`); err == nil || !strings.Contains(err.Error(), "本机激活失败") {
		t.Fatalf("非法许可证应报错，实际: %v", err)
	}

	if _, err := tool.Run(nil, `{"action":"save-file"}`); err == nil || !strings.Contains(err.Error(), "无有效保存内容") {
		t.Fatalf("空保存内容应报错，实际: %v", err)
	}
	res, err := tool.Run(nil, `{"action":"save-file","licContent":"{\"licenseId\":\"x\"}","fileName":"custom.lic"}`)
	if err != nil {
		t.Fatalf("ctx 为空时应返回取消状态: %v", err)
	}
	if m, ok := res.(map[string]any); !ok || m["cancelled"] != true {
		t.Fatalf("取消保存返回异常: %#v", res)
	}
}
