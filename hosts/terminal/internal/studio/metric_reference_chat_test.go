package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func stagedSharedMetrics(t *testing.T) (*workspace, mod.Entry) {
	t.Helper()
	w, e := offlineRevisionFixture(t, "chat")
	m, err := mod.Dashboard("private child data", []mod.Component{{Kind: "metric", Binding: string(lastBuild), Label: "private child data"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "ci-pulse", "Pulse"
	if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	typeText(w, "Edit dashboard Quality: Add live metrics from dashboard Pulse")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.history.Revision() != 2 || w.confirm != nil || w.busy != "" || !e.Current() {
		t.Fatal("expected local preview", w.menu, w.notice)
	}
	view := b.preview.entry.View
	if len(view) != 2 || view[1].Kind != "metrics" || view[1].Value != "dashboard:ci-pulse" || !strings.Contains(b.turns[0].result, "ci-pulse") {
		t.Fatal(view, b.turns)
	}
	return w, e
}

func TestEditSharedMetrics(t *testing.T) {
	w, e := stagedSharedMetrics(t)
	b := &w.mods.builder
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm == nil || !strings.Contains(w.question, "ci-pulse") || strings.Contains(w.question, "private child data") {
		t.Fatal(w.question)
	}
	typeText(w, "n")
	w.receiveMods(modEvent{done: true, entries: []mod.Entry{e}})
	typeText(w, "Remove live metrics from dashboard ci-pulse")
	keyboard(w, tcell.KeyEnter)
	if len(b.preview.entry.View) != 1 || !e.Current() {
		t.Fatal("orphan reference not removed", w.notice)
	}
	keyboard(w, tcell.KeyCtrlZ)
	if len(b.preview.entry.View) != 2 {
		t.Fatal("undo did not restore reference")
	}
}

func TestEditSharedMetricsLocalGuard(t *testing.T) {
	for _, name := range []string{"Missing", "Quality", "Pulse and run tests"} {
		w, e := offlineRevisionFixture(t, "chat")
		typeText(w, "Edit dashboard Quality: Add live metrics from dashboard "+name)
		keyboard(w, tcell.KeyEnter)
		if w.mods.builder.history.Revision() != 1 || w.confirm != nil || w.busy != "" || w.mods.builder.instruction.text() == "" || !e.Current() {
			t.Fatal(name, w.notice)
		}
	}
}

func TestRevisionReviewSharedMetrics(t *testing.T) {
	w, e := stagedSharedMetrics(t)
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm == nil || !strings.Contains(w.question, "ci-pulse → Last build") || !strings.Contains(w.question, "dashboard:ci-pulse") || strings.Contains(w.question, "private child data") {
		t.Fatal(w.question)
	}
	keyboard(w, tcell.KeyEscape)
	if !e.Current() || w.mods.builder.history.Revision() != 2 {
		t.Fatal("lost pending revision")
	}
}
