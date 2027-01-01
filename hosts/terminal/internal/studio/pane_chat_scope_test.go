package studio

import (
	"strings"
	"testing"
)

func TestDashboardPickerExplainsScope(t *testing.T) {
	w := fixture(t)
	w.layout = node{Pane: "chat"}
	w.draft.set("Show Tools pane choices")
	w.submit()
	if w.menu != "Bind Tools" || w.choice != 0 {
		t.Fatal("missing picker", w.menu, w.notice)
	}
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "across layouts") {
		t.Fatal("missing scope before changing pane")
	}
}
