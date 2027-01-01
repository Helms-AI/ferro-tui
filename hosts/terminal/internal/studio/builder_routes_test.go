package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

func TestBuilderRoutesCreationToDesignReview(t *testing.T) {
	for _, text := range []string{
		"Build me a Mod that shows test results in a dashboard",
		"Create a dashboard showing test and build status",
		"Please design me a plugin with a dashboard",
		"Please create me a new project dashboard with metrics",
	} {
		t.Run(text, func(t *testing.T) {
			w := newPointerTest(t, "Chat").workspace
			w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
			w.prefs.Agent = "codex"
			w.history = []turn{{who: "You", body: "private conversation"}}
			w.attachment = "private selection"
			w.draft.set(text)
			if !w.localDashboardRequest(text) {
				t.Error("edited follow-up would bypass design review")
			}
			if !w.modChat(text) {
				t.Fatal("creation request fell through to normal Chat")
			}
			b := &w.mods.builder
			if w.menu != builderMenu || b.stage != builderReview || b.replies != nil || w.busy != "" || len(w.history) != 1 || !strings.HasPrefix(b.request.Prompt, dashboardInstructions) || !strings.Contains(b.request.Prompt, "dashboard") {
				t.Fatal("expected pending dashboard review", w.menu, w.notice)
			}
			if w.attachment != "private selection" || strings.Contains(b.request.Prompt, "private") {
				t.Fatal("private Chat context consumed or included")
			}
		})
	}
}

func TestBuilderRoutesOfflineAndSourceRequests(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	text := "Create a dashboard with the last test result"
	w.draft.set(text)
	if !w.modChat(text) || w.draft.text() != text || !strings.Contains(w.notice, "/mod new") {
		t.Fatal("offline creation should keep the draft and suggest the wizard", w.notice)
	}
	for _, question := range []string{"How do I create a dashboard?", "Create a dashboard.go file", "Build me a module", "Create a dashboard-test fixture"} {
		if w.modChat(question) || w.localDashboardRequest(question) {
			t.Errorf("captured unrelated prompt %q", question)
		}
	}
}
