package mod_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestExportWorkflowTemplate(t *testing.T) {
	m := sample("private")
	m.Fields[0].Default = "private"
	m.Fields = append(m.Fields, mod.Field{ID: "level", Label: "Level", Kind: "select", Options: []string{"A", "B"}, Default: "B"})
	m.Template = "Hello {name} · {level}"
	c, e := exportSource(t, m)
	if err := c.SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	e = one(t, c)
	e.Title, e.Template, e.Fields[1].Options[0] = "caller", "caller", "caller"
	t.Chdir(t.TempDir())
	const name = "Team workflow.json"
	path, err := mod.TemplateExportPath(name)
	old, oldErr := mod.DashboardExportPath(name)
	if err != nil || oldErr != nil || path != old || !filepath.IsAbs(path) {
		t.Fatal("template review path", err, oldErr)
	}
	if err := e.ExportWorkflowTemplate(name); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	const expected = `{"pack_version":1,"form_schema":1,"template":{"title":"Welcome","fields":[{"id":"name","label":"Your name","kind":"text"},{"id":"level","label":"Level","kind":"select","options":["A","B"]}],"template":"Hello {name} · {level}","button":"Welcome"}}`
	if err != nil || string(raw) != expected+"\n" {
		t.Fatal("unexpected data in exported design", err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("expected private file", err)
	}
	want := m
	want.ID, want.Name, want.Menu, want.After, want.Submit = "preview", "Preview", "Mods", "", ""
	want.Commands[0].ID = "show"
	want.Fields[0].Default, want.Fields[1].Default = "", ""
	got, err := mod.LoadWorkflowTemplate(path)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal("expected portable workflow", err)
	}
	if current := one(t, c); current.Digest != e.Digest || !current.ChatEnabled || current.Fields[0].Default != "private" {
		t.Fatal("changed registered source")
	}
}

func rejectWorkflowExport(t *testing.T, e mod.Entry, path string) {
	t.Helper()
	err := e.ExportWorkflowTemplate(path)
	if err == nil || len(err.Error()) > 120 || strings.Contains(strings.ToLower(err.Error()), "private") || strings.ContainsAny(err.Error(), "/\n\x1b") {
		t.Fatal("expected safe refusal", err)
	}
}

func TestExportWorkflowTemplateDestinations(t *testing.T) {
	_, e := exportSource(t, sample("greet"))
	dir := t.TempDir()
	t.Chdir(dir)
	for _, name := range []string{"mod.json", "Mods.json", "Private.plugin.json", "Private.FERRO-MOD.json", "Private.txt", "missing/Private.json"} {
		rejectWorkflowExport(t, e, name)
	}
	if err := os.WriteFile("Private.json", []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("absent.json", "link.json"); err != nil {
		t.Fatal(err)
	}
	rejectWorkflowExport(t, e, "Private.json")
	rejectWorkflowExport(t, e, "link.json")
	if raw, err := os.ReadFile("Private.json"); err != nil || string(raw) != "keep" {
		t.Fatal("overwrote existing data", err)
	}
	if _, err := os.Readlink("link.json"); err != nil {
		t.Fatal("replaced symlink")
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 2 {
		t.Fatal("unexpected file creation", err)
	}
}

func TestExportWorkflowTemplateGuards(t *testing.T) {
	for _, kind := range []string{"dashboard", "action", "untitled", "cli", "stale", "disabled", "unregistered", "identity", "expanded"} {
		t.Run(kind, func(t *testing.T) {
			m := sample("greet")
			switch kind {
			case "dashboard":
				m = previousDesign(t)
			case "action":
				m.Commands[0].Action = "build"
			case "untitled":
				m.Title = ""
			}
			c, e := exportSource(t, m)
			var err error
			switch kind {
			case "cli":
				e.CLI = true
			case "stale":
				err = os.WriteFile(e.Path, []byte(e.Source+" "), 0600)
			case "disabled":
				err = c.SetEnabled(e.Path, false)
			case "unregistered":
				err = c.Unregister(e.Path)
			case "identity":
				e.ID = "other"
			case "expanded":
				err = os.WriteFile(e.Path, []byte(strings.Replace(e.Source, m.Template, strings.Repeat("&", 4096), 1)), 0600)
				e = one(t, c)
				if e.Problem != "" {
					t.Fatal("expected valid oversized serialization fixture", e.Problem)
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			rejectWorkflowExport(t, e, filepath.Join(dir, "Private.json"))
			if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
				t.Fatal("published rejected workflow", err)
			}
		})
	}
}
