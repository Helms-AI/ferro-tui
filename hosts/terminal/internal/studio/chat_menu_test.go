package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestChatMenuCorrections(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	for _, text := range []string{"Move dashboard Quality to the Team menu", "Move workflow Quality to Tools menu", "Move dashboard Quality to the Tools menu then run tests", "Move dashboard Quality to the Tools and Settings menu", "Move dashboard Unknown to the Tools menu"} {
		w.draft.set(text)
		w.notice = ""
		keyboard(w, tcell.KeyEnter)
		if !w.localDashboardRequest(text) || w.confirm != nil || w.notice == "" || w.draft.text() != text || !e.Current() {
			t.Errorf("expected local correction: %s", text)
		}
	}
	if w.localDashboardRequest("Move dashboard Quality below Chat") {
		t.Fatal("menu handler claimed a layout request")
	}
	w.draft.set("Please move dashboard quality to the tools menu.")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "Tools") {
		t.Fatal("missing canonical destination", w.notice)
	}
	w.draft.set("private revision")
	typeText(w, "y")
	if !e.Current() || w.draft.text() != "private revision" {
		t.Fatal("draft changed during review")
	}
}
