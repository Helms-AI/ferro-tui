package mod_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRetiredEntryCannotExecute(t *testing.T) {
	c, _ := catalog(t)
	if err := c.Create(t.TempDir(), sample("stable")); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	// A snapshot remains valid across identical background scans.
	one(t, c)
	if _, err := e.Invoke("codex", "greet", nil); err != nil {
		t.Fatal(err)
	}
	if err := c.SetEnabled(e.Path, false); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Invoke("codex", "greet", nil); err == nil {
		t.Error("disabled Mod can still dispatch")
	}
	if err := c.SetEnabled(e.Path, true); err != nil {
		t.Fatal(err)
	}
	one(t, c)
	if err := c.Unregister(e.Path); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Invoke("", "greet", nil); err == nil {
		t.Error("unregistered Mod can still dispatch")
	}
	if err := c.Save(e.Path, e.Digest, e.Source); err == nil {
		t.Error("can still save after unregister")
	}
}
func TestProviderUnloaded(t *testing.T) {
	c, _ := catalog(t)
	if err := c.Create(t.TempDir(), sample("stable")); err != nil {
		t.Fatal(err)
	}
	prior := one(t, c)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if _, err := c.Scan(ctx, []string{"claude"}, func(p mod.Progress) {
		if p.Step == 4 {
			cancel()
		}
	}); err == nil {
		t.Fatal("activated canceled scan")
	}
	if _, err := prior.Invoke("codex", "greet", nil); err != nil {
		t.Fatal("lost active provider after cancellation", err)
	}
	if _, err := c.Scan(t.Context(), []string{"claude"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := prior.Invoke("codex", "greet", nil); err == nil {
		t.Fatal("invoked a removed provider")
	}
}
func TestOversizedExpansionBlocked(t *testing.T) {
	c, _ := catalog(t)
	m := sample("large")
	m.Template = strings.Repeat("{name}", 512)
	if err := c.Create(t.TempDir(), m); err != nil {
		t.Fatal(err)
	}
	if _, err := one(t, c).Invoke("codex", "greet", map[string]string{"name": strings.Repeat("x", 2048)}); err == nil {
		t.Fatal("unbounded template expansion")
	}
}
func TestCompetingIDs(t *testing.T) {
	c, _ := catalog(t)
	if err := c.Create(t.TempDir(), sample("stable")); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := c.Create(dir, sample("stable")); err == nil {
		t.Fatal("wizard created duplicate identity")
	}
	if _, err := os.Stat(filepath.Join(dir, "mod.json")); !os.IsNotExist(err) {
		t.Fatal("duplicate left a file behind")
	}
}
func TestGeneratedFilesCannotEscape(t *testing.T) {
	c, cfg := catalog(t)
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(cfg, "mod-bindings")); err != nil {
		t.Fatal(err)
	}
	if err := c.Create(t.TempDir(), sample("safe")); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	if len(e.Bindings) != 3 {
		t.Fatal("expected three blocked routes")
	}
	for _, b := range e.Bindings {
		if b.Problem == "" || e.Supports(b.Provider) {
			t.Errorf("symlinked binding destination for %s", b.Provider)
		}
	}
	entries, err := os.ReadDir(outside)
	if err != nil || len(entries) != 0 {
		t.Fatal("created directories outside registry", err)
	}
}
func TestClosedManifestFields(t *testing.T) {
	c, _ := catalog(t)
	if err := c.Create(t.TempDir(), sample("valid")); err != nil {
		t.Fatal(err)
	}
	entry := one(t, c)
	if err := c.Save(entry.Path, entry.Digest, strings.Replace(entry.Source, `"action": "render"`, `"action":"check", "action":"render"`, 1)); err == nil {
		t.Fatal("duplicate action parsed")
	}
	fields, err := json.Marshal(entry.Fields)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Save(entry.Path, entry.Digest, strings.Replace(entry.Source, `"schema_version": 1`, `"schema_version":1, "Fields":`+string(fields), 1)); err == nil {
		t.Fatal("duplicate case variant accepted")
	}
}

func TestRegistryFailureDoesNotLeaveScaffold(t *testing.T) {
	c, cfg := catalog(t)
	if err := os.WriteFile(filepath.Join(cfg, "mods.json"), []byte("{}"), 0400); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := c.Create(dir, sample("one")); err == nil {
		t.Fatal("read-only registry changed")
	}
	if _, err := os.Stat(filepath.Join(dir, "mod.json")); !os.IsNotExist(err) {
		t.Fatal("unregistered scaffold left after error")
	}
}
func TestPausedIdentityAndUnknownInput(t *testing.T) {
	c, _ := catalog(t)
	if err := c.Create(t.TempDir(), sample("one")); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	if _, err := e.Invoke("codex", "greet", map[string]string{"names": "Ada"}); err == nil {
		t.Error("ignored invalid parameter")
	}
	if err := os.WriteFile(e.Path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	paused := one(t, c)
	if !paused.CanRestore {
		t.Fatal("empty file lost recovery")
	}
	if err := c.Create(t.TempDir(), sample("one")); err == nil {
		t.Error("created a new Mod shadowing a paused entry")
	}
}
