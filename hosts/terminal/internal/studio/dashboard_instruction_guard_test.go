package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestDashboardInstructionGuard(t *testing.T) {
	for _, scenario := range []string{"duplicate path", "missing", "review only", "invalid edit"} {
		t.Run(scenario, func(t *testing.T) {
			w, e := offlineRevisionFixture(t, "chat")
			text := "Edit dashboard Quality: Keep this Mod"
			switch scenario {
			case "duplicate path":
				other := e
				other.ID = "extra"
				other.Name = "other"
				w.mods.entries = []mod.Entry{e, other}
			case "missing":
				text = "Edit dashboard Missing: Add Git operation"
			case "invalid edit":
				text = "Edit dashboard Quality: Add saved dashboard Missing as a section"
			}
			if !w.localDashboardRequest(text) {
				t.Fatal("could escape follow-up editor")
			}
			w.draft.set(text)
			keyboard(w, tcell.KeyEnter)
			if w.confirm != nil || w.busy != "" || len(w.history) != 0 || !e.Current() {
				t.Fatal("unexpected side effect")
			}
			if scenario == "missing" || scenario == "duplicate path" {
				if w.menu != "" || w.draft.text() != text || w.notice == "" {
					t.Fatal("unsafe target", w.menu, w.notice)
				}
			} else if w.menu != builderMenu || w.mods.builder.history.Revision() != 1 || w.mods.builder.instruction.text() == "" {
				t.Fatal("must stage without saving", w.menu, w.notice)
			}
		})
	}
}
