package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestModDockChecksSchemaAndBinding(t *testing.T) {
	w, e := offlineRevisionFixture(t, "tools")
	w.layout = node{Pane: "chat"}
	w.layout.divide("row", "tools")
	w.focus = 0
	s := composerScreen(t, 160, 40)
	w.paint(s)
	for _, request := range []string{"Move Chat below workflow Quality", "Move Chat below dashboard Quality then save", "Move Chat below dashboard Unknown"} {
		w.draft.set(request)
		keyboard(w, tcell.KeyEnter)
		if !w.localDashboardRequest(request) || w.pointer.dock != nil || w.draft.text() != request || w.notice == "" {
			t.Errorf("expected local correction for %q", request)
		}
	}
	const move = "Move Chat below dashboard quality"
	w.draft.set(move)
	keyboard(w, tcell.KeyEnter)
	if w.pointer.dock == nil || w.pointer.dock.to != 1 {
		t.Fatal("missing targeted preview", w.notice)
	}
	delete(w.prefs.Panes, "tools")
	keyboard(w, tcell.KeyEnter)
	if w.layout.Split != "row" || w.lastChatMove != nil || w.draft.text() != move || !e.Current() {
		t.Fatal("placement redirected after binding changed")
	}
}
