package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestNamedWorkflowLinkOnChecksTab(t *testing.T) {
	w, e := workflowLookupFixture(t)
	t.Cleanup(w.mods.builder.stop)
	answer := w.mods.forms[e.ID].fields["target"]
	answer.set("private answer")
	board, err := mod.ProjectBoardWithTasks("Project board", []mod.TaskSnapshot{{Title: "Review", Status: "To do"}})
	if err != nil || !w.previewDashboardTemplate(board) {
		t.Fatal(err, w.notice)
	}
	screen := composerScreen(t, 40, 14)
	w.paint(screen)
	keyboard(w, tcell.KeyTab)
	b := &w.mods.builder
	edit := func(request string, revision uint64) {
		t.Helper()
		typeText(w, request)
		keyboard(w, tcell.KeyEnter)
		if w.menu != builderMenu || b.history.Revision() != revision || b.instruction.text() != "" {
			t.Fatal("expected one local link edit", w.menu, w.notice)
		}
		if b.stage != builderChat || b.request.Prompt != "" || b.replies != nil || w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 || !e.Current() {
			t.Fatal("link edit dispatched work or changed the workflow")
		}
		if answer.text() != "private answer" || w.draft.text() != "private draft" || w.attachment != "private notes" {
			t.Fatal("editing consumed private context")
		}
		for _, turn := range b.turns {
			if strings.Contains(turn.request+turn.result, "private") {
				t.Fatal("private workflow content entered history")
			}
		}
	}
	edit("Add a link to saved workflow Weekly Review to tab Checks", 2)
	expected, err := mod.ProjectBoardWithTasks("Project board", []mod.TaskSnapshot{{Title: "Review", Status: "To do"}})
	if err != nil {
		t.Fatal(err)
	}
	checks := &expected.View[0].Children[2]
	if checks.Label != "Checks" {
		t.Fatal("missing Checks tab")
	}
	checks.Children = append(checks.Children, mod.Component{Kind: "navigate", Value: "workflow:brief"})
	if !reflect.DeepEqual(b.preview.entry.Manifest, expected) {
		t.Fatal("expected only a canonical workflow link in Checks")
	}
	edit("Remove the link to saved workflow Weekly Review", 3)
	if !reflect.DeepEqual(b.preview.entry.Manifest, board) {
		t.Fatal("removing the link changed unrelated board content")
	}
}
