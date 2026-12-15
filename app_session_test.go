package main

import (
	"testing"

	"github.com/wailsapp/wails/v2/pkg/options"

	"toolbox/internal/userstore"
)

func TestSanitizeMainWindowBounds(t *testing.T) {
	w, h, st := sanitizeMainWindowBounds("", 1280, 800, 1024, 680)
	if w != 1280 || h != 800 || st != options.Normal {
		t.Fatalf("unexpected default bounds: %dx%d state=%v", w, h, st)
	}

	// 非法/过小尺寸应自动回退至默认值，合法宽高与最大化标志保留
	w, h, st = sanitizeMainWindowBounds(`{"width":1600,"height":920,"maximised":true}`, 1280, 800, 1024, 680)
	if w != 1600 || h != 920 || st != options.Maximised {
		t.Fatalf("expected 1600x920 Maximised, got %dx%d state=%v", w, h, st)
	}

	w, h, st = sanitizeMainWindowBounds(`{"width":100,"height":99999,"maximised":false}`, 1280, 800, 1024, 680)
	if w != 1280 || h != 800 || st != options.Normal {
		t.Fatalf("expected out-of-range fallback 1280x800, got %dx%d state=%v", w, h, st)
	}
}

func TestLoadMainWindowBoundsRespectsPreference(t *testing.T) {
	t.Setenv("TOOLBOX_DATA_DIR", t.TempDir())
	t.Cleanup(func() {
		_ = userstore.CloseDB()
	})

	if err := userstore.SetKV(keyMainWindowBounds, `{"width":1440,"height":900,"maximised":true}`); err != nil {
		t.Fatalf("SetKV failed: %v", err)
	}

	_ = userstore.SetKV(keyRestoreSessionPref, "1")
	w, h, st := loadMainWindowBounds(1280, 800, 1024, 680)
	if w != 1440 || h != 900 || st != options.Maximised {
		t.Fatalf("expected restored bounds 1440x900 Maximised, got %dx%d state=%v", w, h, st)
	}

	_ = userstore.SetKV(keyRestoreSessionPref, "0")
	w, h, st = loadMainWindowBounds(1280, 800, 1024, 680)
	if w != 1280 || h != 800 || st != options.Normal {
		t.Fatalf("expected disabled restoreSession to return default 1280x800 Normal, got %dx%d state=%v", w, h, st)
	}
}
