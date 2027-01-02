package mod

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestReadTemplateDocument(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "layout.json")
	b := bytes.Repeat([]byte(" "), 64<<10)
	if err := os.WriteFile(f, b, 0600); err != nil {
		t.Fatal(err)
	}
	if raw, err := ReadTemplateDocument(f); err != nil || !bytes.Equal(raw, b) {
		t.Fatal("exact limit", err)
	}
	link := filepath.Join(dir, "linked.json")
	if err := os.Symlink(f, link); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadTemplateDocument(link); err == nil {
		t.Fatal("followed link")
	}
	if err := os.WriteFile(f, append(b, ' '), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadTemplateDocument(f); err == nil {
		t.Fatal("accepted oversized file")
	}
}
