package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

const reuseConversation = "Turn this conversation into a reusable workflow"

func TestPickWorkflowSource(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	w.history = []turn{{who: "You", body: "Review the design"}, {who: "Codex", body: "private response"}, {who: "You", body: "private other task"}, {who: "Codex", body: "other reply"}}
	w.attachment = "private attachment"
	w.draft.set(reuseConversation)
	if !w.localDashboardRequest(reuseConversation) {
		t.Fatal("unhandled local workflow")
	}
	w.submit()
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if len(w.options()) != 2 || !strings.Contains(screenText(s), "Use one prompt") || strings.Contains(screenText(s), "private response") {
		t.Fatal("missing local picker", screenText(s))
	}
	keyboard(w, tcell.KeyEscape)
	if w.draft.text() != reuseConversation || w.attachment != "private attachment" {
		t.Fatal("lost draft on escape")
	}
	w.submit()
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || w.draft.text() != "" || !strings.HasPrefix(b.preview.entry.Template, "Review the design\n") || b.request.Prompt != "" || w.confirm != nil || w.busy != "" || len(w.mods.entries) > 0 {
		t.Fatal("not a local preview", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyTab)
	typeText(w, "Rename the first field")
	keyboard(w, tcell.KeyEnter)
	w.paint(s)
	if b.stage != builderReview || b.replies != nil || !strings.Contains(screenText(s), "Includes form and template text") || strings.Contains(b.request.Prompt, "private") || !strings.Contains(b.request.Prompt, "Review the design") {
		t.Fatal("unexpected provider disclosure", screenText(s))
	}
}

func TestWorkflowUnavailable(t *testing.T) {
	for _, scenario := range []string{"empty", "busy", "removed", "invalid"} {
		w, _ := templatePreviewFixture(t)
		if scenario != "empty" {
			w.history = []turn{{who: "You", body: "Reuse me"}, {who: "Codex", body: "Reply"}}
		}
		if scenario == "busy" {
			w.busy = "Agent"
		}
		if scenario == "invalid" {
			w.history[0].body = "Replace {target}"
		}
		w.draft.set(reuseConversation)
		w.submit()
		if scenario == "removed" {
			w.history = nil
		}
		if scenario == "removed" || scenario == "invalid" {
			keyboard(w, tcell.KeyEnter)
		}
		if w.notice == "" || w.menu == builderMenu || w.draft.text() != reuseConversation || w.mods.builder.request.Prompt != "" || len(w.mods.entries) != 0 {
			t.Fatal(scenario, w.menu, w.notice)
		}
	}
}
