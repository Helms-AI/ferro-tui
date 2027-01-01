package studio

import (
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestShortcutGuideEmpty(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	for _, request := range []string{"Show Mod shortcuts", "What Mod shortcuts are available?"} {
		w.notice = ""
		w.draft.set(request)
		keyboard(w, tcell.KeyEnter)
		if !w.localDashboardRequest(request) || w.notice == "" || w.menu != "" || w.draft.text() != request || w.busy != "" {
			t.Errorf("missing empty guidance for %q", request)
		}
	}
}

func TestShortcutGuideChangedDraft(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	w.draft.set("Show Mod shortcuts")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	w.draft.set("private revision")
	keyboard(w, tcell.KeyEnter)
	if w.menu == "" || w.draft.text() != "private revision" || w.confirm != nil || w.notice == "" {
		t.Fatal("expected stale draft protection", w.notice)
	}
}

func TestShortcutGuideBack(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	w.draft.set("Show Mod shortcuts")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "Qua")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEscape)
	if w.menu != "Mod shortcuts" || w.query.text() != "Qua" || len(w.options()) != 1 {
		t.Fatal("Back lost Mod search", w.query.text())
	}
}
