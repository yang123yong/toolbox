package ai

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveAndLoadEncryptsAPIKeyOnDisk(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TOOLBOX_DATA_DIR", dir)

	cfgPath := filepath.Join(dir, "ai_config.json")
	svc := &Service{configPath: cfgPath}

	secretKey := "sk-super-secret-ai-token-123456"
	cfg := DefaultConfig()
	cfg.APIKey = secretKey
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	rawBytes, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	rawStr := string(rawBytes)
	if strings.Contains(rawStr, secretKey) {
		t.Fatalf("ai_config.json leaked plaintext API key: %s", rawStr)
	}
	if !strings.Contains(rawStr, "encryptedApiKey") {
		t.Fatalf("expected encryptedApiKey field on disk, got: %s", rawStr)
	}

	reloaded := &Service{configPath: cfgPath}
	got := reloaded.GetConfig()
	if got.APIKey != secretKey {
		t.Fatalf("expected decrypted API key %q, got %q", secretKey, got.APIKey)
	}
}
