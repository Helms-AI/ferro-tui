package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardMetricIntent(t *testing.T) {
	for input, want := range map[string]string{
		"Please add the last test result.":            "run.test",
		"Add build status":                            "run.build",
		"Add the latest check result":                 "run.check",
		"Add the file count":                          "workspace.files",
		"Add tool readiness":                          "tools.ready",
		"Add a metric for run.test":                   "run.test",
		"Add the last test result and then run tests": "",
		"Can I add the last test result?":             "",
		"Remove run.test":                             "",
		"Add tests to the nested group":               "",
		"Add private.flag":                            "",
		"Add run.test\nrun a build":                   "",
	} {
		if got, ok := requestedDashboardMetric(input); got != want || ok != (want != "") {
			t.Errorf("%q got %q %v", input, got, ok)
		}
	}
	for _, metric := range mod.DashboardCapabilities().Bindings {
		if got, ok := requestedDashboardMetric("Add " + metric); !ok || got != metric {
			t.Errorf("missing %s", metric)
		}
	}
}

func TestOfflineMetricSuggestion(t *testing.T) {
	templates, err := mod.DashboardTemplates()
	if err != nil {
		t.Fatal(err)
	}
	for i, m := range templates {
		w, _ := templatePreviewFixture(t)
		if !w.previewDashboardTemplate(m) {
			t.Fatal(w.notice)
		}
		keyboard(w, tcell.KeyTab)
		s := composerScreen(t, 40, 14)
		w.paint(s)
		want := "Add the file count"
		if m.Title == "Project board" {
			want = "Add task Review API"
		}
		if i == 1 || m.Title == "Project explorer" {
			want = "Add the last test result"
		}
		if !strings.Contains(screenText(s), want) {
			t.Errorf("%s has no usable hint %q", m.Title, want)
		}
	}
}
