package main

import (
	"testing"
)

func TestReadDoc(t *testing.T) {
	app := NewApp("", "", "")
	content, err := app.ReadDoc("docs/HJ212报文工具使用说明.md")
	if err != nil {
		t.Fatalf("ReadDoc failed: %v", err)
	}
	if len(content) == 0 {
		t.Fatal("ReadDoc returned empty content")
	}
	t.Logf("ReadDoc succeeded, length: %d", len(content))
}
