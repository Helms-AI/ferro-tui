package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestMarkedOrderFlow(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.prefs.Agent = "offline"
	w.attachment = "private notes"
	const request = "Create a dashboard called Ops from a template"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	typeText(w, "Git dashboard")
	if rows := w.options(); w.menu != dashboardStarterMenu || len(rows) != 1 || rows[0].label != "Git dashboard" {
		t.Fatal("missing Git dashboard")
	}
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "monitor")
	if rows := w.options(); len(rows) != 2 || rows[0].label != "Agent monitor" {
		t.Fatal("missing Agent monitor")
	}
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyDown)
	b := &w.mods.builder
	filtered := func() {
		t.Helper()
		rows := w.options()
		if w.menu != dashboardStarterMenu || w.query.text() != "monitor" || w.choice != 1 || len(rows) != 2 || rows[1].label != "Test monitor" || w.draft.text() != request || b.history.Revision() != 0 {
			t.Fatal("expected monitor search with second row selected", w.menu, w.choice, w.query.text())
		}
	}
	review := func(first, second string) {
		t.Helper()
		rows := w.options()
		if len(rows) != 2 || !strings.Contains(rows[0].label, first) || !strings.Contains(rows[1].label, second) || b.history.Revision() != 0 || w.draft.text() != request {
			t.Fatal("expected only marked templates in order", first, second, w.menu, w.notice)
		}
	}
	filtered()
	keyboard(w, tcell.KeyCtrlR)
	review("Git dashboard", "Agent monitor")
	keyboard(w, tcell.KeyRight)
	review("Agent monitor", "Git dashboard")
	keyboard(w, tcell.KeyEscape)
	filtered()
	keyboard(w, tcell.KeyCtrlR)
	review("Agent monitor", "Git dashboard")
	keyboard(w, tcell.KeyEnter)
	preview := b.preview.entry
	if w.menu != builderMenu || b.history.Revision() != 2 || preview.Title != "Ops" || len(preview.View) != 1 || preview.View[0].Kind != "tabs" || len(preview.View[0].Children) != 2 {
		t.Fatal("expected combined Ops preview", w.menu, w.notice)
	}
	tabs := preview.View[0].Children
	if tabs[0].Label != "Agent monitor" || tabs[1].Label != "Git dashboard" {
		t.Fatal("preview lost reviewed order")
	}
	if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
		t.Fatal("unexpected write, dispatch or lost context", err)
	}
}
