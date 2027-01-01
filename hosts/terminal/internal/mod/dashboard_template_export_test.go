package mod_test

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func exportSource(t *testing.T, m mod.Manifest) (*mod.Catalog, mod.Entry) {
	t.Helper()
	c, _ := catalog(t)
	if err := c.Create(t.TempDir(), m); err != nil {
		t.Fatal(err)
	}
	return c, one(t, c)
}

func TestExportDashboardTemplate(t *testing.T) {
	m := previousDesign(t)
	c, e := exportSource(t, m)
	if err := c.SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	e = one(t, c)
	if !e.ChatEnabled {
		t.Fatal("missing grant fixture")
	}
	want, err := mod.Dashboard(m.Title, dashboardView())
	if err != nil {
		t.Fatal(err)
	}
	// The caller can mutate a scan result. Export only the verified source.
	e.Title = "caller"
	e.View[0].Children[0].Children[0].Binding = "private"
	e.Commands[0].Action = "exec"
	dir := t.TempDir()
	t.Chdir(dir)
	const out = "Project template.json"
	if err := e.ExportDashboardTemplate(out); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(out)
	if err != nil || !bytes.HasPrefix(raw, []byte("[")) || !bytes.HasSuffix(raw, []byte("\n")) {
		t.Fatal("missing newline or output", err)
	}
	info, err := os.Stat(out)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("expected private file", err)
	}
	for _, forbidden := range []string{`"id"`, `"commands"`, `"menu"`, `"after"`, `"schema_version"`, e.Name, e.Path, e.Digest, "private", "caller"} {
		if bytes.Contains(raw, []byte(forbidden)) {
			t.Fatal("non-design data in export", forbidden)
		}
	}
	pack, err := mod.LoadDashboardTemplates(out)
	if err != nil || len(pack) != 1 || !reflect.DeepEqual(pack[0], want) {
		t.Fatal("expected portable preview", err)
	}
	if current := one(t, c); !current.ChatEnabled || current.Digest != e.Digest || current.CanRestore {
		t.Fatal("changed registration or grants")
	}
}

func rejectExport(t *testing.T, e mod.Entry, path string) {
	t.Helper()
	for _, export := range []func(string) error{e.ExportDashboardTemplate, e.ExportDashboardPack} {
		err := export(path)
		if err == nil || len(err.Error()) > 120 || strings.Contains(strings.ToLower(err.Error()), "private") || strings.ContainsAny(err.Error(), "\n\x1b/") {
			t.Fatalf("expected safe refusal, got %v", err)
		}
	}
}

func TestExportDashboardTemplateDestinations(t *testing.T) {
	c, e := exportSource(t, previousDesign(t))
	dir := t.TempDir()
	t.Chdir(dir)
	for _, name := range []string{"", "Private", "Private.txt", "Private.json/", "Private\n.json", "mod.json", "MOD.JSON", "mods.json", "Mods.json", "Private.plugin.json", "Private.FERRO-MOD.json", "missing/Private.json", ".json"} {
		rejectExport(t, e, name)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatal("created reserved output", files, err)
	}
	if err := os.WriteFile("Private.json", []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("Private.json", "link.json"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("missing.json", "dangling.json"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Private.json", "link.json", "dangling.json"} {
		rejectExport(t, e, name)
	}
	if raw, err := os.ReadFile("Private.json"); err != nil || string(raw) != "keep" {
		t.Fatal("overwrote existing data", err)
	}
	for _, name := range []string{"link.json", "dangling.json"} {
		if _, err := os.Readlink(name); err != nil {
			t.Fatal("replaced symlink", err)
		}
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 3 {
		t.Fatal("unexpected output or temporary files", files, err)
	}
	if one(t, c).ChatEnabled {
		t.Fatal("unexpected grant")
	}
}

func TestExportDashboardTemplateGuards(t *testing.T) {
	for _, kind := range []string{"disabled", "removed", "stale", "invalid", "deleted", "form", "wrong ID", "unregistered", "symlink"} {
		t.Run(kind, func(t *testing.T) {
			m := previousDesign(t)
			if kind == "form" {
				m = sample("greet")
			}
			c, e := exportSource(t, m)
			var err error
			switch kind {
			case "disabled":
				err = c.SetEnabled(e.Path, false)
			case "removed":
				err = c.Unregister(e.Path)
			case "stale":
				err = os.WriteFile(e.Path, []byte(e.Source+" "), 0600)
			case "invalid":
				err = os.WriteFile(e.Path, []byte("{"), 0600)
				e = one(t, c)
			case "deleted":
				err = os.Remove(e.Path)
			case "wrong ID":
				e.ID = "other"
			case "unregistered":
				e = mod.Entry{Manifest: m, Path: e.Path, Digest: e.Digest}
			case "symlink":
				target := filepath.Join(t.TempDir(), "other.json")
				if err := os.Rename(e.Path, target); err != nil {
					t.Fatal(err)
				}
				err = os.Symlink(target, e.Path)
			}
			if err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(t.TempDir(), "Private.json")
			rejectExport(t, e, out)
			if _, err := os.Lstat(out); !os.IsNotExist(err) {
				t.Fatal("unexpected export", err)
			}
		})
	}
}

func TestDashboardExportPath(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	parent, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	const name = "Local design.json"
	got, err := mod.DashboardExportPath(name)
	if err != nil || got != filepath.Join(parent, name) {
		t.Fatal("expected canonical destination", got, err)
	}
	for _, path := range []string{"Private.plugin.json", "Private.json/", "missing/Private.json", "mods.json", "mod.json", "Private.json\n"} {
		if path, err := mod.DashboardExportPath(path); err == nil || path != "" || strings.Contains(err.Error(), "Private") {
			t.Fatal("unsafe destination", path, err)
		}
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatal("validation wrote files", err)
	}
}

func TestExportDashboardPack(t *testing.T) {
	c, e := exportSource(t, previousDesign(t))
	if err := c.SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	e = one(t, c)
	dir := t.TempDir()
	legacy := filepath.Join(dir, "legacy.json")
	if err := e.ExportDashboardTemplate(legacy); err != nil {
		t.Fatal(err)
	}
	array, err := os.ReadFile(legacy)
	if err != nil {
		t.Fatal(err)
	}
	// The saved design is authoritative, even after the caller edits the snapshot.
	e.Title = "Private"
	e.View[0].Children[0].Children[0].Binding = "private"
	e.Commands[0].Action = "exec"
	out := filepath.Join(dir, "versioned.json")
	if err := e.ExportDashboardPack(out); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(out)
	if err != nil || string(raw) != packHeader+strings.TrimSuffix(string(array), "\n")+"}\n" {
		t.Fatal("expected only the exported title and view in a v1 pack", err)
	}
	if info, err := os.Stat(out); err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("expected private file", err)
	}
	if report, err := mod.CheckDashboardPack(out); err != nil || report != (mod.DashboardPackCheck{Valid: true, Templates: 1}) {
		t.Fatal(report, err)
	}
	want := removalPreview(t, dashboardView())
	if got, err := mod.LoadDashboardTemplates(out); err != nil || len(got) != 1 || !reflect.DeepEqual(got[0], want) {
		t.Fatal("dashboard did not round trip", err)
	}
	if current := one(t, c); !current.ChatEnabled || current.Digest != e.Digest || current.CanRestore {
		t.Fatal("changed registration or grants")
	}
}
