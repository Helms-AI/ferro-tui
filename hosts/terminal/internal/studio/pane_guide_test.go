package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestPaneGuideNarrow(t *testing.T) {
	for _, request := range []string{"Which panes can I customize?", "Show pane bindings", "Settings"} {
		t.Run(request, func(t *testing.T) {
			w, e := withMod(t, modWizard{name: "Team greeting", menu: "Mods"}.manifest(), nil)
			t.Cleanup(w.mods.stop)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.attachment = "private context"
			w.draft.set(request)
			if request == "Settings" {
				w.menuAt("Pane bindings")
			} else {
				keyboard(w, tcell.KeyEnter)
			}
			if w.menu != "Pane bindings" || w.options()[w.choice].label != "Tools" {
				t.Fatal("expected local Pane bindings menu on Tools", w.menu, w.notice)
			}
			s := composerScreen(t, 40, 14)
			w.paint(s)
			if got := screenText(s); !strings.Contains(got, "Accepts dashboards") || strings.Contains(got, "and forms") || strings.Contains(got, "1 form") {
				t.Errorf("Tools must describe only dashboard compatibility: %s", got)
			}
			for _, row := range w.options() {
				if row.label == "Status" {
					break
				}
				keyboard(w, tcell.KeyDown)
			}
			w.paint(s)
			if got := screenText(s); w.options()[w.choice].label != "Status" || !strings.Contains(got, "Accepts dashboards and forms") || !strings.Contains(got, "1 form") {
				t.Errorf("missing selected Status capabilities or availability: %s", got)
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Bind Status" || !slices.ContainsFunc(w.options(), func(row option) bool { return row.label == e.Name }) {
				t.Fatal("expected existing Status picker with installed form", w.menu)
			}
			keyboard(w, tcell.KeyEscape)
			if w.menu == "Pane bindings" {
				keyboard(w, tcell.KeyEscape)
			}
			assertPaneChatLocal(t, w)
			if w.draft.text() != request || w.prefs.Panes["status"].active() {
				t.Fatal("canceling lost the draft or bound Status")
			}
		})
	}
}

func TestPaneGuideFollowupIsolation(t *testing.T) {
	for _, request := range []string{"Which panes can I customize?", "Show pane bindings"} {
		t.Run(request, func(t *testing.T) {
			w := queueTwo(t)
			original := slices.Clone(w.chat.queue)
			keyboard(w, tcell.KeyCtrlY)
			typeText(w, "y")
			edit := w.chat.editing
			if edit == nil {
				t.Fatal("expected follow-up editor")
			}
			for _, finished := range []bool{false, true} {
				if finished {
					finishChat(t, w, false)
				}
				turns := len(w.history)
				w.draft.set(request)
				keyboard(w, tcell.KeyEnter)
				if w.chat.editing != edit || !slices.Equal(w.chat.queue, original[1:]) || w.draft.text() != request || w.menu != "" || len(w.history) != turns || !strings.Contains(w.notice, "Esc") {
					t.Fatalf("pane guide escaped follow-up editor (finished=%t): %s", finished, w.notice)
				}
			}
			keyboard(w, tcell.KeyEscape)
			if !slices.Equal(w.chat.queue, original) {
				t.Fatal("lost original queue")
			}
		})
	}
}

func TestPaneGuideProse(t *testing.T) {
	w := fixture(t)
	for _, question := range []string{"Which panes can I customize in this app's source code?", "Show pane bindings in pane_binding.go", "Show pane bindings and explain the parser"} {
		if w.localDashboardRequest(question) || w.modChat(question) {
			t.Fatalf("intercepted a code request %q", question)
		}
	}
}
