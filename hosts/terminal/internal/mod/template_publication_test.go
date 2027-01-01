package mod

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPublishTemplateDocument(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "team.json")
	doc := TemplateDocument(`{"layout_version":1}`)
	for _, bad := range []string{"mod.json", "mods.json", "script.sh"} {
		if doc.Create(filepath.Join(dir, bad)) == nil {
			t.Fatal(bad)
		}
	}
	if TemplateDocument("broken").Create(path) == nil {
		t.Fatal("invalid json")
	}
	if err := doc.Create(path); err != nil {
		t.Fatal(err)
	}
	if TemplateDocument("{}").Create(path) == nil {
		t.Fatal("overwrote template")
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != string(doc) {
		t.Fatal("changed template")
	}
}
