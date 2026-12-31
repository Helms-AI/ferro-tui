package mod_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestUnavailableModStillOwnsID(t *testing.T) {
	c, _ := catalog(t)
	if err := c.Create(t.TempDir(), sample("stable")); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	dir := t.TempDir()
	other := sample("stable")
	other.Name = "Other"
	write(t, filepath.Join(dir, "mod.json"), other)
	if err := c.AddRoot(dir); err != nil {
		t.Fatal(err)
	}
	for _, stage := range []string{"disabled", "invalid"} {
		if err := c.SetEnabled(e.Path, stage != "disabled"); err != nil {
			t.Fatal(err)
		}
		if stage == "invalid" {
			if err := os.WriteFile(e.Path, []byte("{"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		entries := scan(t, c)
		if len(entries) != 2 || entries[1].Problem == "" || entries[1].Supports("codex") {
			t.Error("duplicate took over", stage)
		}
	}
}
func TestRemovedSidecarLocation(t *testing.T) {
	c, _ := catalog(t)
	dir := t.TempDir()
	binary := filepath.Join(dir, "demo")
	contents := []byte("#!/bin/sh\nexit 0\n")
	if err := os.WriteFile(binary, contents, 0700); err != nil {
		t.Fatal(err)
	}
	write(t, binary+".ferro-mod.json", sample("sidecar"))
	if err := c.AddRoot(dir); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	if err := c.RemoveRoot(filepath.Dir(e.Path)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Invoke("codex", "greet", nil); err == nil {
		t.Error("retired sidecar can still run")
	}
	t.Setenv("PATH", dir)
	e = one(t, c)
	if err := os.Remove(binary); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Invoke("codex", "greet", nil); err == nil {
		t.Error("missing binary still active")
	}
}
func TestEscapedRegistryPath(t *testing.T) {
	c, cfg := catalog(t)
	other := filepath.Join(t.TempDir(), "other.json")
	write(t, other, sample("other"))
	b, err := json.Marshal([]string{other})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(cfg, "mods.json"), []byte(`{"paths":`+string(b)+"}"), 0600); err != nil {
		t.Fatal(err)
	}
	if entries, err := c.Scan(t.Context(), nil, nil); err == nil && len(entries) != 0 {
		t.Fatal("non-manifest registered")
	}
}
func TestRegistryChangeDuringReconcile(t *testing.T) {
	c, _ := catalog(t)
	if err := c.Create(t.TempDir(), sample("one")); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	var reported bool
	pending, err := c.Scan(t.Context(), []string{"future"}, func(p mod.Progress) {
		if p.Step == 4 && !reported {
			reported = true
			if err := c.SetEnabled(e.Path, false); err != nil {
				t.Fatal(err)
			}
		}
	})
	if !reported {
		t.Fatal("expected progress")
	}
	if err == nil && len(pending) != 0 && pending[0].Supports("future") {
		t.Fatal("activated stale registry")
	}
	if !one(t, c).Disabled {
		t.Fatal("lost concurrent registry update")
	}
}
func TestConcurrentCatalogAccess(t *testing.T) {
	c, _ := catalog(t)
	if err := c.Create(t.TempDir(), sample("one")); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	values := map[string]string{"name": "Ada"}
	done := make(chan error)
	go func() {
		for range 10 {
			entries, err := c.Scan(t.Context(), []string{"codex"}, nil)
			if err != nil {
				done <- err
				return
			}
			entries[0].Commands[0].Label = "mutated"
			entries[0].Fields[0].ID = "changed"
			entries[0].Bindings[0].Commands[0] = "changed"
		}
		done <- nil
	}()
	for range 10 {
		if action, err := e.Invoke("codex", "greet", values); err != nil || action.Template != "Hello Ada" {
			t.Error(action, err)
		}
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if e = one(t, c); e.Fields[0].ID != "name" || e.Commands[0].Label != "Welcome" {
		t.Fatal("unisolated snapshot")
	}
}
func TestProgramReplacementPreservingTime(t *testing.T) {
	c, _ := catalog(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "report")
	contents := []byte("#!/bin/sh\nexit 0\n")
	if err := os.WriteFile(path, contents, 0700); err != nil {
		t.Fatal(err)
	}
	m := sample("program")
	m.Commands = []mod.Command{{ID: "run", Label: "Run", Action: "exec", Program: "report", SHA256: fmt.Sprintf("%x", sha256.Sum256(contents))}}
	if err := c.Create(dir, m); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if e := one(t, c); e.Problem != "" {
			t.Fatal(e.Problem)
		}
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte(strings.Replace(string(contents), "exit 0", "exit 1", 1)), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if e := one(t, c); e.Problem == "" {
		t.Fatal("undetected change")
	}
}

// Model a background refresh of a CLI that has not changed since the last
// scan. In particular, watch overhead should not scale with binary size.
func BenchmarkWatchExecutable(b *testing.B) {
	dir := b.TempDir()
	b.Setenv("PATH", dir)
	c := mod.Open(b.TempDir())
	contents := make([]byte, 16<<20)
	if err := os.WriteFile(filepath.Join(dir, "demo"), contents, 0700); err != nil {
		b.Fatal(err)
	}
	m := sample("bench")
	m.Commands = []mod.Command{{ID: "run", Label: "Run", Action: "exec", Program: "demo", SHA256: fmt.Sprintf("%x", sha256.Sum256(contents))}}
	if err := c.Create(dir, m); err != nil {
		b.Fatal(err)
	}
	refresh := func() {
		entries, err := c.Scan(b.Context(), []string{"codex", "claude"}, nil)
		if err != nil || len(entries) != 1 || !entries[0].Supports("codex") {
			b.Fatal(entries, err)
		}
	}
	refresh()
	for b.Loop() {
		refresh()
	}
}
