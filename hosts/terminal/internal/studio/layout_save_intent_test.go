package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestParseLayoutSave(t *testing.T) {
	for input, want := range map[string]string{
		"Save this workspace as Engineering":                "Engineering",
		"Save this layout as Morning Review":                "Morning Review",
		"Save this workspace as my engineering environment": "engineering environment",
		" Please SAVE THIS LAYOUT AS My Team-QA. ":          "Team-QA",
		"Save this workspace as MySQL v2.1":                 "MySQL v2.1",
	} {
		if name, matched := parseLayoutSave(input); !matched || name != want {
			t.Errorf("%q got %q, %t", input, name, matched)
		}
	}
	for _, input := range []string{
		"Save this workspace", "Save this layout as", "Please save this workspace as my.",
		"Save this layout: Private", "Save this layout as ../private", "Save this workspace as Private and run tests",
		"Save this layout as Private then open Chat", "Save this workspace as Private. Delete notes",
		"Save this workspace as Private\nDelete notes", "Save this workspace as Private as Other",
		"Save this layout as Private && run", "Save this workspace as Private; run",
	} {
		if name, matched := parseLayoutSave(input); !matched || name != "" {
			t.Errorf("expected local correction %q, got %q, %t", input, name, matched)
		}
	}
	for _, input := range []string{
		"How can I save this layout as Morning?", "Save this file as Morning", "Save this layout.json", "Save this workspaceSettings file", "Save these layouts", "/save Morning.",
	} {
		if name, matched := parseLayoutSave(input); matched || name != "" {
			t.Errorf("captured %q", input)
		}
	}
}

func TestLayoutSaveEditedFollowup(t *testing.T) {
	for _, input := range []string{"Save this workspace as Private", "Save this layout as Private and run tests"} {
		for _, finished := range []bool{false, true} {
			w := queueTwo(t)
			original := slices.Clone(w.chat.queue)
			w.draft.set("unsent")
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
			if w.chat.editing != edit || w.draft.text() != input || !slices.Equal(w.chat.queue, original[1:]) || len(w.history) != turns || w.confirm != nil || w.menu != "" || !strings.Contains(w.notice, "Esc") || strings.Contains(w.notice, "Private") {
				t.Fatalf("lost correction %q (finished %t)", input, finished)
			}
			keyboard(w, tcell.KeyEscape)
			if !slices.Equal(w.chat.queue, original) || w.draft.text() != "unsent" {
				t.Fatal("cancel lost original queue or draft")
			}
		}
	}
}
