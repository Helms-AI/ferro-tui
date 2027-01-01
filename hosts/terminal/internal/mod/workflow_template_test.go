package mod_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"golang.org/x/sys/unix"
)

const portableWorkflow = `{"pack_version":1,"form_schema":1,"template":{"title":"Private","fields":[{"id":"owner","label":"Owner","kind":"text"},{"id":"risk","label":"Risk","kind":"select","options":["Low","High"]}],"template":"Review {owner} · {risk}","button":"Show brief"}}`

func TestLoadWorkflowTemplate(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	const file = "Team brief.json"
	data := portableWorkflow + strings.Repeat(" ", (16<<10)-len(portableWorkflow))
	if err := os.WriteFile(file, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	m, err := mod.LoadWorkflowTemplate(file)
	if err != nil {
		t.Fatal(err)
	}
	want := mod.Manifest{SchemaVersion: 1, ID: "preview", Name: "Preview", Menu: "Mods", Title: "Private", Fields: []mod.Field{{ID: "owner", Label: "Owner", Kind: "text"}, {ID: "risk", Label: "Risk", Kind: "select", Options: []string{"Low", "High"}}}, Template: "Review {owner} · {risk}", Commands: []mod.Command{{ID: "show", Label: "Show brief", Action: "render"}}}
	var d mod.Draft
	if !reflect.DeepEqual(m, want) || d.Push(m) != nil {
		t.Fatal("expected only a new render-only preview")
	}
	m.Fields[1].Options[0] = "changed"
	again, err := mod.LoadWorkflowTemplate(filepath.Join(dir, file))
	if err != nil || !reflect.DeepEqual(again, want) {
		t.Fatal("not an independent preview", err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 1 {
		t.Fatal("unexpected file creation")
	}
	if raw, err := os.ReadFile(file); err != nil || string(raw) != data {
		t.Fatal("input changed")
	}
}

func TestLoadWorkflowTemplateGuards(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Private.json")
	reject := func(name string, version bool) {
		t.Helper()
		got, err := mod.LoadWorkflowTemplate(name)
		if err == nil || !reflect.DeepEqual(got, mod.Manifest{}) || len(err.Error()) > 128 || strings.Contains(strings.ToLower(err.Error()), "private") || strings.ContainsAny(err.Error(), "\n/\x1b") {
			t.Fatal("expected safe error and no preview", err)
		}
		if version && (!strings.Contains(err.Error(), "pack_version 1") || !strings.Contains(err.Error(), "form_schema 1")) {
			t.Fatal("missing version guidance", err)
		}
	}
	reject(path, false)
	reject(dir, false)
	if err := os.Symlink(path, path+".link"); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mkfifo(path+".pipe", 0600); err != nil {
		t.Fatal(err)
	}
	write := func(data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(portableWorkflow)
	reject(path+".link", false)
	reject(path+".pipe", false)
	for _, tc := range []struct {
		from, to string
		version  bool
	}{
		{`"pack_version":1`, `"pack_version":2`, true},
		{`"form_schema":1`, `"form_schema":2`, true},
		{`"pack_version":1,`, ``, true},
		{`"form_schema":1`, `"form_schema":1,"form_schema":1`, false},
		{`"pack_version"`, `"Pack_version"`, false},
		{`"title"`, `"title":"A","title"`, false},
		{`"id":"owner"`, `"id":"private","id":"owner"`, false},
		{`"title"`, `"menu":"private","title"`, false},
		{`"fields"`, `"fieldſ"`, false},
		{`"fields"`, `"commands":[{"action":"exec"}],"fields"`, false},
		{`"kind":"text"`, `"kind":"text","default":""`, false},
		{`"kind":"text"`, `"kind":"text","options":null`, false},
		{`"title":"Private"`, `"title":" "`, false},
		{`{owner}`, `{private}`, false},
		{`"risk"`, `"owner"`, false},
		{`"button"`, `"private":"x","button"`, false},
		{`Private`, "\xff", false},
		{`Private`, `Private\u001b`, false},
		{`Review`, strings.Repeat("&", 4096), false},
	} {
		write(strings.Replace(portableWorkflow, tc.from, tc.to, 1))
		reject(path, tc.version)
	}
	for _, src := range []string{portableWorkflow + "{}", "[" + portableWorkflow + "]", portableWorkflow + strings.Repeat(" ", (16<<10)-len(portableWorkflow)+1)} {
		write(src)
		reject(path, false)
	}
}
