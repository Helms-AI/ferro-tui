package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestSingleMarkedDashboardKeepsTemplateAcrossSearch(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Create a dashboard called Ops from a template")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "git dashboard")
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "agent monitor")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.history.Revision() != 1 || b.preview.entry.Title != "Ops" || !mod.HasDashboardMetric(b.preview.entry.View, "git.branch") {
		t.Fatalf("expected single marked Git dashboard, got %s %s", w.menu, w.notice)
	}
}
