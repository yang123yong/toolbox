package cryptohash

import (
	"context"
	"testing"
)

func TestCryptoHashTool(t *testing.T) {
	tool := New()
	info := tool.Info()

	if info.ID != "crypto-hash" {
		t.Fatalf("Tool ID 应为 crypto-hash, 实际为 %s", info.ID)
	}

	res, err := tool.Run(context.Background(), `{"text":"123456","hmacKey":"secret"}`)
	if err != nil {
		t.Fatalf("Run() 执行失败: %v", err)
	}

	data, ok := res.(*HashResult)
	if !ok {
		t.Fatalf("返回数据类型不匹配, 应为 *HashResult")
	}

	// 123456 的 MD5 已知为 e10adc3949ba59abbe56e057f20f883e
	if data.MD5 != "e10adc3949ba59abbe56e057f20f883e" {
		t.Errorf("MD5 校验失败，期望 e10adc3949ba59abbe56e057f20f883e，实际 %s", data.MD5)
	}

	if data.Base64Encode != "MTIzNDU2" {
		t.Errorf("Base64 编码校验失败，期望 MTIzNDU2，实际 %s", data.Base64Encode)
	}

	t.Logf("123456 MD5: %s, SHA256: %s, Base64: %s", data.MD5, data.SHA256, data.Base64Encode)
}
