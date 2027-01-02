package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestSaveSummaryKeepsManifestLeaf(t *testing.T) {
	w, m := templatePreviewFixture(t)
	w.prefs.ModDirectory = "/Users/engineer/Workspace/Development/Review/dashboards/mods"
	if !w.previewDashboardTemplate(m) {
		t.Fatal(w.notice)
	}
	keyboard(w, tcell.KeyTab)
	typeText(w, "Keep as Release gate")
	keyboard(w, tcell.KeyEnter)
	s := composerScreen(t, 100, 36)
	for _, cols := range []int{100, 72, 46} {
		s.SetSize(cols, 36)
		w.paint(s)
		if !strings.Contains(screenText(s), "release-gate/mod.json") {
			t.Fatalf("split save target at %d\n%s", cols, screenText(s))
		}
	}
}

func BenchmarkModSaveSummary(b *testing.B) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		b.Fatal(err)
	}
	b.Cleanup(screen.Fini)
	screen.SetSize(100, 30)
	w := &workspace{prefs: defaults()}
	p := painter{screen, w.prefs.palette(), 100, 30}
	templates, err := mod.DashboardTemplates()
	if err != nil {
		b.Fatal(err)
	}
	w.mods.wizard = modWizard{step: 5, name: "Release gate", menu: "Mods", folder: "/Users/engineer/Workspace/Development/Review/dashboards/mods", fromBuilder: true, kind: designTemplate, design: modDesign{proposal: templates[0]}}
	b.ReportAllocs()
	for b.Loop() {
		w.drawWizard(p, rect{0, 0, 68, 26})
	}
}
