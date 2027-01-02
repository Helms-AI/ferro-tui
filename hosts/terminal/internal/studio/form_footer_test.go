package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestFormFooterTracksAvailableResult(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Welcome", menu: "Mods"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	for _, size := range []int{40, 71, 72, 107, 108, 120} {
		hint := w.footer(size)
		if width(hint) > size-2 || strings.Contains(hint, "Stage result") || !strings.Contains(hint, "Enter Preview") {
			t.Errorf("before preview %d %s", size, hint)
		}
	}
	typeText(w, "Reader")
	keyboard(w, tcell.KeyEnter)
	if !strings.Contains(w.footer(120), "Stage result") {
		t.Error("missing stage after preview")
	}
	w.modNamed(e.ID).Disabled = true
	if hint := w.footer(120); !strings.Contains(hint, "F9") || strings.Contains(hint, "Enter") || strings.Contains(hint, "Stage") {
		t.Error("disabled form", hint)
	}
}
