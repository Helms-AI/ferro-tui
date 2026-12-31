package mod_test

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestSaveAndRestoreRejectTakenIDBeforeWriting(t *testing.T) {
	c, _ := catalog(t)
	if err := c.Create(t.TempDir(), sample("first")); err != nil {
		t.Fatal(err)
	}
	first := one(t, c)
	if err := c.Save(first.Path, first.Digest, strings.Replace(first.Source, `"first"`, `"second"`, 1)); err != nil {
		t.Fatal(err)
	}
	editor := one(t, c)
	if !editor.CanRestore {
		t.Fatal("expected valid previous version")
	}
	// Another workspace claims the previous ID while the editor is open.
	if err := c.Create(t.TempDir(), sample("first")); err != nil {
		t.Fatal(err)
	}
	for _, attempt := range []func() error{
		func() error { return c.Restore(editor.Path, editor.Digest) },
		func() error { return c.Save(editor.Path, editor.Digest, first.Source) },
	} {
		if err := attempt(); err == nil || !strings.Contains(err.Error(), "already registered") {
			t.Errorf("wrong rejection %v", err)
		}
		if data, err := os.ReadFile(editor.Path); err != nil || string(data) != editor.Source {
			t.Fatalf("overwrote live file %v", err)
		}
	}
}

func TestSaveClaimsIDAcrossRunningWorkspaces(t *testing.T) {
	c, cfg := catalog(t)
	other := mod.Open(cfg)
	for _, id := range []string{"first", "second"} {
		if err := c.Create(t.TempDir(), sample(id)); err != nil {
			t.Fatal(err)
		}
	}
	first, second := scan(t, c)[0], scan(t, other)[1]
	results := make(chan error, 2)
	save := func(target *mod.Catalog, e mod.Entry) {
		results <- target.Save(e.Path, e.Digest, strings.Replace(e.Source, `"`+e.ID+`"`, `"shared"`, 1))
	}
	go save(c, first)
	go save(other, second)
	a, b := <-results, <-results
	if (a == nil) == (b == nil) {
		t.Fatalf("expected one claim, got %v, %v", a, b)
	}
}
