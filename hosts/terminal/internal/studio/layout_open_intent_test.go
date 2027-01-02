package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestParseLayoutOpen(t *testing.T) {
	for input, want := range map[string]string{
		"Show my layouts":                  "",
		" Please SHOW my layouts. ":        "",
		"Open layout Morning Review":       "Morning Review",
		"Please open saved layout QA-2.1.": "QA-2.1",
		"/load":                            "",
		"/load Morning Review":             "Morning Review",
		"/load Build and Run.":             "Build and Run.",
		"/load QA..":                       "QA..",
	} {
		if name, matched, err := parseLayoutOpen(input); name != want || !matched || err != nil {
			t.Errorf("%q got %q %t %v", input, name, matched, err)
		}
	}
	for _, input := range []string{
		"Open layout", "Open saved layout: Private", "Open layout Private and run tests", "Open layout Private\nDelete notes",
		"Open layout ../Private", "Open layout Private. Test", "Show my layouts then open Private", "/load ../Private",
	} {
		if name, matched, err := parseLayoutOpen(input); name != "" || !matched || err == nil || strings.Contains(err.Error(), "Private") {
			t.Errorf("missing local correction for %q", input)
		}
	}
	for _, input := range []string{"How do I open layout QA?", "Open layout.json", "Open layouts", "Show my layout settings", "/layout", "/layout show compiler errors", "/loader QA", "/LOAD QA", "/load."} {
		if name, matched, err := parseLayoutOpen(input); name != "" || matched || err != nil {
			t.Errorf("intercepted %q", input)
		}
	}
}

func TestLayoutOpenEditedFollowup(t *testing.T) {
	for _, input := range []string{"Show my layouts", "Open saved layout Private", "Open layout Private and run tests"} {
		for _, finished := range []bool{false, true} {
			w := queueTwo(t)
			original := slices.Clone(w.chat.queue)
			w.draft.set("unsent")
			keyboard(w, tcell.KeyCtrlY)
			typeText(w, "y")
			edit := w.chat.editing
			if edit == nil {
				t.Fatal("missing editor")
			}
			w.draft.set(input)
			if finished {
				finishChat(t, w, false)
			}
			turns := len(w.history)
			keyboard(w, tcell.KeyEnter)
			if w.chat.editing != edit || w.draft.text() != input || !slices.Equal(w.chat.queue, original[1:]) || len(w.history) != turns || w.confirm != nil || w.menu != "" || !strings.Contains(w.notice, "Esc") || strings.Contains(w.notice, "Private") {
				t.Fatalf("lost correction for %q (finished %t)", input, finished)
			}
			keyboard(w, tcell.KeyEscape)
			if !slices.Equal(w.chat.queue, original) || w.draft.text() != "unsent" {
				t.Fatal("cancel lost original queue or draft")
			}
		}
	}
}
