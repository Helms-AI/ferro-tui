package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestMoveSelectedDashboardTab(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Build a Git dashboard")
	w.submit()
	keyboard(w, tcell.KeyTab)
	typeText(w, "Add Agent monitor as a tab")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	s := composerScreen(t, 140, 30)
	w.paint(s)
	typeText(w, "Move this tab first")
	keyboard(w, tcell.KeyEnter)
	check := func(index int) {
		t.Helper()
		if len(b.preview.dashboard.cells) != 0 {
			t.Fatal("stale hit targets")
		}
		w.paint(s)
		if b.preview.entry.View[0].Children[index].Label != "Agent monitor" || !strings.Contains(screenText(s), "Agent requests") {
			t.Fatal(b.turns, w.notice)
		}
	}
	check(0)
	keyboard(w, tcell.KeyCtrlZ)
	check(1)
	keyboard(w, tcell.KeyCtrlY)
	check(0)
	if len(w.runs.latest) != 0 || w.busy != "" || w.confirm != nil || b.request.Prompt != "" {
		t.Fatal("move dispatched")
	}
}
func TestMoveTabInNamedDashboard(t *testing.T) {
	m, err := mod.DashboardComponentExample("tabs")
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "team", "Team"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Edit dashboard Team: Move tab Checks first")
	w.submit()
	b := &w.mods.builder
	if b.history.Revision() != 2 || b.preview.entry.View[0].Children[0].Label != "Checks" || !e.Current() {
		t.Fatal(w.notice, b.turns)
	}
	if !strings.Contains(b.turns[len(b.turns)-1].result, "Checks") {
		t.Fatal("missing move summary", b.turns)
	}
}

func TestTabMoveHistoryRequiresPureReorder(t *testing.T) {
	m, err := mod.DashboardComponentExample("tabs")
	if err != nil {
		t.Fatal(err)
	}
	var v draftPreview
	v.update(m)
	v.selectRootTab(1)
	next, err := mod.DashboardComponentExample("tabs")
	if err != nil {
		t.Fatal(err)
	}
	tabs := rootTabs(next)
	tabs[0], tabs[1] = tabs[1], tabs[0]
	if v.movedHistoryTab(next) != 0 {
		t.Fatal("lost exact reorder")
	}
	tabs[1].Label = "Replacement"
	if v.movedHistoryTab(next) != -1 {
		t.Fatal("followed a changed tab set")
	}
}
