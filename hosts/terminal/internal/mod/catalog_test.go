package mod_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func sample(id string) mod.Manifest {
	return mod.Manifest{
		SchemaVersion: 1, ID: id, Name: "Greeting", Menu: "Quality", After: "Check project", Title: "Welcome", Submit: "Greet",
		Template: "Hello {name}", Fields: []mod.Field{{ID: "name", Label: "Your name", Kind: "text"}}, Commands: []mod.Command{{ID: "greet", Label: "Welcome", Action: "render"}},
	}
}

func catalog(t *testing.T) (*mod.Catalog, string) {
	t.Helper()
	t.Setenv("PATH", t.TempDir())
	cfg := t.TempDir()
	return mod.Open(cfg), cfg
}

func scan(t *testing.T, c *mod.Catalog) []mod.Entry {
	t.Helper()
	entries, err := c.Scan(t.Context(), []string{"codex", "claude", "ollama"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

func one(t *testing.T, c *mod.Catalog) mod.Entry {
	t.Helper()
	entries := scan(t, c)
	if len(entries) != 1 {
		t.Fatalf("expected one Mod, got %v", entries)
	}
	return entries[0]
}

func write(t *testing.T, path string, m mod.Manifest) {
	t.Helper()
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestCreateUniversal(t *testing.T) {
	c, cfg := catalog(t)
	folder := filepath.Join(t.TempDir(), "Greeting Mod")
	m := sample("greet")
	if err := c.Create(folder, m); err != nil {
		t.Fatal(err)
	}
	if err := c.Create(folder, m); err == nil {
		t.Fatal("scaffold would overwrite")
	}
	e := one(t, mod.Open(cfg))
	if e.Name != m.Name || e.Problem != "" || e.Disabled || !filepath.IsAbs(e.Path) || len(e.Bindings) != 3 {
		t.Fatalf("unexpected entry %+v", e)
	}
	for _, id := range []string{"codex", "claude", "ollama", ""} {
		if !e.Supports(id) {
			t.Fatal("missing provider", id)
		}
		q, err := e.Invoke(id, "greet", map[string]string{"name": "Ada"})
		if err != nil || q.Action != "render" || q.Template != "Hello Ada" {
			t.Fatal(id, q, err)
		}
	}
}

func TestValidate(t *testing.T) {
	if err := mod.Validate(sample("good")); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"../file", "bad id", "Caps", "bad\u001b", ""} {
		if err := mod.Validate(sample(v)); err == nil {
			t.Error("accepted invalid id", v)
		}
	}
}
func TestRegisterAndRemove(t *testing.T) {
	c, cfg := catalog(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "mod.json")
	write(t, path, sample("first"))
	if err := c.Register(dir); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	if err := c.SetEnabled(e.Path, false); err != nil {
		t.Fatal(err)
	}
	if b := one(t, mod.Open(cfg)); !b.Disabled || b.Supports("codex") {
		t.Fatal(b)
	}
	if err := c.SetEnabled(e.Path, true); err != nil {
		t.Fatal(err)
	}
	if err := c.Unregister(e.Path); err != nil {
		t.Fatal(err)
	}
	if len(scan(t, c)) != 0 {
		t.Fatal("still registered")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("source lost")
	}
}
func TestRefreshAndSave(t *testing.T) {
	c, _ := catalog(t)
	dir := t.TempDir()
	if err := c.AddRoot(dir); err != nil {
		t.Fatal(err)
	}
	if len(scan(t, c)) != 0 {
		t.Fatal("nonempty")
	}
	path := filepath.Join(dir, "hello", "mod.json")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	write(t, path, sample("hello"))
	e := one(t, c)
	if e.Source == "" || e.Digest == "" || e.Problem != "" {
		t.Fatal(e.Problem, e.Path)
	}
	if err := c.Save(e.Path, e.Digest, strings.Replace(e.Source, "Hello {name}", "Hi {name}", 1)); err != nil {
		t.Fatal(err)
	}
	if v := one(t, c); v.Template != "Hi {name}" {
		t.Fatal("missing reload", v.Problem)
	}
	if err := c.Save(e.Path, e.Digest, e.Source); err == nil {
		t.Fatal("lost external change")
	}
	if err := os.WriteFile(path, []byte("{\n ?"), 0600); err != nil {
		t.Fatal(err)
	}
	b := one(t, c)
	if b.Template != "Hi {name}" || !strings.Contains(b.Problem, "line 2") || b.Supports("claude") {
		t.Fatal("did not preserve previous version or identify line", b)
	}
	write(t, path, sample("hello"))
	if clean := one(t, c); clean.Problem != "" {
		t.Fatal(clean)
	}
}
func TestBindingChangesAndCancellation(t *testing.T) {
	c, _ := catalog(t)
	if err := c.Create(t.TempDir(), sample("first")); err != nil {
		t.Fatal(err)
	}
	var steps []int
	report := func(p mod.Progress) { steps = append(steps, p.Step) }
	run := func(ctx context.Context, providers ...string) ([]mod.Entry, error) {
		return c.Scan(ctx, providers, report)
	}
	entries, err := run(t.Context(), "codex")
	if err != nil || len(entries) != 1 || len(entries[0].Bindings) != 1 || !slices.Contains(steps, 5) {
		t.Fatal(entries, steps, err)
	}
	b := entries[0].Bindings[0]
	if b.Provider != "codex" || b.Route != "Ferro" || !slices.Contains(b.Commands, "greet") {
		t.Fatal(b)
	}
	if _, err = os.Stat(b.Path); err != nil {
		t.Fatal(err)
	}
	steps = nil
	if _, err = run(t.Context(), "codex"); err != nil || len(steps) != 0 {
		t.Fatal(err, steps)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = run(ctx, "claude"); err == nil {
		t.Fatal("ignored cancellation")
	}
	if _, err = entries[0].Invoke("claude", "greet", nil); err == nil {
		t.Fatal("accepted unloaded provider")
	}
}
