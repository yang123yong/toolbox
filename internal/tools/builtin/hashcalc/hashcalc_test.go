package hashcalc

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"toolbox/internal/tools"
)

func TestHashCalcInfo(t *testing.T) {
	tool := New()
	info := tool.Info()
	if info.ID != ToolID {
		t.Fatalf("expected ID %q, got %q", ToolID, info.ID)
	}
	if info.Category != tools.CatCrypto {
		t.Fatalf("expected Category %q, got %q", tools.CatCrypto, info.Category)
	}
	if info.Runtime != tools.RuntimeBackend {
		t.Fatalf("expected Runtime %q, got %q", tools.RuntimeBackend, info.Runtime)
	}
}

func TestHashCalcText(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 1. 标准测试 "123456"
	payload, _ := json.Marshal(Payload{
		Action: ActionCalcText,
		Text:   "123456",
	})
	res, err := tool.Run(ctx, string(payload))
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	textRes, ok := res.(TextHashResult)
	if !ok {
		t.Fatalf("unexpected result type: %T", res)
	}

	// 123456 的已知 MD5 为 e10adc3949ba59abbe56e057f20f883e
	expectedMD5 := "e10adc3949ba59abbe56e057f20f883e"
	if textRes.MD5 != expectedMD5 {
		t.Errorf("MD5 mismatch: expected %s, got %s", expectedMD5, textRes.MD5)
	}
	// 123456 的 SHA1: 7c4a8d09ca3762af61e59520943dc26494f8941b
	expectedSHA1 := "7c4a8d09ca3762af61e59520943dc26494f8941b"
	if textRes.SHA1 != expectedSHA1 {
		t.Errorf("SHA1 mismatch: expected %s, got %s", expectedSHA1, textRes.SHA1)
	}
	// 123456 的 SHA256: 8d969eef6ecad3c29a3a629280e686cf0c3f5d5a86aff3ca12020c923adc6c92
	expectedSHA256 := "8d969eef6ecad3c29a3a629280e686cf0c3f5d5a86aff3ca12020c923adc6c92"
	if textRes.SHA256 != expectedSHA256 {
		t.Errorf("SHA256 mismatch: expected %s, got %s", expectedSHA256, textRes.SHA256)
	}

	// 2. 带盐测试
	payloadSalt, _ := json.Marshal(Payload{
		Action:  ActionCalcText,
		Text:    "456",
		Salt:    "123",
		SaltPos: "prefix",
	})
	resSalt, err := tool.Run(ctx, string(payloadSalt))
	if err != nil {
		t.Fatalf("Run failed with salt: %v", err)
	}
	textResSalt := resSalt.(TextHashResult)
	if textResSalt.MD5 != expectedMD5 {
		t.Errorf("Salt MD5 mismatch: expected %s, got %s", expectedMD5, textResSalt.MD5)
	}

	// 3. HMAC 测试 (RFC 2202 test case: key="Jefe", data="what do ya want for nothing?")
	payloadHmac, _ := json.Marshal(Payload{
		Action:  ActionCalcText,
		Text:    "what do ya want for nothing?",
		Salt:    "Jefe",
		SaltPos: "hmac",
	})
	resHmac, err := tool.Run(ctx, string(payloadHmac))
	if err != nil {
		t.Fatalf("Run failed with hmac: %v", err)
	}
	hmacRes := resHmac.(TextHashResult)
	expectedHmacSHA256 := "5bdcc146bf60754e6a042426089575c75a003f089d2739839dec58b964ec3843"
	if hmacRes.SHA256 != expectedHmacSHA256 {
		t.Errorf("HMAC-SHA256 mismatch: expected %s, got %s", expectedHmacSHA256, hmacRes.SHA256)
	}
	if hmacRes.CRC32 != "" {
		t.Errorf("HMAC mode should leave CRC32 empty, got %q", hmacRes.CRC32)
	}
}

func TestHashCalcFile(t *testing.T) {
	tool := New()
	ctx := context.Background()

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("123456"), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	payload, _ := json.Marshal(Payload{
		Action:   ActionCalcFile,
		FilePath: testFile,
	})
	res, err := tool.Run(ctx, string(payload))
	if err != nil {
		t.Fatalf("Run calc-file failed: %v", err)
	}

	fileRes, ok := res.(*FileHashResult)
	if !ok {
		t.Fatalf("unexpected result type: %T", res)
	}

	if fileRes.MD5 != "e10adc3949ba59abbe56e057f20f883e" {
		t.Errorf("file MD5 mismatch: %s", fileRes.MD5)
	}
	if fileRes.SHA224 == "" || fileRes.SHA384 == "" {
		t.Errorf("file SHA224/SHA384 should be populated, got sha224=%q sha384=%q", fileRes.SHA224, fileRes.SHA384)
	}
	if fileRes.FileSize != 6 {
		t.Errorf("file size mismatch: expected 6, got %d", fileRes.FileSize)
	}
}

func TestHashCalcErrors(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 1. 无效 JSON
	if _, err := tool.Run(ctx, "{invalid"); err == nil {
		t.Error("expected error for invalid JSON, got nil")
	}

	// 2. 不支持的 action
	payload, _ := json.Marshal(Payload{Action: "unknown"})
	if _, err := tool.Run(ctx, string(payload)); err == nil {
		t.Error("expected error for unknown action, got nil")
	}

	// 3. 空文件路径
	payloadFile, _ := json.Marshal(Payload{Action: ActionCalcFile, FilePath: ""})
	if _, err := tool.Run(ctx, string(payloadFile)); err == nil {
		t.Error("expected error for empty file path, got nil")
	}

	// 4. 上下文取消应中断文件哈希计算
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	tmpFile := filepath.Join(t.TempDir(), "cancel.bin")
	_ = os.WriteFile(tmpFile, []byte("abc"), 0644)
	cancelPayload, _ := json.Marshal(Payload{Action: ActionCalcFile, FilePath: tmpFile})
	if _, err := tool.Run(cancelCtx, string(cancelPayload)); err == nil {
		t.Error("expected error when context is canceled")
	}
}
