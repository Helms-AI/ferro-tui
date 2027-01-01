package mod_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const packHeader = `{"pack_version":1,"dashboard_schema":2,"templates":`
const linkDashboard = `{"title":"Links","view":[{"kind":"navigate","value":"mods.paused"}]}`

func packFile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Private.json")
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDashboardPackCompatibility(t *testing.T) {
	legacy := "[" + portableDashboard + "," + linkDashboard + "]"
	want, err := mod.LoadDashboardTemplates(packFile(t, legacy))
	if err != nil {
		t.Fatal(err)
	}
	raw := " \n" + packHeader + legacy + "}"
	path := packFile(t, raw+strings.Repeat(" ", (16<<10)-len(raw)))
	got, err := mod.LoadDashboardTemplates(path)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal("expected equivalent ordered drafts", err)
	}
	got[0].View[0].Binding = "modified"
	got[1].Commands[0].Action = "exec"
	again, err := mod.LoadDashboardTemplates(path)
	if err != nil || !reflect.DeepEqual(again, want) {
		t.Fatal("preview mutation escaped", err)
	}
	var d mod.Draft
	if d.Push(again[1]) != nil || d.AddSavedSection(again[0]) != nil {
		t.Fatal("cannot compose portable dashboards")
	}
	composed, _ := d.Current()
	if !reflect.DeepEqual(composed.Commands, again[0].Commands) || d.AddDashboardSection("Mod health") == nil || !d.Undo() {
		t.Fatal("composition lost derived commands, link checks or undo")
	}
}

func TestDashboardPackVersionRejection(t *testing.T) {
	for _, header := range []string{
		`{"pack_version":2,"dashboard_schema":2,`,
		`{"pack_version":1,"dashboard_schema":3,`,
		`{"pack_version":1,`,
		`{"dashboard_schema":2,`,
	} {
		path := packFile(t, header+`"templates":[`+portableDashboard+`]}`)
		result, err := mod.LoadDashboardTemplates(path)
		if result != nil || err == nil || err.Error() != "Expected pack_version 1 and dashboard_schema 2" {
			t.Fatalf("missing safe guidance: %v", err)
		}
	}
}

func TestDashboardPackStrict(t *testing.T) {
	good := packHeader + "[" + portableDashboard + "]}"
	for name, raw := range map[string]string{
		"empty":             packHeader + "[]}",
		"missing":           `{"pack_version":1,"dashboard_schema":2}`,
		"invalid version":   strings.Replace(good, `"pack_version":1`, `"pack_version":"private"`, 1),
		"duplicate version": strings.Replace(good, `"pack_version":1`, `"pack_version":2,"PACK_VERSION":1`, 1),
		"unknown":           strings.Replace(good, `"templates"`, `"private":true,"templates"`, 1),
		"trailing":          good + " true",
		"registration":      strings.Replace(good, `"title"`, `"menu":"Private","title"`, 1),
		"commands":          strings.Replace(good, `"title"`, `"commands":[],"title"`, 1),
		"route":             strings.Replace(good, `"view"`, `"route":"Private","view"`, 1),
		"duplicate title":   packHeader + "[" + portableDashboard + "," + portableDashboard + "]}",
		"later exec":        packHeader + "[" + portableDashboard + `,{"title":"Private action","view":[{"kind":"button","action":"exec"}]}]}`,
		"oversize":          good + strings.Repeat(" ", (16<<10)+1-len(good)),
	} {
		t.Run(name, func(t *testing.T) { rejectTemplateFile(t, packFile(t, raw)) })
	}
}
