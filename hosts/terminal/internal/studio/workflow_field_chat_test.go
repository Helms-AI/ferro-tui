package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestWorkflowVariablePreview(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout = node{Pane: "chat"}
	w.history = []turn{{who: "You", body: "Review feature/orders for regressions"}, {who: "Codex", body: "Done"}}
	w.draft.set(reuseConversation)
	w.submit()
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	typeText(w, "release")
	keyboard(w, tcell.KeyTab)
	typeText(w, `Replace "feature/orders" with a field called Branch`)
	keyboard(w, tcell.KeyEnter)
	if b.stage != builderChat || b.history.Revision() != 2 || !strings.HasPrefix(b.preview.entry.Template, "Review {branch} for regressions") || b.request.Prompt != "" || len(w.mods.entries) != 0 {
		t.Fatal("expected local workflow variable", w.notice, b.preview.entry.Template)
	}
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyDown)
	typeText(w, "feature/refund")
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyCtrlZ)
	if !strings.Contains(b.preview.entry.Template, "feature/orders") {
		t.Fatal("undo lost literal")
	}
	keyboard(w, tcell.KeyCtrlY)
	out, err := b.preview.entry.PreviewTemplate(b.preview.form.values())
	if err != nil || !strings.Contains(out.Template, "Review feature/refund for regressions") || !strings.Contains(out.Template, "Target: release") {
		t.Fatal(out.Template, err)
	}
	keyboard(w, tcell.KeyCtrlS)
	if strings.Contains(w.mods.wizard.design.proposal.Template, "feature/") || len(w.mods.entries) != 0 {
		t.Fatal("leaked input to saved template")
	}
}

func TestWorkflowVariableCorrection(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.draft.set("Create a PR review form called Release gate")
	w.submit()
	b := &w.mods.builder
	if b.focus {
		keyboard(w, tcell.KeyTab)
	}
	const edit = `Replace "private text" with a field called Branch`
	typeText(w, edit)
	keyboard(w, tcell.KeyEnter)
	if b.stage != builderChat || b.history.Revision() != 1 || b.instruction.text() != edit || b.request.Prompt != "" || w.notice == "" || strings.Contains(w.notice, "private text") || strings.Contains(w.notice, "need an agent") {
		t.Fatal("expected local correction", w.notice)
	}
}
