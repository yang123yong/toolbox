package userstore

import (
	"os"
	"path/filepath"
	"testing"
)

func withTempDataDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TOOLBOX_DATA_DIR", dir)
	t.Cleanup(func() {
		_ = CloseDB()
	})
	return dir
}

func TestKVStoreAndMigrationIdempotency(t *testing.T) {
	dir := withTempDataDir(t)

	if err := SetKV("toolbox.preferences.theme", "dark"); err != nil {
		t.Fatalf("SetKV failed: %v", err)
	}
	val, ok, err := GetKV("toolbox.preferences.theme")
	if err != nil || !ok || val != "dark" {
		t.Fatalf("GetKV mismatch: val=%q ok=%v err=%v", val, ok, err)
	}

	applied, err := MigrateKVOnce("localstorage_v1", map[string]string{
		"toolbox.preferences.theme":      "light", // must NOT overwrite existing value
		"toolbox.preferences.favorites": `["database-client"]`,
	})
	if err != nil {
		t.Fatalf("MigrateKVOnce failed: %v", err)
	}
	if !applied {
		t.Fatal("expected first migration to report applied=true")
	}

	// Second run must be a no-op
	applied2, err := MigrateKVOnce("localstorage_v1", map[string]string{
		"toolbox.preferences.new_key": "should_not_insert",
	})
	if err != nil || applied2 {
		t.Fatalf("expected second migration to be no-op, got applied=%v err=%v", applied2, err)
	}

	all, err := GetAllKV()
	if err != nil {
		t.Fatalf("GetAllKV failed: %v", err)
	}
	if all["toolbox.preferences.theme"] != "dark" {
		t.Fatalf("existing KV was overwritten by migration: got %q", all["toolbox.preferences.theme"])
	}
	if all["toolbox.preferences.favorites"] != `["database-client"]` {
		t.Fatalf("migrated key missing: %v", all)
	}
	if _, exists := all["toolbox.preferences.new_key"]; exists {
		t.Fatal("second migration call should not have inserted items")
	}

	if _, err := os.Stat(filepath.Join(dir, dbFileName)); err != nil {
		t.Fatalf("expected sqlite file to exist at %s: %v", dir, err)
	}
}

func TestHistoryAppendQueryDeleteAndCap(t *testing.T) {
	withTempDataDir(t)

	for i := 1; i <= 5; i++ {
		if _, err := AppendHistory("sql_history", "", `{"sql":"SELECT `+string(rune('0'+i))+`"}`, int64(1000+i), 3); err != nil {
			t.Fatalf("AppendHistory %d failed: %v", i, err)
		}
	}

	items, total, err := QueryHistory("sql_history", "", 10, 0)
	if err != nil {
		t.Fatalf("QueryHistory failed: %v", err)
	}
	if total != 3 || len(items) != 3 {
		t.Fatalf("expected capped count=3, got total=%d len=%d", total, len(items))
	}
	if items[0].CreatedAt != 1005 || items[2].CreatedAt != 1003 {
		t.Fatalf("unexpected ordering/capping: %+v", items)
	}

	if err := DeleteHistoryItem("sql_history", items[1].ID); err != nil {
		t.Fatalf("DeleteHistoryItem failed: %v", err)
	}
	filtered, fTotal, err := QueryHistory("sql_history", "SELECT 5", 10, 0)
	if err != nil || fTotal != 1 || len(filtered) != 1 {
		t.Fatalf("keyword QueryHistory failed: total=%d len=%d err=%v", fTotal, len(filtered), err)
	}

	if err := ClearHistory("sql_history"); err != nil {
		t.Fatalf("ClearHistory failed: %v", err)
	}
	after, aTotal, err := QueryHistory("sql_history", "", 10, 0)
	if err != nil || aTotal != 0 || len(after) != 0 {
		t.Fatalf("expected empty history after clear, got total=%d len=%d", aTotal, len(after))
	}

	if err := SetKV("stats.test", "1"); err != nil {
		t.Fatalf("SetKV failed: %v", err)
	}
	stats, err := CompactDB()
	if err != nil {
		t.Fatalf("CompactDB failed: %v", err)
	}
	if stats.KVCount != 1 || stats.HistoryCount != 0 || stats.DBSizeBytes <= 0 {
		t.Fatalf("unexpected DBStats after CompactDB: %+v", stats)
	}
}

func TestSecureProfilesSQLiteRoundTrip(t *testing.T) {
	withTempDataDir(t)

	cipher, err := Protect([]byte(`[{"host":"127.0.0.1","password":"pw"}]`))
	if err != nil {
		t.Fatalf("Protect failed: %v", err)
	}
	if err := SaveSecureProfile("ssh", cipher); err != nil {
		t.Fatalf("SaveSecureProfile failed: %v", err)
	}

	gotCipher, ok, err := LoadSecureProfile("ssh")
	if err != nil || !ok {
		t.Fatalf("LoadSecureProfile failed: ok=%v err=%v", ok, err)
	}
	plain, err := Unprotect(gotCipher)
	if err != nil || string(plain) != `[{"host":"127.0.0.1","password":"pw"}]` {
		t.Fatalf("Unprotect mismatch: plain=%q err=%v", plain, err)
	}

	stats, err := GetDBStats()
	if err != nil || stats.SecureProfileCount != 1 {
		t.Fatalf("expected SecureProfileCount=1, got %+v err=%v", stats, err)
	}
}

func TestSetCustomDirMigratesSQLiteCleanly(t *testing.T) {
	dirA := filepath.Join(t.TempDir(), "DirA")
	dirB := filepath.Join(t.TempDir(), "DirB")

	// Register cleanup after t.TempDir() so LIFO order closes SQLite before TempDir removal.
	t.Cleanup(func() {
		_ = CloseDB()
		_ = ResetCustomDir(false)
		_ = CloseDB()
	})

	if err := SetCustomDir(dirA, false); err != nil {
		t.Fatalf("SetCustomDir(dirA) failed: %v", err)
	}
	if err := SetKV("migrated.key", "hello-sqlite"); err != nil {
		t.Fatalf("SetKV in dirA failed: %v", err)
	}

	if err := SetCustomDir(dirB, true); err != nil {
		t.Fatalf("SetCustomDir(dirB, migrate=true) failed: %v", err)
	}

	val, ok, err := GetKV("migrated.key")
	if err != nil || !ok || val != "hello-sqlite" {
		t.Fatalf("expected migrated value in dirB, got val=%q ok=%v err=%v", val, ok, err)
	}
}
