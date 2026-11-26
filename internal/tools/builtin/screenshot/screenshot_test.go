package screenshot

import (
	"context"
	"encoding/json"
	"image"
	"image/color"
	"strings"
	"testing"

	"toolbox/internal/tools"
)

func TestScreenshotToolInfoAndValidation(t *testing.T) {
	tool := New()
	info := tool.Info()
	if info.ID != ToolID {
		t.Fatalf("expected ID %q, got %q", ToolID, info.ID)
	}
	if info.Category != tools.CatSystem {
		t.Fatalf("expected category %q, got %q", tools.CatSystem, info.Category)
	}

	ctx := context.Background()
	if _, err := tool.Run(ctx, ""); err == nil {
		t.Fatal("expected error for empty payload")
	}
	if _, err := tool.Run(ctx, `{"action":"bad-action"}`); err == nil {
		t.Fatal("expected error for invalid action")
	}
	if _, err := tool.Run(ctx, `{"action":"capture-region","delayMs":-1}`); err == nil {
		t.Fatal("expected error for negative delayMs")
	}
	if _, err := tool.Run(ctx, `{"action":"capture-region","delayMs":40000}`); err == nil {
		t.Fatal("expected error for oversized delayMs")
	}
}

func TestEncodeDecodeDataURLRoundTrip(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 8, 6))
	img.SetNRGBA(2, 3, color.NRGBA{R: 255, G: 120, B: 30, A: 255})

	dataURL, err := encodeNRGBAToDataURL(img)
	if err != nil {
		t.Fatalf("encodeNRGBAToDataURL failed: %v", err)
	}
	if !strings.HasPrefix(dataURL, "data:image/png;base64,") {
		t.Fatalf("unexpected dataURL prefix: %s", dataURL[:30])
	}

	decoded, err := decodeDataURLImage(dataURL)
	if err != nil {
		t.Fatalf("decodeDataURLImage failed: %v", err)
	}
	if decoded.Bounds().Dx() != 8 || decoded.Bounds().Dy() != 6 {
		t.Fatalf("unexpected decoded bounds: %+v", decoded.Bounds())
	}
}

func TestListDisplays(t *testing.T) {
	tool := New()
	raw, _ := json.Marshal(Payload{Action: ActionListDisplays})
	res, err := tool.Run(context.Background(), string(raw))
	if err != nil {
		t.Fatalf("list-displays failed: %v", err)
	}
	m, ok := res.(map[string]any)
	if !ok || m["displays"] == nil {
		t.Fatalf("unexpected list-displays result: %+v", res)
	}
}
