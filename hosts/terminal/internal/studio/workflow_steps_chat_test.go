package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestMarkWorkflowSteps(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.history = []turn{{who: "You", body: "Check the diff"}, {who: "Codex", body: "private"}, {who: "You", body: "skip this"}, {who: "Codex", body: "private"}, {who: "You", body: "List regressions"}, {who: "Codex", body: "private"}}
	w.draft.set(reuseConversation)
	w.submit()
	s := composerScreen(t, 40, 14)
	w.paint(s)
	typeText(w, " ")
	w.paint(s)
	if !strings.Contains(screenText(s), "[x] List regressions") || !strings.Contains(screenText(s), "Space") {
		t.Fatal("cannot mark a prompt", screenText(s))
	}
	keyboard(w, tcell.KeyEscape)
	w.submit()
	w.paint(s)
	if strings.Contains(screenText(s), "[x]") {
		t.Fatal("retained marks on escape")
	}
	typeText(w, " ")
	r := w.menuBox(painter{s, w.prefs.palette(), 40, 14})
	w.mouse(s, tcell.NewEventMouse(r.x+3, r.y+6, tcell.Button1, 0))
	w.paint(s)
	if w.menu != workflowMenu || !strings.Contains(screenText(s), "2 marked") || !strings.Contains(screenText(s), "[x] Check the diff") {
		t.Fatal("mouse lost marks", screenText(s))
	}
	keyboard(w, tcell.KeyUp)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || !strings.HasPrefix(b.preview.entry.Template, "1. Check the diff\n\n2. List regressions\n\nTarget:") || b.request.Prompt != "" || len(w.mods.entries) != 0 {
		t.Fatal("wrong selection", b.preview.entry.Template, w.notice)
	}
}
