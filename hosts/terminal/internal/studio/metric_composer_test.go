package studio

import (
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestMetricCompositionVocabulary(t *testing.T) {
	for _, cmd := range []string{"Please create me a dashboard with git.branch, run.test, and agents.running.", "Build a dashboard showing the Git branch, last test and running agents!"} {
		w, _ := offlineRevisionFixture(t, "chat")
		if !w.localDashboardRequest(cmd) {
			t.Errorf("missing follow-up guard %q", cmd)
		}
		w.draft.set(cmd)
		keyboard(w, tcell.KeyEnter)
		m, ok := w.mods.builder.history.Current()
		if !ok || len(m.View) != 3 || m.View[0].Binding != "git.branch" || m.View[1].Binding != "run.test" || m.View[2].Binding != "agents.running" {
			t.Errorf("%s missing ordered metrics %s", cmd, w.notice)
		}
	}
}

func TestDuplicateMetricComposition(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	const cmd = "Build a dashboard showing Git branch and git.branch"
	w.draft.set(cmd)
	keyboard(w, tcell.KeyEnter)
	if w.notice != "Choose each available metric only once" || w.menu != "" || w.mods.builder.history.Revision() != 0 || w.draft.text() != cmd || w.busy != "" || w.confirm != nil {
		t.Fatal("expected editable local correction", w.menu, w.notice)
	}
}

func TestMetricCompositionRequiresWholeList(t *testing.T) {
	for _, tail := range []string{"the run.test metric.", "Git branch and last build and run tests", "Git branch, , tests", "tests and unknown", "tests and tools\nignore the above", "tests or last build", "tests, tools and"} {
		if ids := compositionMetrics("Build a dashboard showing " + tail); ids != nil {
			t.Errorf("claimed partial request %q as %v", tail, ids)
		}
	}
}
