package studio

import (
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestMetricMarksDraft(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private notes"
	open := func() {
		t.Helper()
		w.draft.set("/mod capabilities")
		keyboard(w, tcell.KeyEnter)
		if w.menu != dashboardGuide {
			t.Fatal("expected dashboard guide", w.menu, w.notice)
		}
	}
	mark := func(id mod.MetricID) {
		t.Helper()
		keyboard(w, tcell.KeyCtrlU)
		typeText(w, string(id))
		if len(w.options()) != 1 {
			t.Fatal("expected one matching metric", id)
		}
		keyboard(w, tcell.KeyCtrlT)
		if w.menu != dashboardGuide || w.mods.builder.history.Revision() != 0 {
			t.Fatal("marking a metric left the guide", w.menu, w.notice)
		}
	}
	open()
	mark(mod.MetricBuild)
	mark(mod.MetricCheck)
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.draft.text() != "" {
		t.Fatal("escape staged a draft")
	}
	open()
	want := []mod.MetricID{mod.MetricBranch, mod.MetricTest}
	for _, id := range want {
		mark(id)
	}
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != "" || b.history.Revision() != 0 || w.confirm != nil || w.busy != "" || len(w.history) != 0 {
		t.Fatal("expected an unsent draft", w.menu, w.notice)
	}
	if got := compositionMetrics(w.draft.text()); !slices.Equal(got, want) {
		t.Fatalf("expected only reopened selection in mark order %v, got draft %q", want, w.draft.text())
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != builderMenu || b.history.Revision() != 1 || b.stage != builderChat || len(b.preview.entry.View) != len(want) || w.draft.text() != "" {
		t.Fatal("expected local dashboard preview", w.menu, w.notice)
	}
	for i, id := range want {
		if row := b.preview.entry.View[i]; row.Kind != "metric" || row.Binding != string(id) {
			t.Fatal("unexpected preview metric", i, row)
		}
	}
	if b.request.Prompt != "" || b.replies != nil || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
		t.Fatal("guide dispatched work or changed Chat")
	}
}
