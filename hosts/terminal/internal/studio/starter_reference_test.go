package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardDependencyByStarterID(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "metrics", Value: "dashboard:pulse"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, owner := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	const request = "Create missing dashboard pulse for dashboard Desk using template git-dashboard"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.preview.entry.Title != "pulse" || len(b.preview.entry.ProjectedMetrics()) == 0 || w.draft.text() != request || !owner.Current() {
		t.Fatal("missing local dependency preview", w.menu, w.notice)
	}
}
