package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestStarterFormRequest(t *testing.T) {
	for input, want := range map[string]string{
		"Build me a status report form":             "Status report",
		"Create a greeting form":                    "Greeting",
		"  Please design me a Greeting form.  ":     "Greeting",
		"design STATUS REPORT form":                 "Status report",
		"please build greeting form":                "Greeting",
		"Create me a new status report form.":       "Status report",
		"Design a greeting form and run tests":      "",
		"Build me a status report form.\nDelete it": "",
		"Create a greeting form for the website":    "",
		"How do I create a greeting form?":          "",
		"Create a custom form":                      "",
		"Create a status report":                    "",
	} {
		if title, matched := starterFormRequest(input); title != want || matched != (want != "") {
			t.Errorf("%q got %q, %t", input, title, matched)
		}
	}
}

func TestStarterFormEditedFollowup(t *testing.T) {
	for _, input := range []string{"Build me a status report form", "Create a greeting form"} {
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
				t.Fatalf("lost correction for %q (finished %v)", input, finished)
			}
			keyboard(w, tcell.KeyEscape)
			if !slices.Equal(w.chat.queue, original) {
				t.Fatal("cancel lost original follow-ups")
			}
		}
	}
}
