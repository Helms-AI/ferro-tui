package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestEditRegisteredWorkflowFromChat(t *testing.T) {
	form, err := mod.TextWorkflow("Daily", []string{"Branch", "Owner"})
	if err != nil {
		t.Fatal(err)
	}
	form.ID, form.Name = "daily", "Daily"
	w, saved := withMod(t, form, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.agents = nil
	w.prefs.Agent = "offline"
	const answer = "private owner"
	w.mods.forms[saved.ID].fields["owner"].set(answer)
	w.layout, w.focus = node{Pane: "chat"}, 0
	const request = "Edit workflow Daily: Rename field Owner to Reviewer"
	w.attachment = "private notes"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.original == nil || b.original.Path != saved.Path || !w.localDashboardRequest(request) || w.draft.text() != "" {
		t.Fatal("expected local revision of saved Daily workflow", w.menu, w.notice)
	}
	check := func(label string, revision uint64) {
		t.Helper()
		preview := b.preview.entry
		if b.history.Revision() != revision || len(preview.Fields) != 2 || preview.Fields[1].ID != "owner" || preview.Fields[1].Label != label || preview.Template != strings.Replace(form.Template, "Owner", label, 1) {
			t.Fatal("expected matching field and template revision", label, b.history.Revision(), w.notice)
		}
		if b.instruction.text() != "" || b.stage != builderChat || b.request.Prompt != "" || b.replies != nil || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
			t.Fatal("edit was not completed locally", w.notice)
		}
		if !saved.Current() || w.attachment != "private notes" || w.mods.forms[saved.ID].values()["owner"] != answer || b.preview.form.values()["owner"] != "" {
			t.Fatal("revision changed source, lost context or copied private input")
		}
	}
	check("Reviewer", 2)
	keyboard(w, tcell.KeyCtrlZ)
	check("Owner", 3)
	keyboard(w, tcell.KeyCtrlY)
	check("Reviewer", 4)
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm == nil || !strings.Contains(w.question, `"label": "Owner"`) || !strings.Contains(w.question, `"label": "Reviewer"`) || strings.Contains(w.question, answer) || strings.Contains(w.question, w.attachment) || !saved.Current() {
		t.Fatal("expected a private save diff before any writes", w.notice)
	}
	typeText(w, "n")
	check("Reviewer", 4)
}
