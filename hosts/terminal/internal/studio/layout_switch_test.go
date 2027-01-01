package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestSwitchSavedLayoutUnnamed(t *testing.T) {
	w := fixture(t)
	w.name, w.layout = "", node{Pane: "tools"}
	const request = "Open workspace Chat"
	w.draft.set(request)
	w.switchSavedLayout("Missing", request)
	if w.confirm != nil || w.notice == "" || w.layout.Pane != "tools" || w.draft.text() != request {
		t.Fatal("missing layout changed state")
	}
	w.switchSavedLayout("Chat", request)
	if w.confirm == nil || w.name != "" || w.draft.text() != request {
		t.Fatal("lost unnamed layout without review")
	}
	keyboard(w, tcell.KeyEscape)
	if w.layout.Pane != "tools" || w.draft.text() != request {
		t.Fatal("cancel lost workspace or request")
	}
	w.switchSavedLayout("Chat", request)
	target := w.prefs.Layouts["Chat"]
	delete(w.prefs.Layouts, "Chat")
	typeText(w, "y")
	if w.name != "" || w.draft.text() != request || w.layout.Pane != "tools" {
		t.Fatal("stale approval switched layout")
	}
	w.prefs.Layouts["Chat"] = target
	w.switchSavedLayout("Chat", request)
	w.draft.set(request + " tomorrow")
	typeText(w, "y")
	if w.name != "Chat" || w.draft.text() != request+" tomorrow" {
		t.Fatal("switch consumed another draft")
	}
}

func TestSwitchSavedLayoutPrivateStatus(t *testing.T) {
	for _, kind := range []string{"untouched", "typed", "select", "rendered", "same", "both"} {
		t.Run(kind, func(t *testing.T) {
			w, e, _ := statusInputFixture(t)
			t.Cleanup(w.mods.stop)
			w.name = "Work"
			w.prefs.Layouts["Work"] = node{Pane: "status"}
			if kind == "both" {
				w.name = ""
			}
			switch kind {
			case "select":
				keyboard(w, tcell.KeyDown)
				keyboard(w, tcell.KeyRight)
			case "rendered":
				keyboard(w, tcell.KeyEnter)
			case "typed", "same", "both":
				typeText(w, "sensitive")
			}
			w.layout.divide("row", "chat")
			w.focus, w.zoom = 1, true
			w.menuAt("Layout")
			const request = "Show my layouts"
			w.draft.set(request)
			if kind == "same" {
				w.switchSavedLayout("Work", request)
				if w.confirm != nil || w.name != "Work" || !w.zoom || w.focus != 1 || w.menu != "" || w.draft.text() != "" || w.paintedStatusForm(w.layout.A, e).fields["who"].text() != "sensitive" {
					t.Fatal("reloaded active workspace")
				}
				return
			}
			w.switchSavedLayout("Chat", request)
			if kind != "untouched" {
				if w.confirm == nil || !strings.Contains(w.question, "Status") || strings.Contains(w.question, "sensitive") || w.name == "Chat" {
					t.Fatal("private form needs review", w.question)
				}
				typeText(w, "n")
				if w.draft.text() != request || !w.zoom || w.paintedStatusForm(w.layout.A, e) == nil {
					t.Fatal("declining lost form")
				}
				w.switchSavedLayout("Chat", request)
				typeText(w, "y")
			}
			if w.confirm != nil || w.name != "Chat" || w.draft.text() != "" || w.zoom || w.focus != 0 || w.menu != "" || w.attachment != "private" {
				t.Fatal("did not open saved workspace", w.notice)
			}
			saved := w.prefs.Layouts["Work"]
			for _, n := range saved.leaves() {
				if n.state != nil && n.state.statusForm != nil {
					t.Fatal("named layout retained private form")
				}
			}
		})
	}
}
