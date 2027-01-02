package studio

import (
	"strings"
	"testing"
)

func TestSavedFormIntent(t *testing.T) {
	for _, input := range []string{"Edit my saved form Greeting", "Please revise my saved form Greeting.", "Change my saved form"} {
		t.Run(input, func(t *testing.T) {
			w, e := revisionFixture(t, modWizard{name: "Greeting", menu: "Utilities"}.manifest())
			w.draft.set(input)
			if !w.modChat(input) || w.menu != builderMenu || w.mods.builder.original == nil || w.mods.builder.original.Path != e.Path || w.mods.builder.request.Prompt != "" || w.draft.text() != "" || w.busy != "" {
				t.Fatalf("form not staged locally: %q", w.notice)
			}
		})
	}
}

func TestSavedFormIntentMissing(t *testing.T) {
	for _, input := range []string{"Edit my saved form Private", "Please revise my saved form Private.", "Change my saved form Private", "Edit my saved form: Private"} {
		t.Run(input, func(t *testing.T) {
			w := fixture(t)
			scriptedChat(t, w, "unexpected provider request", false)
			w.attachText("context", "private context")
			w.draft.set(input)
			w.submit()
			if w.busy != "" {
				finishChat(t, w, false)
				t.Fatal("missing saved form reached provider")
			}
			if !w.localDashboardRequest(input) || w.menu != "" || w.mods.builder.original != nil || w.draft.text() != input || w.attachment != "private context" || len(w.history) != 0 || w.notice == "" || strings.Contains(w.notice, "Private") {
				t.Fatal("missing form did not preserve local draft and context", w.notice)
			}
		})
	}
}

func TestSavedFormIntentExcludesDashboard(t *testing.T) {
	w, e := copyIntentSource(t)
	for _, input := range []string{"Edit my saved form " + e.Name, "Edit my saved form"} {
		w.draft.set(input)
		if !w.modChat(input) || w.mods.builder.original != nil || w.draft.text() != input || w.notice == "" {
			t.Fatal("wrong kind of saved Mod or missing correction", w.notice)
		}
	}
	for _, input := range []string{"Edit my saved formatting settings", "Can you edit my saved form Greeting?"} {
		if w.localDashboardRequest(input) || w.modChat(input) {
			t.Fatal("ordinary prose intercepted", input)
		}
	}
}
