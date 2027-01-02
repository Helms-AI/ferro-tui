package studio

import (
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardInstructionOffline(t *testing.T) {
	for _, request := range []string{"Edit dashboard Quality", "Edit dashboard Quality: Add Git operation", "Edit dashboard quality: Add Git operation"} {
		t.Run(request, func(t *testing.T) {
			w, e := offlineRevisionFixture(t, "chat")
			if request == "Edit dashboard quality: Add Git operation" {
				other := e
				other.ID, other.Path = "other", "other/mod.json"
				w.mods.entries = []mod.Entry{other, e}
			}
			w.attachment = "private context"
			typeText(w, request)
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.menu != builderMenu || b.original == nil || b.original.Path != e.Path || w.draft.text() != "" || b.instruction.text() != "" || b.stage != builderChat {
				t.Fatal("expected an offline edit of Quality", w.menu, w.notice)
			}
			if request != "Edit dashboard Quality" {
				if b.history.Revision() != 2 || len(b.preview.entry.View) != 2 || b.preview.entry.View[1].Binding != "git.operation" || !reflect.DeepEqual(b.preview.entry.View[0], e.View[0]) {
					t.Fatal("expected a single local Git operation edit", b.preview.entry.View, w.notice)
				}
				keyboard(w, tcell.KeyCtrlZ)
			} else if b.history.Revision() != 1 {
				t.Fatal("opening added an edit")
			}
			if !reflect.DeepEqual(b.preview.entry.View, e.View) || !reflect.DeepEqual(b.preview.entry.Commands, e.Commands) {
				t.Fatal("lost original dashboard or actions")
			}
			if !e.Current() || w.attachment != "private context" || len(w.history) != 0 || w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
				t.Fatal("preview changed saved state, dispatched, or lost context")
			}
		})
	}
}

func TestDashboardInstructionStagesCompound(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	const instruction = "Add Git operation and then run tests"
	typeText(w, "Edit dashboard Quality: "+instruction)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.original == nil || b.original.Path != e.Path || b.instruction.text() != instruction || b.stage != builderChat || b.history.Revision() != 1 || !reflect.DeepEqual(b.preview.entry.View, e.View) || b.request.Prompt != "" || b.replies != nil || len(w.runs.latest) != 0 || w.confirm != nil || w.busy != "" || len(w.history) != 0 || !e.Current() {
		t.Fatal("compound request should wait in the builder", w.menu, b.instruction.text(), w.notice)
	}
}

func TestDashboardInstructionRejectsDuplicateID(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	other := e
	other.Path = "duplicate/mod.json"
	w.mods.entries = []mod.Entry{e, other}
	const request = "Edit dashboard quality: Add Git operation"
	typeText(w, request)
	keyboard(w, tcell.KeyEnter)
	if !w.localDashboardRequest(request) || w.notice == "" || w.menu != "" || w.mods.builder.original != nil || w.draft.text() != request || w.busy != "" || len(w.history) != 0 || !e.Current() {
		t.Fatal("ambiguous identity must stay local and unselected", w.menu, w.notice)
	}
}

func TestDashboardInstructionLeavesProseAlone(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	for _, text := range []string{"How do I edit dashboard Quality?", "Edit dashboard colors in the app source", "Edit dashboard Quality in the web app"} {
		if w.localDashboardRequest(text) || w.modChat(text) {
			t.Fatalf("intercepted ordinary prose %q", text)
		}
	}
}
