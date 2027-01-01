package mod_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestCheckDashboardPackOffline(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("HOME", dir)
	t.Setenv("PATH", dir)
	array := "[" + portableDashboard + "," + linkDashboard + "]"
	for _, raw := range []string{array, packHeader + array + "}"} {
		const path = "Private.json"
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		report, err := mod.CheckDashboardPack(path)
		if err != nil || report != (mod.DashboardPackCheck{Valid: true, Templates: 2}) {
			t.Fatalf("unexpected report %+v, %v", report, err)
		}
		data, err := json.Marshal(report)
		if err != nil || string(data) != `{"valid":true,"templates":2}` {
			t.Fatalf("unexpected JSON %s: %v", data, err)
		}
		files, err := os.ReadDir(dir)
		if err != nil || len(files) != 1 {
			t.Fatal("check created runtime state", err)
		}
		content, err := os.ReadFile(path)
		if err != nil || string(content) != raw {
			t.Fatal("check changed source", err)
		}
	}
}

func TestCheckDashboardPackSafeFailures(t *testing.T) {
	good := packHeader + "[" + portableDashboard + "]}"
	for name, path := range map[string]string{
		"missing":         filepath.Join(t.TempDir(), "Private.json"),
		"empty":           packFile(t, "[]"),
		"malformed":       packFile(t, `{"private":`),
		"secret key":      packFile(t, strings.Replace(good, "templates", "private", 1)),
		"unsupported":     packFile(t, strings.Replace(good, "1", "3", 1)),
		"oversize":        packFile(t, good+strings.Repeat(" ", 16<<10)),
		"bad second item": packFile(t, packHeader+"["+portableDashboard+`,{"title":"Private2","view":[{"kind":"button","action":"private"}]}]}`),
	} {
		t.Run(name, func(t *testing.T) {
			report, err := mod.CheckDashboardPack(path)
			if err == nil || report.Valid || report.Templates != 0 || report.Issue == "" || report.Issue != err.Error() {
				t.Fatalf("expected a single safe issue: %+v, %v", report, err)
			}
			if strings.Contains(strings.ToLower(report.Issue), "private") || strings.ContainsAny(report.Issue, "/\x1b\n") || len(report.Issue) > 192 {
				t.Fatal("unsafe diagnostic")
			}
			_, expected := mod.LoadDashboardTemplates(path)
			if expected == nil || expected.Error() != report.Issue {
				t.Fatal("diagnostic differed from local loader")
			}
			raw, err := json.Marshal(report)
			if err != nil || string(raw) != `{"valid":false,"templates":0,"issue":"`+report.Issue+`"}` {
				t.Fatalf("unexpected JSON %s %v", raw, err)
			}
		})
	}
}
