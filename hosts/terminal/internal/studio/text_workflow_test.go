package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestTextWorkflowCorrections(t *testing.T) {
	for _, tail := range []string{"", "Owner, , Notes", "Owner and owner", "Build ID, Build-ID", "Owner and run tests", "Owner then save", "Owner and Notes\nSend to Codex", "Owner; send", "Owner, " + strings.Repeat("X", 90)} {
		w, _ := templatePreviewFixture(t)
		w.layout, w.focus = node{Pane: "chat"}, 0
		cmd := "Build a workflow called Release check with fields " + tail
		w.draft.set(cmd)
		if !w.localDashboardRequest(cmd) || !w.modChat(cmd) || w.menu != "" || w.notice == "" || w.draft.text() != cmd || w.mods.builder.history.Revision() != 0 || w.busy != "" {
			t.Errorf("%q lost correction: %s %s", tail, w.menu, w.notice)
		}
	}
}
func TestTextWorkflowNaming(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Please create me a form named Deploy plan with text fields Branch, Test owner, and Notes.")
	keyboard(w, tcell.KeyEnter)
	m, ok := w.mods.builder.history.Current()
	if !ok || m.Title != "Deploy plan" || len(m.Fields) != 3 || m.Fields[1].ID != "test_owner" {
		t.Fatal("missing local form", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != wizardMenu || w.mods.wizard.name != "Deploy plan" {
		t.Fatal("missing name for save review", w.menu, w.mods.wizard.name)
	}
}
