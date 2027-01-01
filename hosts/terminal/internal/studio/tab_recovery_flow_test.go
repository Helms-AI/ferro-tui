package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestTabRecoveryFlow(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.prefs.Agent = "offline"
	w.attachment = "private notes"
	const request = "Create a dashboard called Ops from a template"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	names := []string{"Test monitor", "Git dashboard", "Project explorer"}
	for _, name := range names {
		typeText(w, name)
		if rows := w.options(); w.menu != dashboardStarterMenu || len(rows) != 1 || rows[0].label != name {
			t.Fatal("missing template", name, w.notice)
		}
		keyboard(w, tcell.KeyTab)
		keyboard(w, tcell.KeyCtrlU)
	}
	// Keep the conflicting third selection outside the current search.
	typeText(w, "Git dashboard")
	if len(w.options()) != 1 {
		t.Fatal("expected one visible selection")
	}
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	checkReview := func(count int) {
		t.Helper()
		rows := w.options()
		if !w.reviewingMarks() || len(rows) != count || w.draft.text() != request || b.history.Revision() != 0 {
			t.Fatal("expected automatic review without losing Chat or opening partial preview", w.menu, w.notice)
		}
		for i, row := range rows {
			if !strings.Contains(row.label, names[i]) {
				t.Fatal("lost mark order", row.label)
			}
		}
	}
	checkReview(3)
	if w.choice != 2 {
		t.Fatal("expected conflicting Project explorer selected", w.choice)
	}
	screen := composerScreen(t, 110, 32)
	w.paint(screen)
	if text := screenText(screen); !strings.Contains(text, "Duplicate link") || !strings.Contains(text, "Runs") || !strings.Contains(text, "Project explorer") {
		t.Fatal("expected visible duplicate Runs link guidance", text)
	}
	keyboard(w, tcell.KeyTab)
	checkReview(2)
	keyboard(w, tcell.KeyEnter)
	preview := b.preview.entry
	if w.menu != builderMenu || w.draft.text() != "" || b.history.Revision() != 2 || preview.Title != "Ops" || len(preview.View) != 1 || preview.View[0].Kind != "tabs" || len(preview.View[0].Children) != 2 {
		t.Fatal("expected recovered Ops preview", w.menu, w.notice)
	}
	for i, tab := range preview.View[0].Children {
		if tab.Label != names[i] {
			t.Fatal("preview changed remaining tab order", tab.Label)
		}
	}
	if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
		t.Fatal("unexpected registration, dispatch or lost context", err)
	}
}
