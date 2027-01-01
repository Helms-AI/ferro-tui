package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestTaskMissionFooter(t *testing.T) {
	w := taskShortcutFixture(t)
	for _, marked := range []bool{false, true} {
		if marked {
			keyboard(w, tcell.KeyCtrlT)
		}
		for cols := 40; cols <= 110; cols++ {
			hint := w.footer(cols)
			if !strings.Contains(hint, "^L Plan") || !strings.Contains(hint, "^K Ask") || !strings.Contains(hint, "^R Handoff") || width(hint) > cols-2 {
				t.Fatalf("width %d marked %v %q", cols, marked, hint)
			}
		}
	}
	w.agents = nil
	if strings.Contains(w.footer(100), "^L Plan") {
		t.Fatal("offered planning offline")
	}
}
