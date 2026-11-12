package quicknotepad

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func testNotebook(t *testing.T) (*Tool, StorageData) {
	t.Helper()
	dir := t.TempDir()
	tool := &Tool{baseDir: filepath.Join(dir, "notes"), stateFile: filepath.Join(dir, "state.json")}
	result, err := tool.Run(context.Background(), `{"action":"load"}`)
	if err != nil {
		t.Fatal(err)
	}
	return tool, result.(StorageData)
}

func runNotebookSave(tool *Tool, data StorageData) error {
	raw, err := json.Marshal(Payload{Action: ActionSaveAll, Revision: data.Revision, Nodes: data.Nodes, ActiveID: data.ActiveID, OpenTabs: data.OpenTabs})
	if err != nil {
		return err
	}
	_, err = tool.Run(context.Background(), string(raw))
	return err
}

func TestExternalChangesRejectStaleSnapshot(t *testing.T) {
	tool, loaded := testNotebook(t)
	external := filepath.Join(tool.baseDir, "external.txt")
	if err := os.WriteFile(external, []byte("external"), 0600); err != nil {
		t.Fatal(err)
	}
	loaded.Nodes[0].Content = "stale edit"
	if err := runNotebookSave(tool, loaded); err == nil {
		t.Fatal("stale snapshot overwrote external changes")
	}
	if data, err := os.ReadFile(external); err != nil || string(data) != "external" {
		t.Fatalf("external note was lost: %v", err)
	}
}

func TestForceSaveOverwritesConflict(t *testing.T) {
	tool, loaded := testNotebook(t)
	external := filepath.Join(tool.baseDir, "external.txt")
	if err := os.WriteFile(external, []byte("external"), 0600); err != nil {
		t.Fatal(err)
	}
	loaded.Nodes[0].Content = "force overwrite edit"
	if err := runNotebookSave(tool, loaded); err == nil {
		t.Fatal("expected failure without force")
	}
	raw, err := json.Marshal(Payload{Action: ActionSaveAll, Revision: loaded.Revision, Nodes: loaded.Nodes, ActiveID: loaded.ActiveID, OpenTabs: loaded.OpenTabs, Force: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tool.Run(context.Background(), string(raw)); err != nil {
		t.Fatalf("force save failed: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(tool.baseDir, loaded.Nodes[0].ID)); err != nil || string(data) != "force overwrite edit" {
		t.Fatalf("note was not overwritten: %v, content: %s", err, string(data))
	}
}

func TestInvalidTreeLeavesExistingNotesIntact(t *testing.T) {
	tool, loaded := testNotebook(t)
	original := loaded.Nodes[0]
	loaded.Nodes = []Node{{ID: "a", ParentID: "b", Name: "a", Type: "folder"}, {ID: "b", ParentID: "a", Name: "b", Type: "folder"}}
	if err := runNotebookSave(tool, loaded); err == nil {
		t.Fatal("accepted cyclic tree")
	}
	if data, err := os.ReadFile(filepath.Join(tool.baseDir, original.ID)); err != nil || string(data) != original.Content {
		t.Fatalf("validation failure changed original note: %v", err)
	}
}

func TestCrashRecoveryRestoresMissingDirectory(t *testing.T) {
	tool, loaded := testNotebook(t)
	recovery := filepath.Join(filepath.Dir(tool.baseDir), ".notepad-recovery-test")
	if err := os.Mkdir(recovery, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tool.baseDir, filepath.Join(recovery, "notes")); err != nil {
		t.Fatal(err)
	}
	result, err := tool.Run(context.Background(), `{"action":"load"}`)
	if err != nil {
		t.Fatal(err)
	}
	if result.(StorageData).Revision != loaded.Revision {
		t.Fatal("recovered a different notebook")
	}
}

func TestRestoreCollisionAndTraversalDoNotOverwrite(t *testing.T) {
	tool, loaded := testNotebook(t)
	name := loaded.Nodes[0].Name
	if err := os.WriteFile(filepath.Join(tool.getTrashDir(), "123_"+name), []byte("trash"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.restoreFromTrash("123_" + name); err == nil {
		t.Fatal("restored over an existing note")
	}
	if _, err := tool.hardDeleteNode("../outside"); err == nil {
		t.Fatal("accepted deletion outside notebook")
	}
	if _, err := tool.hardDeleteNode(""); err == nil {
		t.Fatal("accepted deletion of notebook root")
	}
}

func TestMigrationKeepsOriginalFiles(t *testing.T) {
	root := t.TempDir()
	legacy := filepath.Join(root, "legacy")
	if err := os.Mkdir(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "note.txt"), []byte("legacy data"), 0600); err != nil {
		t.Fatal(err)
	}
	tool := &Tool{baseDir: filepath.Join(root, "new"), stateFile: filepath.Join(root, "state.json"), legacyDirs: []string{legacy}}
	if _, err := tool.Run(context.Background(), `{"action":"load"}`); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{legacy, tool.baseDir} {
		if data, err := os.ReadFile(filepath.Join(dir, "note.txt")); err != nil || string(data) != "legacy data" {
			t.Fatalf("migration lost data in %s: %v", dir, err)
		}
	}
}
