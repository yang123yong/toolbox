package qrcode

import (
	"context"
	"testing"

	"toolbox/internal/tools"
)

func TestQRCodeInfo(t *testing.T) {
	tool := New()
	info := tool.Info()
	if info.ID != ToolID {
		t.Fatalf("expected ID %q, got %q", ToolID, info.ID)
	}
	if info.Name == "" || info.Description == "" {
		t.Fatalf("expected non-empty name/description, got %q / %q", info.Name, info.Description)
	}
	if info.Category != tools.CatConvert {
		t.Fatalf("expected Category %q, got %q", tools.CatConvert, info.Category)
	}
	if info.Runtime != tools.RuntimeFrontend {
		t.Fatalf("expected Runtime %q, got %q", tools.RuntimeFrontend, info.Runtime)
	}
	if info.DocPath == "" {
		t.Fatal("expected non-empty DocPath")
	}
}

func TestQRCodeRunReturnsFrontendHint(t *testing.T) {
	tool := New()
	if _, err := tool.Run(context.Background(), "{}"); err == nil {
		t.Fatal("expected error because QRCode runs in browser, got nil")
	}
}
