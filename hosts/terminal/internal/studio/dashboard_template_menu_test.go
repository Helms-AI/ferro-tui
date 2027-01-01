package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestChatLocalDashboardTemplates(t *testing.T) {
	for _, question := range []string{"/mod templates", "Show me dashboard templates.", "Build a dashboard from a template"} {
		p := newPointerTest(t, "Chat")
		w := p.workspace
		w.agents = nil
		w.attachment = "private"
		w.draft.set(question)
		w.submit()
		if w.menu != "Dashboard templates" || w.busy != "" || len(w.history) != 0 {
			t.Fatalf("no local picker for %q", question)
		}
		p.screen.SetSize(40, 14)
		p.paint(p.screen)
		for _, label := range []string{"Project Pulse", "Tool Readiness", "Quality Checks", "Enter Preview"} {
			if !strings.Contains(screenText(p.screen), label) {
				t.Fatal(label, screenText(p.screen))
			}
		}
		keyboard(w, tcell.KeyDown)
		keyboard(w, tcell.KeyEnter)
		if w.menu != builderMenu || w.mods.builder.preview.entry.Title != "Tool Readiness" || w.mods.builder.replies != nil || w.attachment != "private" || w.draft.text() != "" {
			t.Fatal("expected isolated template preview", w.notice)
		}
	}
}
func TestDashboardTemplatesRespectActiveRequest(t *testing.T) {
	w := newPointerTest(t, "Chat").workspace
	w.busy = "active"
	w.draft.set("/mod templates")
	w.submit()
	if w.menu != "" || w.draft.text() != "/mod templates" || w.notice == "" {
		t.Fatalf("active work interrupted %q %q", w.menu, w.notice)
	}
}
