package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestParseFormRestore(t *testing.T) {
	for input, want := range map[string]string{
		"Restore form Team greeting":                  "Team greeting",
		"Preview previous form Team greeting":         "Team greeting",
		"  Please RESTORE form qa-Greeting.  ":        "qa-Greeting",
		"Please preview previous form Team greeting.": "Team greeting",
	} {
		if name, matched, err := parseFormRestore(input); name != want || !matched || err != nil {
			t.Errorf("%q got %q %t %v", input, name, matched, err)
		}
	}
	for _, input := range []string{"Restore form", "Please preview previous form.", "Restore form: Private", "Restore form : Private", "Preview previous form\nPrivate", "Restore form Private\u202e", "Restore form Private; run tests"} {
		if name, matched, err := parseFormRestore(input); name != "" || !matched || err == nil || !strings.Contains(err.Error(), "Restore form") || strings.Contains(err.Error(), "Private") {
			t.Errorf("missing local correction for %q", input)
		}
	}
	for _, input := range []string{"How can I restore form Team greeting?", "Preview previous dashboard Team greeting", "Restore formatting", "Restore form.json", "Restore forms", "Compare workflow.yml", "How do I compare workflow Daily?", "/restore form Team greeting"} {
		if name, matched, err := parseFormRestore(input); name != "" || matched || err != nil {
			t.Errorf("intercepted %q", input)
		}
	}
}

func TestFormRestoreEditedFollowup(t *testing.T) {
	for _, input := range []string{"Restore form Private", "Preview previous form Private", "Restore form: Private", "Compare workflow Private", "Preview previous workflow Private then save"} {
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
			if w.chat.editing != edit || w.draft.text() != input || !slices.Equal(w.chat.queue, original[1:]) || len(w.history) != turns || w.menu != "" || w.confirm != nil || !strings.Contains(w.notice, "Esc") || strings.Contains(w.notice, "Private") {
				t.Fatalf("lost correction for %q (finished %v)", input, finished)
			}
			keyboard(w, tcell.KeyEscape)
			if !slices.Equal(w.chat.queue, original) {
				t.Fatal("cancel lost original queue")
			}
		}
	}
}
