package screenshot

import (
	"context"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func useTempCaptureCache(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	old := captureCacheDirOverride
	captureCacheDirOverride = dir
	t.Cleanup(func() {
		captureCacheDirOverride = old
	})
	return dir
}

func TestCaptureCacheRoundTripAndRelease(t *testing.T) {
	dir := useTempCaptureCache(t)

	img := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	dataURL, err := encodeNRGBAToDataURL(img)
	if err != nil {
		t.Fatalf("encodeNRGBAToDataURL failed: %v", err)
	}

	cacheID, err := saveCaptureToCache(dataURL)
	if err != nil {
		t.Fatalf("saveCaptureToCache failed: %v", err)
	}
	if !isValidCaptureCacheID(cacheID) {
		t.Fatalf("unexpected cache id: %q", cacheID)
	}
	if _, statErr := os.Stat(filepath.Join(dir, cacheID)); statErr != nil {
		t.Fatalf("cache file missing: %v", statErr)
	}

	loaded, err := loadCaptureFromCache(cacheID)
	if err != nil {
		t.Fatalf("loadCaptureFromCache failed: %v", err)
	}
	if loaded != dataURL {
		t.Fatalf("loaded dataURL mismatch: got %d bytes, want %d bytes", len(loaded), len(dataURL))
	}

	if err := releaseCaptureFromCache(cacheID); err != nil {
		t.Fatalf("releaseCaptureFromCache failed: %v", err)
	}
	if _, err := loadCaptureFromCache(cacheID); err == nil || !strings.Contains(err.Error(), "失效") {
		t.Fatalf("expected cache-invalid error after release, got %v", err)
	}
	// 重复释放应保持幂等
	if err := releaseCaptureFromCache(cacheID); err != nil {
		t.Fatalf("second release should be idempotent: %v", err)
	}
}

func TestCaptureCacheValidationAndUniqueIDs(t *testing.T) {
	useTempCaptureCache(t)

	for _, bad := range []string{"", "../evil.png", "shot_../evil.png", "other_1.png", "shot_1.jpg", `shot_\evil.png`} {
		if isValidCaptureCacheID(bad) {
			t.Fatalf("expected invalid cache id %q", bad)
		}
		if _, err := loadCaptureFromCache(bad); err == nil {
			t.Fatalf("expected error loading invalid cache id %q", bad)
		}
		if err := releaseCaptureFromCache(bad); err == nil {
			t.Fatalf("expected error releasing invalid cache id %q", bad)
		}
	}

	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	dataURL, err := encodeNRGBAToDataURL(img)
	if err != nil {
		t.Fatalf("encodeNRGBAToDataURL failed: %v", err)
	}
	id1, err := saveCaptureToCache(dataURL)
	if err != nil {
		t.Fatalf("saveCaptureToCache #1 failed: %v", err)
	}
	id2, err := saveCaptureToCache(dataURL)
	if err != nil {
		t.Fatalf("saveCaptureToCache #2 failed: %v", err)
	}
	if id1 == id2 {
		t.Fatalf("expected unique cache ids, got duplicate %q", id1)
	}
}

func TestScreenshotCacheActions(t *testing.T) {
	useTempCaptureCache(t)
	tool := New()
	ctx := context.Background()

	img := image.NewNRGBA(image.Rect(0, 0, 3, 3))
	dataURL, err := encodeNRGBAToDataURL(img)
	if err != nil {
		t.Fatalf("encodeNRGBAToDataURL failed: %v", err)
	}
	cacheID, err := saveCaptureToCache(dataURL)
	if err != nil {
		t.Fatalf("saveCaptureToCache failed: %v", err)
	}

	raw, _ := json.Marshal(Payload{Action: ActionLoadCapture, CacheID: cacheID})
	res, err := tool.Run(ctx, string(raw))
	if err != nil {
		t.Fatalf("load-capture action failed: %v", err)
	}
	m, ok := res.(map[string]any)
	if !ok || m["dataUrl"] != dataURL || m["cacheId"] != cacheID {
		t.Fatalf("unexpected load-capture result: %+v", res)
	}

	raw, _ = json.Marshal(Payload{Action: ActionReleaseCapture, CacheID: cacheID})
	if _, err := tool.Run(ctx, string(raw)); err != nil {
		t.Fatalf("release-capture action failed: %v", err)
	}
	raw, _ = json.Marshal(Payload{Action: ActionLoadCapture, CacheID: cacheID})
	if _, err := tool.Run(ctx, string(raw)); err == nil {
		t.Fatal("expected load-capture to fail after release")
	}

	raw, _ = json.Marshal(Payload{Action: ActionReleaseCapture, CacheID: "../evil.png"})
	if _, err := tool.Run(ctx, string(raw)); err == nil {
		t.Fatal("expected release-capture to reject invalid cache id")
	}
}
