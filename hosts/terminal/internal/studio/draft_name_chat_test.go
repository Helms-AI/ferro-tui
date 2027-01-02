package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestNameWorkflowPreview(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout = node{Pane: "chat"}
	w.history = []turn{{who: "You", body: "Inspect pending changes"}, {who: "Codex", body: "Done"}}
	w.draft.set(reuseConversation)
	w.submit()
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if !b.focus {
		t.Fatal("missing focused workflow")
	}
	typeText(w, "feature/orders")
	keyboard(w, tcell.KeyTab)
	typeText(w, "Name this workflow Release gate")
	keyboard(w, tcell.KeyEnter)
	if b.stage != builderChat || b.history.Revision() != 2 || b.preview.entry.Title != "Release gate" || b.instruction.text() != "" || b.request.Prompt != "" || len(w.mods.entries) != 0 {
		t.Fatal("rename left local preview", w.notice, b.stage, b.preview.entry.Title)
	}
	keyboard(w, tcell.KeyCtrlZ)
	if b.preview.entry.Title != "Reusable workflow" {
		t.Fatal("undo lost default")
	}
	keyboard(w, tcell.KeyCtrlY)
	if b.preview.textField().text() != "feature/orders" {
		t.Fatal("lost preview answer")
	}
	keyboard(w, tcell.KeyCtrlS)
	if w.mods.wizard.name != "Release gate" || len(w.mods.entries) != 0 {
		t.Fatal("missing save review", w.notice)
	}
}

func TestNamePreviewConflict(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	w.draft.set("Create a PR review form called Release gate")
	w.submit()
	b := &w.mods.builder
	if b.focus {
		keyboard(w, tcell.KeyTab)
	}
	const text = "Rename this form to Quality"
	typeText(w, text)
	keyboard(w, tcell.KeyEnter)
	if b.history.Revision() != 1 || b.stage != builderChat || b.instruction.text() != text || !strings.Contains(w.notice, "already in use") || b.request.Prompt != "" {
		t.Fatal("expected correctable local conflict", w.notice, b.stage)
	}
}

func TestRetitleSavedDashboardPreview(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	w.draft.set("Edit dashboard Quality: Rename this dashboard to Quality metrics")
	w.submit()
	b := &w.mods.builder
	if b.history.Revision() != 2 || b.preview.entry.Title != "Quality metrics" || b.original == nil || b.original.ID != e.ID || !e.Current() || b.request.Prompt != "" {
		t.Fatal("expected title preview on same dashboard", w.notice)
	}
}
