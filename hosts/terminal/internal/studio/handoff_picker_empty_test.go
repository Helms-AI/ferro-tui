package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestHandoffPickerEmpty(t *testing.T) {
	w := taskShortcutFixture(t)
	for filter, hint := range map[string]string{"": "workflow", "missing": "No matching tasks"} {
		w.query.set(filter)
		w.notice = ""
		keyboard(w, tcell.KeyCtrlO)
		if w.menu != taskListMenu || w.query.text() != filter || !strings.Contains(w.notice, hint) || w.mods.builder.history.Revision() != 0 {
			t.Errorf("filter %q: %q, %q", filter, w.menu, w.notice)
		}
	}
}
