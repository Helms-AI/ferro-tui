package studio

import (
	"strings"
	"testing"
)

func TestBindingRevealFooter(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Team greeting", menu: "Mods"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.prefs.Panes = map[string]paneBinding{"status": {Form: e.ID, Path: e.Path}}
	w.returnToPaneBindings("status")
	if strings.Contains(w.footer(40), "Tab Focus") {
		t.Fatal("missing pane advertised")
	}
	w.layout.divide("row", "status")
	for _, width := range []int{40, 100} {
		if s := w.footer(width); !strings.Contains(s, "Tab Focus") || len([]rune(s)) > width-2 {
			t.Fatalf("missing or clipped focus shortcut at %d: %q", width, s)
		}
	}
	w.returnToPaneBindings("chat")
	if strings.Contains(w.footer(100), "Tab Focus") {
		t.Fatal("unbound pane advertised")
	}
}
