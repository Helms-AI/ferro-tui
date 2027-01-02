package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestChatDependencyRequiresMetricsForDualReference(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "dashboard:pulse"}, {Kind: "metrics", Value: "dashboard:pulse"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, owner := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	const ask = "Please create the missing dashboard pulse for dashboard Desk."
	w.draft.set(ask)
	keyboard(w, tcell.KeyEnter)
	if w.menu != dashboardStarterMenu {
		t.Fatal(w.menu, w.notice)
	}
	typeText(w, "Workspace launcher")
	if len(w.options()) != 1 {
		t.Fatal("missing launcher")
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != dashboardStarterMenu || w.notice == "" {
		t.Fatal("accepted dashboard without metrics")
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.draft.text() != ask || !owner.Current() {
		t.Fatal("lost draft or changed source")
	}
}

func TestMenuCreationRequiresMetricsForDualReference(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "dashboard:pulse"}, {Kind: "metrics", Value: "dashboard:pulse"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, _ := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Show dependencies for dashboard Desk")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlN)
	typeText(w, "Workspace launcher")
	keyboard(w, tcell.KeyEnter)
	if w.menu != dashboardStarterMenu || w.notice == "" {
		t.Fatal("accepted dashboard without metrics")
	}
}
