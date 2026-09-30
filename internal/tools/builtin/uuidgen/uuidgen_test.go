package uuidgen

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"toolbox/internal/tools"
)

func TestUUIDGenInfo(t *testing.T) {
	tool := New()
	info := tool.Info()
	if info.ID != ToolID {
		t.Fatalf("expected ID %q, got %q", ToolID, info.ID)
	}
	if info.Category != tools.CatGenerator {
		t.Fatalf("expected Category %q, got %q", tools.CatGenerator, info.Category)
	}
}

func TestUUIDGenV4(t *testing.T) {
	tool := New()
	ctx := context.Background()

	payload, _ := json.Marshal(Payload{
		Version: "v4",
		Count:   10,
		Hyphens: true,
	})

	res, err := tool.Run(ctx, string(payload))
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	genRes, ok := res.(GenerateResult)
	if !ok {
		t.Fatalf("unexpected result type: %T", res)
	}

	if genRes.Count != 10 || len(genRes.List) != 10 {
		t.Fatalf("expected 10 items, got %d", genRes.Count)
	}

	seen := make(map[string]bool)
	for _, id := range genRes.List {
		if len(id) != 36 {
			t.Errorf("expected UUID length 36, got %d (%s)", len(id), id)
		}
		if seen[id] {
			t.Errorf("duplicate UUID generated: %s", id)
		}
		seen[id] = true
	}
}

func TestUUIDGenOptions(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 无连字符 + 大写 + 花括号
	payload, _ := json.Marshal(Payload{
		Version:   "v7",
		Count:     3,
		Hyphens:   false,
		Uppercase: true,
		Braces:    true,
	})

	res, err := tool.Run(ctx, string(payload))
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	genRes := res.(GenerateResult)
	for _, id := range genRes.List {
		if !strings.HasPrefix(id, "{") || !strings.HasSuffix(id, "}") {
			t.Errorf("expected braces, got %s", id)
		}
		if strings.Contains(id, "-") {
			t.Errorf("expected no hyphens, got %s", id)
		}
		inner := id[1 : len(id)-1]
		if inner != strings.ToUpper(inner) {
			t.Errorf("expected uppercase, got %s", id)
		}
		if len(inner) != 32 {
			t.Errorf("expected 32 hex chars, got %d", len(inner))
		}
	}
}
