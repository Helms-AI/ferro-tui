package studio

import (
	"strings"
	"testing"
)

func TestHandoffFooter(t *testing.T) {
	w := taskShortcutFixture(t)
	for _, offline := range []bool{false, true} {
		if offline {
			w.agents = nil
		}
		for _, cols := range []int{40, 52, 62, 80, 110} {
			hint := w.footer(cols)
			if !strings.Contains(hint, "^R Handoff") || strings.Contains(hint, "^K Ask") == offline || width(hint) > cols-2 {
				t.Errorf("width %d offline %v %q", cols, offline, hint)
			}
		}
	}
	typeText(w, "no results")
	if strings.Contains(w.footer(80), "Handoff") {
		t.Fatal("offered empty handoff")
	}
}
