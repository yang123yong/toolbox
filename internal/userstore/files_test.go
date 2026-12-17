package userstore

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestResolveRejectsUnsafePaths(t *testing.T) {
	root := t.TempDir()
	for _, path := range []string{"", ".", "..", "../outside", `..\outside`, "/outside", `C:\outside`, `\\server\share`, "a/../../outside", "note:stream"} {
		if _, err := Resolve(root, path, false); err == nil {
			t.Errorf("accepted unsafe path %q", path)
		}
	}
	if _, err := Resolve(root, "folder/note.txt", false); err != nil {
		t.Fatal(err)
	}
}

func TestResolveRejectsLinkTraversal(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	link := filepath.Join(root, "linked")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink permission unavailable: %v", err)
	}
	// 某些受限文件系统会静默忽略符号链接创建，此时测试前提不成立，跳过而非误报。
	if _, err := os.Lstat(link); err != nil {
		t.Skipf("symlink was not created: %v", err)
	}
	if _, err := Resolve(root, "linked/note.txt", false); err == nil {
		t.Fatal("accepted symlink traversal")
	}
}

func TestAtomicWritePreservesOriginalWhenReplacementFails(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note")
	if err := WriteFile(path, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(path, []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "new" {
		t.Fatalf("replacement failed: %q, %v", data, err)
	}
	blocked := filepath.Join(root, "directory")
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(blocked, "keep.txt")
	if err := os.WriteFile(child, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(blocked, []byte("replace directory"), 0600); err == nil {
		t.Fatal("replacement of nonempty directory should fail")
	}
	if data, err := os.ReadFile(child); err != nil || string(data) != "keep" {
		t.Fatalf("failed write damaged existing files: %v", err)
	}
}

func TestLockSerializesConcurrentCreation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shared.lock")
	var wg sync.WaitGroup
	var mu sync.Mutex
	active, maxActive := 0, 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			unlock, err := Lock(path)
			if err != nil {
				t.Errorf("Lock failed: %v", err)
				return
			}
			mu.Lock()
			active++
			if active > maxActive {
				maxActive = active
			}
			mu.Unlock()
			time.Sleep(5 * time.Millisecond)
			mu.Lock()
			active--
			mu.Unlock()
			unlock()
		}()
	}
	wg.Wait()
	if maxActive != 1 {
		t.Fatalf("lock allowed %d concurrent holders", maxActive)
	}
}

func TestCustomStorageLifecycle(t *testing.T) {
	tempCustom := t.TempDir()
	customPath := filepath.Join(tempCustom, "MyToolboxData")

	if err := SetCustomDir(customPath, false); err != nil {
		t.Fatalf("SetCustomDir failed: %v", err)
	}

	dir, err := Dir()
	if err != nil {
		t.Fatalf("Dir() failed: %v", err)
	}
	if filepath.Clean(dir) != filepath.Clean(customPath) {
		t.Fatalf("expected custom path %s, got %s", customPath, dir)
	}

	info, err := GetStorageInfo()
	if err != nil {
		t.Fatalf("GetStorageInfo failed: %v", err)
	}
	if !info.IsCustom {
		t.Fatal("expected IsCustom = true")
	}

	if err := ResetCustomDir(false); err != nil {
		t.Fatalf("ResetCustomDir failed: %v", err)
	}

	defDir, _ := DefaultDir()
	curDir, _ := Dir()
	if filepath.Clean(curDir) != filepath.Clean(defDir) {
		t.Fatalf("expected reset to default %s, got %s", defDir, curDir)
	}
}
