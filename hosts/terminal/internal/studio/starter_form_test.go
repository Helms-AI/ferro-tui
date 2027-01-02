package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestLocalStarterFormFromChat(t *testing.T) {
	for _, tc := range []struct{ request, title, id string }{
		{"Build me a status report form", "Status report", "status-report"},
		{"Create a greeting form", "Greeting", "greeting"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.attachment = "local notes"
			w.draft.set(tc.request)
			w.submit()
			b := &w.mods.builder
			if w.menu != builderMenu || !b.focus || b.history.Revision() != 1 || b.request.Prompt != "" || w.draft.text() != "" || w.attachment != "local notes" || len(w.history) != 0 {
				t.Fatal("missing private local preview", w.menu, w.notice)
			}
			m, ok := b.history.Current()
			if !ok || m.Title != tc.title || m.SchemaVersion != 1 {
				t.Fatal("unexpected form")
			}
			w.key(tcell.NewEventKey(tcell.KeyRune, 'R', tcell.ModNone))
			s := composerScreen(t, 80, 22)
			w.paint(s)
			if !strings.Contains(screenText(s), m.Fields[0].Label) || !strings.Contains(screenText(s), "R") {
				t.Fatal(screenText(s))
			}
			keyboard(w, tcell.KeyCtrlS)
			if w.menu != wizardMenu || len(w.mods.entries) > 0 {
				t.Fatal("expected save review")
			}
			keyboard(w, tcell.KeyEscape)
			if w.menu != builderMenu || b.preview.textField().text() != "R" {
				t.Fatal("lost form input")
			}
			keyboard(w, tcell.KeyCtrlS)
			keyboard(w, tcell.KeyEnter)
			finishRevisionScan(t, w)
			saved := w.modNamed(tc.id)
			if saved == nil || saved.ChatEnabled || w.bindingEntry(saved.ID, saved.Path, 1) == nil || w.prefs.Panes["status"].active() || len(w.runs.latest) != 0 {
				t.Fatal("expected private eligible form", w.notice)
			}
		})
	}
}
func TestLocalStarterFormPreservesDraft(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.mods.builder.instruction.set("unsaved change")
	if !w.modChat("Create a greeting form") || w.mods.builder.instruction.text() != "unsaved change" || w.notice == "" {
		t.Fatal("expected local guard")
	}
}
