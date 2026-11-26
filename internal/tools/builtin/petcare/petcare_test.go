package petcare

import (
	"context"
	"testing"

	"toolbox/internal/tools"
)

func TestPetCareInfo(t *testing.T) {
	info := New().Info()
	if info.ID != "pet-care" {
		t.Fatalf("expected ID pet-care, got %s", info.ID)
	}
	if info.Category != tools.CatSystem {
		t.Fatalf("expected category %s, got %s", tools.CatSystem, info.Category)
	}
}

func TestPetCareRunInvalidPayloadAndAction(t *testing.T) {
	tool := New()
	ctx := context.Background()

	if _, err := tool.Run(ctx, "{invalid"); err == nil {
		t.Fatalf("expected error on invalid json payload")
	}

	if _, err := tool.Run(ctx, `{"action":"invalid-action"}`); err == nil {
		t.Fatalf("expected error on unsupported action")
	}
}
