package mod_test

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRestoreLastValidSource(t *testing.T) {
	c, cfg := catalog(t)
	if err := c.Create(t.TempDir(), sample("recover")); err != nil {
		t.Fatal(err)
	}
	old := one(t, c)
	if old.CanRestore || c.Restore(old.Path, old.Digest) == nil {
		t.Fatal("unexpected recovery copy")
	}
	next := strings.Replace(old.Source, "Hello", "Howdy", 1)
	if err := c.Save(old.Path, old.Digest, next); err != nil {
		t.Fatal(err)
	}
	one(t, c)
	current := one(t, c)
	if !current.CanRestore || current.Source != next {
		t.Fatal("no recovery after refresh")
	}
	if err := c.Restore(current.Path, current.Digest); err != nil {
		t.Fatal(err)
	}
	if e := one(t, c); e.Source != old.Source {
		t.Fatal("did not restore")
	}
	if err := os.WriteFile(old.Path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	damaged := one(t, c)
	if !damaged.CanRestore || damaged.Supports("codex") {
		t.Fatal("lost last good revision")
	}
	if err := os.WriteFile(old.Path, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := c.Restore(damaged.Path, damaged.Digest); err == nil {
		t.Fatal("overwrote external change")
	}
	again := one(t, c)
	if err := c.Restore(again.Path, again.Digest); err != nil {
		t.Fatal(err)
	}
	clean := one(t, mod.Open(cfg))
	if clean.Source != old.Source || clean.CanRestore || !clean.Supports("codex") {
		t.Fatal("incorrect restored state")
	}
}
func TestWatchedRoots(t *testing.T) {
	c, cfg := catalog(t)
	dir := t.TempDir()
	if err := c.AddRoot(dir); err != nil {
		t.Fatal(err)
	}
	if err := c.AddRoot(dir); err != nil {
		t.Fatal(err)
	}
	roots, err := mod.Open(cfg).Roots()
	real, _ := filepath.EvalSymlinks(dir)
	if err != nil || !slices.Equal(roots, []string{real}) {
		t.Fatal(roots, err)
	}
	write(t, filepath.Join(dir, "mod.json"), sample("found"))
	e := one(t, c)
	if err = c.RemoveRoot(roots[0]); err != nil {
		t.Fatal(err)
	}
	if _, err = e.Invoke("claude", "greet", nil); err == nil {
		t.Fatal("retired entry")
	}
	if len(scan(t, c)) != 0 {
		t.Fatal("stale folder")
	}
	if err = c.AddRoot(dir); err != nil {
		t.Fatal(err)
	}
	if e = one(t, c); !e.Supports("codex") {
		t.Fatal("lost folder")
	}
}
func TestPluginAdapter(t *testing.T) {
	c, _ := catalog(t)
	dir := os.Getenv("PATH")
	binary := filepath.Join(dir, "demo")
	marker := binary + ".ran"
	contents := []byte("#!/bin/sh\n:> " + marker + "\n")
	hash := fmt.Sprintf("%x", sha256.Sum256(contents))
	plugin := binary + ".plugin.json"
	makeSource := func(id, program string) string {
		return fmt.Sprintf(`{"schema_version":1,"id":%q,"label":"Greet","detail":"A CLI","program":%q,"args":["literal; !"],"sha256":%q}`, id, program, hash)
	}
	source := makeSource("demo", "demo")
	if err := os.WriteFile(plugin, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	if len(scan(t, c)) != 0 {
		t.Fatal("uninstalled binary")
	}
	if err := os.WriteFile(binary, contents, 0700); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	if !e.CLI || e.Problem != "" || e.Name != "Greet" || !e.Supports("claude") || e.CanRestore {
		t.Fatal("bad import", e)
	}
	cmd, err := e.Invoke("claude", "run", nil)
	if err != nil || cmd.Command.Risk != "private" || cmd.Command.ExpectedSHA256 != hash || !slices.Equal(cmd.Command.Args, []string{"literal; !"}) {
		t.Fatal(cmd, err)
	}
	if c.Save(e.Path, e.Digest, oneSource(t)) == nil {
		t.Fatal("vendor manifest editable")
	}
	if raw, err := os.ReadFile(plugin); err != nil || string(raw) != source {
		t.Fatal("rewrote vendor source")
	}
	if _, err = os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("detection executed binary")
	}
	for _, bad := range []string{makeSource("other", "demo"), makeSource("demo", "../demo"), makeSource("demo", "other")} {
		if err = os.WriteFile(plugin, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if got := one(t, c); got.Problem == "" || got.CanRestore {
			t.Fatal("unsupported command accepted")
		}
	}
}
func oneSource(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "mod.json")
	write(t, path, sample("blocked"))
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
