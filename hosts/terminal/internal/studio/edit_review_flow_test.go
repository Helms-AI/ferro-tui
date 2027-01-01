package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestEditReviewFlow(t *testing.T) {
	m, err := mod.TextWorkflow("Daily", []string{"Owner"})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "daily", "Daily"
	w, saved := revisionFixture(t, m)
	w.agents = nil
	w.prefs.Agent = "offline"
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.mods.forms[saved.ID].fields["owner"].set("unsent confidential answer")
	w.attachment = "unsent confidential notes"
	w.draft.set("Edit workflow Daily")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.original == nil || b.original.Path != saved.Path {
		t.Fatal("expected saved workflow preview", w.menu, w.notice)
	}
	const question = "Which blockers remain?"
	ask := func(text string) {
		t.Helper()
		if b.focus {
			keyboard(w, tcell.KeyTab)
		}
		typeText(w, text)
		keyboard(w, tcell.KeyEnter)
	}
	local := func() {
		t.Helper()
		if w.mods.forms[saved.ID] == nil || w.mods.forms[saved.ID].values()["owner"] != "unsent confidential answer" || w.attachment != "unsent confidential notes" {
			t.Fatal("lost unsent confidential answer or attachment")
		}
		if w.busy != "" || w.parallel.busy() || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
			t.Fatal("unexpected dispatch", w.notice)
		}
	}
	check := func(want string, revision uint64) {
		t.Helper()
		local()
		if w.menu != builderMenu || w.confirm != nil || b.stage != builderChat || b.history.Revision() != revision || b.instruction.text() != "" || b.preview.entry.ReviewQuestion != want || b.preview.entry.Template != m.Template || b.preview.form.values()["owner"] != "" || !saved.Current() {
			t.Fatal("expected local review question edit", revision, w.menu, w.notice)
		}
	}
	review := func() {
		t.Helper()
		keyboard(w, tcell.KeyCtrlS)
		local()
		if w.confirm == nil || !strings.Contains(w.question, "review_question") || !strings.Contains(w.question, question) || strings.Contains(w.question, "unsent confidential") || !saved.Current() {
			t.Fatal("expected unsent confidential review before write", w.notice)
		}
	}
	ask("Set the review question to " + question)
	check(question, 2)
	review()
	typeText(w, "n")
	check(question, 2)
	ask("Remove the review question")
	check("", 3)
	keyboard(w, tcell.KeyCtrlZ)
	check(question, 4)
	keyboard(w, tcell.KeyCtrlY)
	check("", 5)
	keyboard(w, tcell.KeyCtrlZ)
	check(question, 6)
	review()
	typeText(w, "y")
	finishRevisionScan(t, w)
	local()
	current := w.modNamed(saved.ID)
	if current == nil || !current.Current() || current.Path != saved.Path || current.ReviewQuestion != question || current.Template != m.Template || strings.Contains(current.Source, "unsent confidential") || w.confirm != nil {
		t.Fatal("expected approved question after rescan", w.notice)
	}
}
