package studio

import (
	"os"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestMetricMarksAcrossGuideSearches(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private notes"
	w.draft.set("/mod capabilities")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "mods.paused")
	if rows := w.options(); w.menu != dashboardGuide || len(rows) != 2 || rows[0].label != "Paused Mods" || rows[1].label != "Link · Paused Mods" {
		t.Fatal("expected a metric and link sharing the same ID", w.menu, w.notice)
	}
	toggle := func(query string) {
		t.Helper()
		keyboard(w, tcell.KeyCtrlT)
		if w.menu != dashboardGuide || w.query.text() != query || w.mods.builder.history.Revision() != 0 {
			t.Fatal("toggle left the filtered guide or opened a preview", w.menu, w.query.text(), w.notice)
		}
	}
	toggle("mods.paused")
	// A link with the same ID must neither add a component nor unmark the metric.
	keyboard(w, tcell.KeyDown)
	if w.choice != 1 {
		t.Fatal("expected the link row")
	}
	toggle("mods.paused")
	for _, id := range []string{"git.branch", "run.test", "git.branch"} {
		keyboard(w, tcell.KeyCtrlU)
		typeText(w, id)
		if rows := w.options(); len(rows) != 1 {
			t.Fatal("expected a single metric", id)
		}
		toggle(id)
	}
	// The visible branch metric was unmarked. Preview only the earlier marks.
	keyboard(w, tcell.KeyTab)
	b := &w.mods.builder
	view := b.preview.entry.View
	if w.menu != builderMenu || b.history.Revision() != 1 || len(view) != 2 {
		t.Fatal("expected one preview with two marked metrics", w.menu, view, w.notice)
	}
	for i, id := range []string{"mods.paused", "run.test"} {
		if view[i].Kind != "metric" || view[i].Binding != id {
			t.Fatal("expected marked metrics in selection order", view)
		}
	}
	if len(b.preview.entry.Commands) != 1 || b.preview.entry.Commands[0].Action != "render" || w.attachment != "private notes" || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 {
		t.Fatal("guide changed Chat or dispatched work", w.notice)
	}
	if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 {
		t.Fatal("preview installed or wrote a Mod", err)
	}
}
