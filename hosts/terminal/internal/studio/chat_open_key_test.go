package studio

import (
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestChatOpenKeyCorrections(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	for _, text := range []string{"Set shortcut Alt+0 for dashboard Quality", "Set shortcut F9 for dashboard Quality", "Clear shortcut for dashboard Quality", "Set shortcut Alt+2 for workflow Quality", "Set shortcut Alt+2 for dashboard Quality and run tests", "Set shortcut Alt+2 for dashboard Quality\nthen publish"} {
		w.draft.set(text)
		w.notice = ""
		keyboard(w, tcell.KeyEnter)
		if !w.localDashboardRequest(text) || w.notice == "" || w.confirm != nil || w.draft.text() != text || !e.Current() {
			t.Errorf("missing local correction for %q", text)
		}
	}
	for _, text := range []string{"How can I set shortcut Alt+2 for dashboard Quality?", "Set shortcut s for tab Tasks", "Clear shortcut for this tab"} {
		if w.localDashboardRequest(text) {
			t.Errorf("unrelated request claimed: %s", text)
		}
	}
}

func TestChatOpenKeyClear(t *testing.T) {
	daily := modWizard{name: "Daily", menu: "Utilities"}.manifest()
	daily.OpenKey = "9"
	w, e := withMod(t, daily, nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.agents = nil
	w.draft.set("Clear shortcut for workflow Daily")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil {
		t.Fatal("missing review", w.notice)
	}
	typeText(w, "y")
	if w.notice == "" {
		t.Error("missing immediate feedback after saving")
	}
	finishRevisionScan(t, w)
	saved := w.modNamed(e.ID)
	if saved == nil || saved.OpenKey != "" || saved.ChatEnabled || !saved.Current() {
		t.Fatal("key not cleared after approval", w.notice)
	}
}
