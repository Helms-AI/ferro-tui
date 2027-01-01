package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestWorkflowHeadingAfterRenameAndMove(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Build a workflow called Release check with fields Branch and Owner")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || !b.focus || len(b.preview.entry.Fields) != 2 {
		t.Fatal("missing local workflow", w.menu, w.notice)
	}
	typeText(w, "release-candidate")
	keyboard(w, tcell.KeyDown)
	typeText(w, "Morgan")
	keyboard(w, tcell.KeyTab)
	check := func(title, first, second string) {
		t.Helper()
		form := b.preview.entry
		if form.Title != title || !strings.HasPrefix(form.Template, "## "+title+"\n\n") {
			t.Fatalf("expected matching workflow title and heading %q, got %q and %q", title, form.Title, form.Template)
		}
		result, err := form.PreviewTemplate(b.preview.form.values())
		if err != nil {
			t.Fatal(err)
		}
		rows := strings.Split(result.Template, "\n\n")
		if len(rows) != 3 || rows[0] != "## "+title || len(form.Fields) != 2 {
			t.Fatal("unexpected rendered brief", result.Template)
		}
		answers := map[string]string{"Branch": "release-candidate", "Owner": "Morgan"}
		for i, label := range []string{first, second} {
			if form.Fields[i].Label != label || !strings.Contains(rows[i+1], label) || !strings.Contains(rows[i+1], answers[label]) {
				t.Fatal("form and rendered rows out of order", result.Template)
			}
		}
		if b.instruction.text() != "" || b.request.Prompt != "" || b.replies != nil || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 {
			t.Fatal("expected local edits only", w.notice)
		}
	}
	review := func(title string) {
		t.Helper()
		keyboard(w, tcell.KeyCtrlS)
		if w.menu != wizardMenu || w.mods.wizard.name != title || w.mods.wizard.design.proposal.Title != title || len(w.mods.entries) != 0 {
			t.Fatal("expected unsaved review with current title", w.menu, w.mods.wizard.name)
		}
	}
	check("Release check", "Branch", "Owner")
	typeText(w, "Rename this workflow to Deploy plan")
	keyboard(w, tcell.KeyEnter)
	check("Deploy plan", "Branch", "Owner")
	typeText(w, "Move field Owner first")
	keyboard(w, tcell.KeyEnter)
	check("Deploy plan", "Owner", "Branch")
	keyboard(w, tcell.KeyCtrlZ)
	check("Deploy plan", "Branch", "Owner")
	keyboard(w, tcell.KeyCtrlZ)
	check("Release check", "Branch", "Owner")
	review("Release check")
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyCtrlY)
	keyboard(w, tcell.KeyCtrlY)
	check("Deploy plan", "Owner", "Branch")
	review("Deploy plan")
}
