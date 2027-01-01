package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestAgentStatusLocalDuringReply(t *testing.T) {
	w := fixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.chat.ctx = t.Context()
	canceled := false
	w.cancel = func() { canceled = true }
	w.busy = "private task"
	w.activity = agent.Searching
	w.attachment = "private attachment"
	w.chat.queue = []followUp{{text: "queued example"}}
	const question = "What are my agents doing?"
	w.draft.set(question)
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Agent activity" || w.draft.text() != "" || !w.readingMenu(w.menu) {
		t.Fatal("missing local activity", w.menu, w.notice)
	}
	if !w.localDashboardRequest(question) {
		t.Fatal("follow-up bypass")
	}
	s := composerScreen(t, 48, 16)
	w.paint(s)
	if got := screenText(s); !strings.Contains(got, "Searching") || strings.Contains(got, "private") || strings.Contains(got, "queued example") {
		t.Fatal(got)
	}
	keyboard(w, tcell.KeyDown)
	if w.scroll != 1 {
		t.Fatal("missing scroll")
	}
	keyboard(w, tcell.KeyEscape)
	if canceled || w.menu != "" || w.attachment != "private attachment" || w.busy != "private task" || len(w.chat.queue) != 1 || w.chat.queue[0].text != "queued example" || len(w.history) > 0 {
		t.Fatal("changed pending work")
	}
}

func TestAgentStatusIdleOffline(t *testing.T) {
	w := fixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Which agents are running?")
	w.submit()
	if w.menu != "Agent activity" || w.parallel.threads != nil || w.confirm != nil || len(w.chat.queue) != 0 || w.busy != "" {
		t.Fatal("missing offline status", w.notice)
	}
}
