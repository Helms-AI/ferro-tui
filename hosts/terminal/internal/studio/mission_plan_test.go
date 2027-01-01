package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestMissionPlanningDraft(t *testing.T) {
	w := newPointerTest(t, "Chat").workspace
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.attachment = "private context"
	const request = "Plan a mission: Cache packages: verify offline"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Ask agents" || !w.localDashboardRequest(request) || w.parallel.form.include || w.confirm != nil {
		t.Fatal("expected isolated mission editor", w.menu, w.notice)
	}
	for _, part := range []string{"Cache packages: verify offline", "- [ ]", "80 bytes", "verification", "stop"} {
		if !strings.Contains(w.query.text(), part) {
			t.Errorf("mission prompt missing %q", part)
		}
	}
	keyboard(w, tcell.KeyEscape)
	if w.draft.text() != request || w.attachment != "private context" {
		t.Fatal("cancel changed context")
	}
	long := "Plan a mission: " + strings.Repeat("a", inputLimit-20)
	w.draft.set(long)
	keyboard(w, tcell.KeyEnter)
	if w.menu != "" || w.notice == "" || w.draft.text() != long {
		t.Fatal("oversized planning prompt was silently clipped")
	}
	for _, text := range []string{"How do I plan a mission?", "Plan a missionary trip", "Plan a mission statement for the company"} {
		if w.localDashboardRequest(text) {
			t.Fatal("claimed unrelated chat", text)
		}
	}
}
