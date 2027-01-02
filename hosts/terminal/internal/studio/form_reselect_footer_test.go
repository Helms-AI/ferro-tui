package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestFormReloadRequiresNewAction(t *testing.T) {
	w, e, s := statusInputFixture(t)
	t.Cleanup(w.mods.stop)
	n := w.active()
	f := w.paintedStatusForm(n, e)
	f.reselect = true
	w.paint(s)
	if hint := w.footer(40); strings.Contains(hint, "Enter Preview") || !strings.Contains(hint, "↑↓") || !strings.Contains(hint, "action") {
		t.Errorf("blocked preview advertised: %q", hint)
	}
	keyboard(w, tcell.KeyEnter)
	if f.renderID != "" {
		t.Fatal("preview while blocked")
	}
	for range e.Fields {
		keyboard(w, tcell.KeyDown)
	}
	w.paint(s)
	if hint := w.footer(40); !strings.Contains(hint, "Enter Preview") {
		t.Fatal(hint)
	}
	keyboard(w, tcell.KeyEnter)
	if f.renderID == "" {
		t.Fatal(w.notice)
	}
}
