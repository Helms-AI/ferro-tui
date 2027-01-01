package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDependencyRepairFlow(t *testing.T) {
	w, workflow := workflowLookupFixture(t)
	t.Cleanup(w.mods.builder.stop)
	m, err := mod.Dashboard("Desk", []mod.Component{
		{Kind: "navigate", Value: "dashboard:overview"},
		{Kind: "navigate", Value: "workflow:lost-gate"},
	})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	saved := *w.modNamed("desk")
	w.layout, w.focus = node{Pane: "chat"}, 0
	const request = "Show dependencies for dashboard Desk"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	typeText(w, "lost-gate")
	b := &w.mods.builder
	checkLocal := func() {
		t.Helper()
		if !saved.Current() || !workflow.Current() || w.draft.text() != request || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
			t.Fatal("repair modified files, consumed Chat or dispatched work", w.notice)
		}
	}
	choose := func() {
		t.Helper()
		if rows := w.options(); w.menu != dependenciesMenu || w.query.text() != "lost-gate" || w.choice != 0 || len(rows) != 1 || !strings.Contains(rows[0].label, "lost-gate") || rows[0].detail != "Missing" {
			t.Fatal("expected filtered missing workflow", w.menu, w.query.text(), w.notice)
		}
		keyboard(w, tcell.KeyCtrlR)
		if rows := w.options(); w.menu != replacementMenu || len(rows) != 1 || rows[0].label != workflow.Name || w.query.text() != "" {
			t.Fatal("expected compatible workflow picker", w.menu, w.notice)
		}
		checkLocal()
	}
	choose()
	keyboard(w, tcell.KeyEscape)
	choose()
	keyboard(w, tcell.KeyEnter)
	checkPreview := func(id string, revision uint64) {
		t.Helper()
		view := b.preview.entry.View
		if w.menu != builderMenu || b.original == nil || b.original.Path != saved.Path || b.history.Revision() != revision || len(view) != 2 || view[0].Value != "dashboard:overview" || view[1].Kind != "navigate" || view[1].Value != "workflow:"+id {
			t.Fatal("expected only the selected workflow link to change", w.menu, w.notice)
		}
		checkLocal()
	}
	checkPreview(workflow.ID, 2)
	keyboard(w, tcell.KeyCtrlZ)
	checkPreview("lost-gate", 3)
	keyboard(w, tcell.KeyCtrlY)
	checkPreview(workflow.ID, 4)
}
