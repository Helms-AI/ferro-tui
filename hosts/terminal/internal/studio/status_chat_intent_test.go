package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestParseStatusRequest(t *testing.T) {
	for input, want := range map[string]string{
		"Show Status pane choices":                    "",
		"Restore built-in Status":                     "",
		"Use form Team greeting in Status":            "Team greeting",
		"  Please use form team-Greeting in status. ": "team-Greeting",
		"Use form QA and Review in Status":            "QA and Review",
	} {
		if name, matched, err := parseStatusRequest(input); name != want || !matched || err != nil {
			t.Errorf("%q got %q %t %v", input, name, matched, err)
		}
	}
	for _, input := range []string{
		"Use form in Status", "Use form: Secret in Status",
		"Use form Secret in Status then run tests", "Use form Secret in Status in Status",
		"Show Status pane choices and run tests", "Restore built-in Status; Secret",
		"Use form Secret\nfoo in Status",
	} {
		if name, matched, err := parseStatusRequest(input); name != "" || !matched || err == nil || !strings.Contains(err.Error(), "Status") || strings.Contains(err.Error(), "Secret") {
			t.Errorf("missing local correction for %q", input)
		}
	}
	for _, input := range []string{
		"How do I use form Team greeting in Status?", "Use form validation in the browser",
		"Use form validation in statusbar", "Show status of tests", "Restore built-in statusbar", "/mod status",
	} {
		if name, matched, err := parseStatusRequest(input); name != "" || matched || err != nil {
			t.Errorf("captured prose %q", input)
		}
	}
}

func TestStatusRequestEditedFollowup(t *testing.T) {
	for _, input := range []string{"Use form Secret in Status", "Use form Secret in Status then run tests", "Show Status pane choices", "Restore built-in Status"} {
		for _, finished := range []bool{false, true} {
			w := queueTwo(t)
			original := slices.Clone(w.chat.queue)
			w.draft.set("personal draft")
			keyboard(w, tcell.KeyCtrlY)
			typeText(w, "y")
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
			if w.chat.editing != edit || w.draft.text() != input || !slices.Equal(w.chat.queue, original[1:]) || len(w.history) != turns || w.menu != "" || w.confirm != nil || !strings.Contains(w.notice, "Esc") || strings.Contains(w.notice, "Secret") {
				t.Errorf("lost correction for %q (finished %v)", input, finished)
				continue
			}
			keyboard(w, tcell.KeyEscape)
			if w.draft.text() != "personal draft" || !slices.Equal(w.chat.queue, original) {
				t.Fatalf("cancel lost original queue or draft")
			}
		}
	}
}
