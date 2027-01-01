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

const portableDashboard = `{"title":"Private","view":[{"kind":"metric","binding":"run.check"},{"kind":"button","action":"test"}]}`

func TestLoadDashboardTemplates(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("HOME", dir)
	t.Setenv("PATH", dir)
	const source = "[" + portableDashboard + `,{"title":"Second","view":[{"kind":"text","value":"OK"}]}]`
	data := source + strings.Repeat(" ", (16<<10)-len(source))
	const filename = "Team dashboards.json"
	if err := os.WriteFile(filename, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	first, err := mod.LoadDashboardTemplates(filename)
	if err != nil || len(first) != 2 {
		t.Fatal("expected ordered local templates", err)
	}
	want, err := mod.Dashboard("Private", []mod.Component{{Kind: "metric", Binding: "run.check"}, {Kind: "button", Action: "test"}})
	if err != nil || !reflect.DeepEqual(first[0], want) || first[1].Title != "Second" {
		t.Fatal("expected only validated previews", err)
	}
	var d mod.Draft
	for _, m := range first {
		if err := d.Push(m); err != nil {
			t.Fatal(err)
		}
	}
	first[0].View[0].Binding = "private"
	first[0].Commands[0].Action = "exec"
	again, err := mod.LoadDashboardTemplates(filepath.Join(dir, filename))
	if err != nil || len(again) != 2 || !reflect.DeepEqual(again[0], want) {
		t.Fatal("reloaded preview changed", err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 {
		t.Fatal("loading created runtime state", err)
	}
	raw, err := os.ReadFile(filename)
	if err != nil || string(raw) != data {
		t.Fatal("loading modified the source", err)
	}
}

func rejectTemplateFile(t *testing.T, path string) {
	t.Helper()
	got, err := mod.LoadDashboardTemplates(path)
	if got != nil || err == nil || len(err.Error()) > 240 || strings.Contains(strings.ToLower(err.Error()), "private") || strings.ContainsAny(err.Error(), "\n\x1b/") {
		t.Fatalf("expected safe error without partial previews, got %v", err)
	}
}

func TestLoadDashboardTemplatesFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Private.json")
	link, pipe := path+".link", path+".fifo"
	if err := os.WriteFile(path, []byte("["+portableDashboard+"]"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mkfifo(pipe, 0600); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{"", dir, path + "/", path + ".missing", path + "\n", link, pipe} {
		rejectTemplateFile(t, input)
	}
}

func TestLoadDashboardTemplatesStrict(t *testing.T) {
	good := "[" + portableDashboard + "]"
	for name, source := range map[string]string{
		"single object":      portableDashboard,
		"empty":              "[]",
		"duplicate title":    "[" + portableDashboard + "," + strings.Replace(portableDashboard, "Private", " private ", 1) + "]",
		"duplicate property": strings.Replace(good, `"title"`, `"Title":"Private","title"`, 1),
		"secret key":         strings.Replace(good, `"title"`, `"Private":"secret","title"`, 1),
		"manifest":           strings.Replace(good, `"title"`, `"commands":[],"title"`, 1),
		"later executable":   "[" + portableDashboard + `,{"title":"Bad","view":[{"kind":"button","action":"exec"}]}]`,
		"invalid binding":    strings.Replace(good, "run.check", "private", 1),
		"trailing":           good + " true",
		"over limit":         good + strings.Repeat(" ", (16<<10)+1-len(good)),
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Private.json")
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			rejectTemplateFile(t, path)
		})
	}
}
