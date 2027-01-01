package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestWorkflowReaderIsolatesClicks(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.history = []turn{{who: "You", body: "Start\n" + strings.Repeat("Read this line\n", 16) + "Tail"}, {who: "Codex", body: "private reply"}}
	w.draft.set(reuseConversation)
	w.submit()
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "→ Read") {
		t.Fatal("missing reader hint")
	}
	keyboard(w, tcell.KeyRight)
	w.paint(s)
	r := w.menuBox(painter{s, w.prefs.palette(), 40, 14})
	for i := 0; i < 20; i++ {
		w.mouse(s, tcell.NewEventMouse(r.x+6, r.y+4, tcell.WheelDown, 0))
	}
	w.mouse(s, tcell.NewEventMouse(r.x+6, r.y+4, tcell.Button1, 0))
	keyboard(w, tcell.KeyEnter)
	w.paint(s)
	if text := screenText(s); !strings.Contains(text, "Your prompt") || !strings.Contains(text, "Tail") || strings.Contains(text, "private") || w.mods.builder.history.Revision() != 0 {
		t.Fatal("input reached covered picker", text)
	}
	keyboard(w, tcell.KeyLeft)
	w.paint(s)
	if !strings.Contains(screenText(s), "Use one prompt") {
		t.Fatal("failed to return")
	}
	keyboard(w, tcell.KeyEscape)
	if w.mods.workflow != nil || w.draft.text() != reuseConversation {
		t.Fatal("picker retained after cancel")
	}
}
