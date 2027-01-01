package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestGitDashboardLocalPreview(t *testing.T) {
	for _, request := range []string{"Build me a Git dashboard beside Chat", "Create a Git dashboard", "Create me a Git dashboard beside Chat", "Build a Git dashboard", "Please build a git dashboard beside chat."} {
		t.Run(request, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			scriptedChat(t, w, "unexpected reply", false)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.attachText("private notes", "unsent details")
			w.draft.set(request)
			w.submit()
			b := &w.mods.builder
			if w.menu != builderMenu || !b.focus || b.history.Revision() != 1 || b.original != nil || b.stage != builderChat || b.request.Prompt != "" || b.replies != nil {
				t.Fatal("expected a local preview", w.menu, w.notice)
			}
			m, ok := b.history.Current()
			if !ok || m.Title != "Git dashboard" || !mod.HasDashboardMetric(m.View, "git.branch") || !mod.HasDashboardMetric(m.View, "run.check") || !mod.HasDashboardMetric(m.View, "run.test") {
				t.Fatal("missing Git dashboard metrics")
			}
			screen := composerScreen(t, 40, 14)
			w.paint(screen)
			for _, label := range []string{"Git dashboard", "Branch", "Check", "Tests"} {
				if !strings.Contains(screenText(screen), label) {
					t.Fatal("missing metric or title", label, screenText(screen))
				}
			}
			if w.draft.text() != "" || w.attachment != "unsent details" || len(w.history) != 0 || w.busy != "" || len(w.runs.latest) != 0 || w.confirm != nil || len(w.mods.entries) != 0 || w.layout.Pane != "chat" {
				t.Fatal("preview changed workspace or dispatched a request")
			}
		})
	}
}

func TestGitDashboardOfflineSave(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Build me a Git dashboard beside Chat")
	w.submit()
	keyboard(w, tcell.KeyCtrlS)
	destination := filepath.Join(w.prefs.ModDirectory, "git-dashboard", "mod.json")
	if _, err := os.Stat(destination); !os.IsNotExist(err) || w.menu != wizardMenu || w.layout.Pane != "chat" || len(w.mods.entries) != 0 {
		t.Fatal("expected review before registration", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != builderMenu || w.mods.builder.history.Revision() != 1 {
		t.Fatal("cancel lost draft")
	}
	keyboard(w, tcell.KeyCtrlS)
	keyboard(w, tcell.KeyEnter)
	finishRevisionScan(t, w)
	saved := w.modNamed("git-dashboard")
	if saved == nil || saved.ChatEnabled || !mod.HasDashboardMetric(saved.View, "git.branch") || w.layout.Split != "row" || w.layout.A.Pane != "chat" || w.layout.B.Mod != saved.ID || w.active() != w.layout.B || len(w.runs.latest) != 0 {
		t.Fatal("expected private dashboard beside Chat", w.notice)
	}
}

func TestGitDashboardRoutingGuards(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	const request = "Build me a Git dashboard beside Chat"
	for _, text := range []string{"Build a Git dashboard in our web app", "How do I build a Git dashboard?", "Build a Git dashboard and run tests", "Build a Git dashboard\nrun checks"} {
		if w.localDashboardRequest(text) || w.modChat(text) {
			t.Errorf("claimed unrelated request %q", text)
		}
	}
	w.chat.queue = []followUp{{}}
	w.draft.set(request)
	if !w.localDashboardRequest(request) || !w.modChat(request) || w.menu != "" || w.draft.text() != request || w.notice == "" || len(w.chat.queue) != 1 {
		t.Error("pending work lost")
	}
	w.chat.queue = nil
	w.mods.builder.instruction.set("unsent edit")
	if !w.modChat(request) || w.menu != "" || w.mods.builder.instruction.text() != "unsent edit" || w.draft.text() != request {
		t.Error("replaced an existing draft")
	}
}

func TestGitDashboardFollowupRemainsLocal(t *testing.T) {
	w := queueTwo(t)
	keyboard(w, tcell.KeyCtrlY)
	finishChat(t, w, false)
	const text = "Build a Git dashboard"
	w.draft.set(text)
	keyboard(w, tcell.KeyEnter)
	if w.chat.editing == nil || w.draft.text() != text || w.menu != "" || len(w.history) != 2 || w.busy != "" {
		t.Fatal("follow-up opened a preview or sent to a provider")
	}
	keyboard(w, tcell.KeyEscape)
	if len(w.chat.queue) != 2 || w.chat.queue[0].text != "First" {
		t.Fatal("lost original queued item")
	}
}
