package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestBuilderPasteLimit(t *testing.T) {
	for _, focus := range []string{"dashboard", "instruction"} {
		for _, overflow := range []struct {
			name string
			key  tcell.Key
		}{
			{"rune", tcell.KeyRune}, {"enter", tcell.KeyEnter}, {"newline", tcell.KeyCtrlJ}, {"tab", tcell.KeyTab},
		} {
			t.Run(focus+"/"+overflow.name, func(t *testing.T) {
				w, m := templatePreviewFixture(t)
				w.attachment = "private input"
				if !w.previewDashboardTemplate(m) {
					t.Fatal(w.notice)
				}
				b := &w.mods.builder
				if focus == "instruction" {
					keyboard(w, tcell.KeyTab)
				}
				// Keep an existing suffix after the caret. Only the final free rune
				// may be inserted, even when it occupies multiple bytes.
				prefix := strings.Repeat("x", inputLimit-2)
				b.instruction.set(prefix + "!")
				b.instruction.pos = len(prefix)
				s := composerScreen(t, 40, 14)
				w.paint(s)
				w.pasting = true
				typeText(w, "界")
				if b.focus || w.notice != "" || b.instruction.text() != prefix+"界!" {
					t.Fatal("the final available rune should fit without a warning", w.notice)
				}
				w.key(tcell.NewEventKey(overflow.key, 'd', tcell.ModNone))
				w.pasting = false
				w.paint(s)
				if b.instruction.text() != prefix+"界!" || b.instruction.pos != inputLimit-1 {
					t.Fatal("overflow moved the caret or replaced existing text")
				}
				current, ok := b.history.Current()
				if !ok || !reflect.DeepEqual(current, m) || b.history.Revision() != 1 || len(b.turns) != 0 || b.focus {
					t.Fatal("paste changed the dashboard or history")
				}
				if w.menu != builderMenu || b.stage != builderChat || b.replies != nil || b.request.Prompt != "" || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 || len(w.history) != 0 || w.draft.text() != "private draft" || w.attachment != "private input" {
					t.Fatal("paste must not dispatch, save, or disturb Chat")
				}
				if shown := screenText(s); !strings.Contains(shown, "Paste") || !strings.Contains(shown, "16,384") {
					t.Fatalf("missing visible paste limit warning at 40×14: %s", shown)
				}
			})
		}
	}
}
