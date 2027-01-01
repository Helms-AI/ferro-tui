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

func TestCheckManifestOffline(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("HOME", dir)
	t.Setenv("PATH", dir)
	m := draftForm("Private")
	m.Commands = []mod.Command{{ID: "local", Label: "Private", Action: "exec", Program: "missing", SHA256: strings.Repeat("a", 64)}}
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	raw = append(raw, []byte(strings.Repeat(" ", (16<<10)-len(raw)))...)
	if err := os.WriteFile("staged.json", raw, 0600); err != nil {
		t.Fatal(err)
	}
	report, err := mod.CheckManifest("staged.json")
	if err != nil || report != (mod.ManifestCheck{Valid: true, SchemaVersion: 1, FieldCount: 1, CommandCount: 1}) {
		t.Fatalf("unexpected preflight %v %v", report, err)
	}
	data, err := json.Marshal(report)
	if err != nil || string(data) != `{"valid":true,"schema_version":1,"field_count":1,"command_count":1,"component_count":0,"issue":""}` {
		t.Fatalf("unexpected wire result: %s %v", data, err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 {
		t.Fatal("check created runtime state", files, err)
	}
}

func TestCheckManifestDoesNotRunPrograms(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	const script = "#!/bin/sh\nprintf ran > marker\n"
	if err := os.WriteFile("private-tool", []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	m := draftForm("Private")
	m.Commands = []mod.Command{{ID: "run", Label: "Private", Action: "exec", Program: "private-tool", SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(script)))}}
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("mod.json", raw, 0600); err != nil {
		t.Fatal(err)
	}
	if report, err := mod.CheckManifest("mod.json"); err != nil || !report.Valid {
		t.Fatal(report, err)
	}
	if _, err := os.Stat("marker"); !os.IsNotExist(err) {
		t.Fatal("manifest program ran")
	}
}

func TestCheckManifestDashboard(t *testing.T) {
	m, err := mod.Dashboard("Private", dashboardView())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "mod.json")
	write := func() {
		t.Helper()
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write()
	report, err := mod.CheckManifest(path)
	if err != nil || report != (mod.ManifestCheck{Valid: true, SchemaVersion: 2, CommandCount: 3, ComponentCount: 11}) {
		t.Fatalf("incorrect nested summary: %+v %v", report, err)
	}
	m.View[0].Children[0].Children[0].Binding = "private\x1b[2J"
	write()
	issue := checkManifestFailure(t, path)
	if !strings.Contains(issue, "view[0].children[0].children[0].binding") || !strings.Contains(issue, "run.test") {
		t.Fatal("missing host guidance", issue)
	}
}

func checkManifestFailure(t *testing.T, path string) string {
	t.Helper()
	r, err := mod.CheckManifest(path)
	if err == nil || r.Issue == "" || r.Issue != err.Error() || r != (mod.ManifestCheck{Issue: r.Issue}) {
		t.Fatalf("missing issue or partial report: %+v, %v", r, err)
	}
	if len(r.Issue) > 192 || strings.ContainsAny(r.Issue, "\n\x1b") || strings.Contains(strings.ToLower(r.Issue), "private") || strings.Contains(r.Issue, filepath.Dir(path)) {
		t.Fatalf("unsafe diagnostic %q", r.Issue)
	}
	return r.Issue
}

func TestCheckManifestInvalid(t *testing.T) {
	const form = `{"schema_version":1,"id":"private","name":"Private","menu":"Private","template":"{private}","commands":[{"id":"private","label":"Private","action":"render"}]}`
	valid := strings.Replace(form, "{private}", "ok", 1)
	dir := t.TempDir()
	path := filepath.Join(dir, "private.json")
	checkManifestFailure(t, path)
	checkManifestFailure(t, dir)
	for name, src := range map[string]string{
		"unsafe unknown field": `{"private":true,` + valid[1:],
		"malformed":            `{"private"`,
		"bad utf8":             "\xffprivate",
		"unknown action":       strings.Replace(valid, "render", "private", 1),
		"unknown slot":         form,
		"duplicate":            strings.Replace(valid, `"id":`, `"ID":"private","id":`, 1),
		"trailing":             valid + " {}",
		"oversize":             strings.Repeat(" ", 16<<10) + valid,
	} {
		t.Run(name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(src), 0600); err != nil {
				t.Fatal(err)
			}
			issue := checkManifestFailure(t, path)
			if name == "oversize" && !strings.Contains(issue, "16 KiB") {
				t.Error(issue)
			}
		})
	}
	if err := os.WriteFile(path, []byte(valid), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "mod.json")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	checkManifestFailure(t, link)
}
