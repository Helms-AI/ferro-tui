package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestFormCopyIntentPreview(t *testing.T) {
	for _, input := range []string{"Copy form Daily as Weekly", "Please duplicate form daily AS Team Summary."} {
		t.Run(input, func(t *testing.T) {
			w, e := revisionFixture(t, modWizard{name: "Daily", menu: "Utilities"}.manifest())
			w.agents = nil
			w.attachment = "private"
			w.draft.set(input)
			w.submit()
			current, ok := w.mods.builder.history.Current()
			want := "Weekly"
			if strings.HasPrefix(input, "Please") {
				want = "Team Summary"
			}
			if !ok || current.SchemaVersion != 1 || current.Title != want || w.menu != builderMenu || w.mods.builder.original != nil || w.mods.builder.request.Prompt != "" || w.draft.text() != "" || w.attachment != "private" || w.busy != "" || len(w.history) > 0 || string(mustRead(t, e.Path)) != e.Source {
				t.Fatal("missing independent local form preview", w.notice)
			}
		})
	}
}

func TestFormCopyIntentCorrection(t *testing.T) {
	w, _ := revisionFixture(t, modWizard{name: "Daily", menu: "Utilities"}.manifest())
	w.attachment = "private"
	for _, input := range []string{
		"Copy form", "Duplicate form as Weekly", "Copy form: Daily as Weekly", "Copy form Daily as",
		"Copy form Daily as Weekly as More", "Copy form Daily as Weekly and save", "Copy form Daily as Weekly\nDelete",
		"Copy form Daily as Weekly && save", "Copy form Daily as Weekly | save",
	} {
		w.draft.set(input)
		w.notice = ""
		if !w.modChat(input) || !w.localDashboardRequest(input) || !strings.Contains(w.notice, "Copy form") || w.draft.text() != input || w.attachment != "private" || w.menu == builderMenu || w.busy != "" || len(w.history) > 0 {
			t.Errorf("expected local form correction for %q, got %q", input, w.notice)
		}
	}
	for _, input := range []string{"Copy form.json to the repository", "Copy forms to backup", "How do I copy form Daily as Weekly?", "/copy form"} {
		if w.modChat(input) || w.localDashboardRequest(input) {
			t.Errorf("intercepted unrelated prose %q", input)
		}
	}
}

func TestFormCopyIntentEditedFollowup(t *testing.T) {
	for _, input := range []string{"Copy form Private as Weekly", "Duplicate form: Private"} {
		for _, finished := range []bool{false, true} {
			w := queueTwo(t)
			original := slices.Clone(w.chat.queue)
			keyboard(w, tcell.KeyCtrlY)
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
