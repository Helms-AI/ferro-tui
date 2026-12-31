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

func TestRejectInvalidContributions(t *testing.T) {
	for _, change := range []func(*mod.Manifest){
		func(m *mod.Manifest) { m.Name = "\x1b[2J" },
		func(m *mod.Manifest) { m.Fields[0].Kind = "unknown" },
		func(m *mod.Manifest) { m.Fields[0].Kind = "select"; m.Fields[0].Options = []string{"a", "a"} },
		func(m *mod.Manifest) { m.Fields[0].Kind = "toggle"; m.Fields[0].Default = "maybe" },
		func(m *mod.Manifest) { m.Commands[0].Action = "private.secret" },
		func(m *mod.Manifest) { m.Commands[0].Args = []string{"--hidden"} },
		func(m *mod.Manifest) {
			m.Commands[0].Action = "exec"
			m.Commands[0].Program = "../binary"
			m.Commands[0].SHA256 = strings.Repeat("a", 64)
		},
		func(m *mod.Manifest) { m.Commands = append(m.Commands, m.Commands[0]) },
		func(m *mod.Manifest) { m.Fields = append(m.Fields, m.Fields[0]) },
		func(m *mod.Manifest) { m.Template = "{absent}" },
		func(m *mod.Manifest) { m.Before = "Any" },
	} {
		m := sample("hello")
		change(&m)
		if mod.Validate(m) == nil {
			t.Fatalf("accepted %+v", m)
		}
	}
}

func TestCLISidecar(t *testing.T) {
	c, _ := catalog(t)
	dir := os.Getenv("PATH")
	binary := filepath.Join(dir, "example")
	marker := filepath.Join(dir, "ran")
	content := []byte("#!/bin/sh\n:> " + marker + "\n")
	m := sample("plugin")
	m.Commands = []mod.Command{{ID: "print", Label: "Print", Action: "exec", Program: "example", Args: []string{"arg={name}"}, SHA256: fmt.Sprintf("%x", sha256.Sum256(content))}}
	write(t, binary+".ferro-mod.json", m)
	if len(scan(t, c)) != 0 {
		t.Fatal("discovered absent CLI")
	}
	if err := os.WriteFile(binary, content, 0700); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	if !e.CLI || !e.Supports("codex") {
		t.Fatal(e)
	}
	value := "Ada; $(do-not-run) {name}"
	a, err := e.Invoke("codex", "print", map[string]string{"name": value})
	if err != nil || a.Command.Risk != "private" || !slices.Equal(a.Command.Args, []string{"arg=" + value}) || a.Command.ExpectedSHA256 != m.Commands[0].SHA256 || !filepath.IsAbs(a.Command.Program) {
		t.Fatal(a, err)
	}
	if _, err = os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("detection executed CLI")
	}
	if err = os.WriteFile(binary, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err = e.Invoke("codex", "print", nil); err == nil {
		t.Fatal("stale CLI was authorized")
	}
	if v := one(t, c); v.Problem == "" || v.Supports("codex") {
		t.Fatal("bad digest accepted")
	}
	if err = os.WriteFile(binary, content, 0700); err != nil {
		t.Fatal(err)
	}
	if v := one(t, c); v.Problem != "" {
		t.Fatal(v)
	}
	if err = c.Unregister(e.Path); err != nil {
		t.Fatal(err)
	}
	if len(scan(t, c)) != 0 {
		t.Fatal("forgot manual exclusion")
	}
}

func TestIsolation(t *testing.T) {
	c, _ := catalog(t)
	dir := t.TempDir()
	if err := c.Create(filepath.Join(dir, "okay"), sample("ok")); err != nil {
		t.Fatal(err)
	}
	first := one(t, c)
	if err := c.AddRoot(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mod.json"), []byte(`{"unknown":1}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "other"), 0700); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "other", "mod.json"), sample("ok"))
	entries := scan(t, c)
	if len(entries) != 3 {
		t.Fatal("missing entries", entries)
	}
	for _, e := range entries {
		if e.Supports("claude") != (e.Path == first.Path) {
			t.Fatal("duplicate stole identity", e)
		}
	}
	if err := c.Unregister(first.Path); err != nil {
		t.Fatal(err)
	}
	if len(scan(t, c)) != 2 {
		t.Fatal("auto-registered a forgotten path")
	}
}
func TestSafetyChecks(t *testing.T) {
	c, _ := catalog(t)
	dir := t.TempDir()
	external := filepath.Join(t.TempDir(), "mod.json")
	write(t, external, sample("actual"))
	if err := os.Symlink(external, filepath.Join(dir, "mod.json")); err != nil {
		t.Fatal(err)
	}
	if err := c.Register(dir); err == nil {
		t.Fatal("linked manifest accepted")
	}
	if err := c.Save(external, "", "{}"); err == nil {
		t.Fatal("unregistered save succeeded")
	}
	if err := c.Create(t.TempDir(), sample("first")); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	if err := c.Save(e.Path, e.Digest, "{"); err == nil {
		t.Fatal("invalid save succeeded")
	}
	if err := os.WriteFile(e.Bindings[0].Path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Invoke(e.Bindings[0].Provider, "greet", nil); err == nil {
		t.Fatal("bad adapter allowed to run")
	}
	old := one(t, c)
	if old.Bindings[0].Problem == "" || old.Supports(e.Bindings[0].Provider) || !old.Supports("claude") {
		t.Fatal("bad adapter active")
	}
}
func TestSelectToggleAndRender(t *testing.T) {
	c, _ := catalog(t)
	m := sample("form")
	m.Fields = []mod.Field{{ID: "name", Label: "Select", Kind: "select", Options: []string{"A", "B"}}, {ID: "show", Label: "Show", Kind: "toggle"}}
	m.Template = "{name} {show}"
	if err := c.Create(t.TempDir(), m); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	if _, err := e.Invoke("codex", "greet", map[string]string{"name": "C"}); err == nil {
		t.Fatal("bad choice")
	}
	if _, err := e.Invoke("codex", "greet", map[string]string{"show": "X"}); err == nil {
		t.Fatal("bad toggle")
	}
	a, err := e.Invoke("codex", "greet", nil)
	if err != nil || a.Template != "A false" {
		t.Fatal(a, err)
	}
}
