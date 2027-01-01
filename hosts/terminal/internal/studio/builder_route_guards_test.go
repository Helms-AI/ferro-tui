package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestBuilderRouteGuards(t *testing.T) {
	for _, input := range []string{"Build me a Mod that shows test results in a dashboard", "Create a dashboard showing test and build status"} {
		t.Run(input, func(t *testing.T) {
			w := fixture(t)
			w.agents = nil
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.draft.set(input)
			w.attachment = "private context"
			if !w.localDashboardRequest(input) {
				t.Error("not classified as local")
			}
			if !w.modChat(input) || w.menu != "" || w.draft.text() != input || w.attachment != "private context" || w.notice == "" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || w.mods.builder.replies != nil {
				t.Error("offline request must stay local with draft and attachment intact")
			}
			for _, finished := range []bool{false, true} {
				w := queueTwo(t)
				original := slices.Clone(w.chat.queue)
				keyboard(w, tcell.KeyCtrlY)
				edit := w.chat.editing
				if edit == nil {
					t.Fatal("missing follow-up editor")
				}
				w.draft.set(input)
				if finished {
					finishChat(t, w, false)
				}
				turns := len(w.history)
				keyboard(w, tcell.KeyEnter)
				if w.chat.editing != edit || w.draft.text() != input || !slices.Equal(w.chat.queue, original[1:]) || len(w.history) != turns || w.menu != "" || w.confirm != nil || !strings.Contains(w.notice, "Esc") {
					t.Errorf("follow-up escaped local guard (finished %v)", finished)
					continue
				}
				keyboard(w, tcell.KeyEscape)
				if !slices.Equal(w.chat.queue, original) {
					t.Error("cancel lost queued messages")
				}
			}
		})
	}
}

func TestBuilderRouteLeavesChatAndWizardIntact(t *testing.T) {
	for _, input := range []string{"How do I create a dashboard showing test and build status?", "Build me a module", "create a dashboardController", "Where in the code do I build a Mod?"} {
		w := fixture(t)
		if w.localDashboardRequest(input) || w.modChat(input) {
			t.Errorf("intercepted %q", input)
		}
	}
	w := fixture(t)
	if !w.modChat("Create a Mod called Daily") || w.menu != wizardMenu {
		t.Error("existing create wizard was bypassed")
	}
}
