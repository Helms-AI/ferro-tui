package studio

import (
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestStarterTabList(t *testing.T) {
	for _, suffix := range []string{
		`"Git dashboard", agent-monitor, and mod-health.`,
		"git-dashboard and agent-monitor and mod-health",
		"git-dashboard, agent-monitor,",
	} {
		w, _ := templatePreviewFixture(t)
		w.layout, w.focus = node{Pane: "chat"}, 0
		w.prefs.Agent = "offline"
		text := "Please build me a dashboard named Watch with tabs " + suffix
		w.draft.set(text)
		keyboard(w, tcell.KeyEnter)
		if !w.localDashboardRequest(text) {
			t.Errorf("not recognized locally: %s", text)
			continue
		}
		if suffix[0] != '"' {
			if w.menu != "" || w.draft.text() != text || w.notice == "" {
				t.Errorf("malformed list consumed: %s", text)
			}
			continue
		}
		b := &w.mods.builder
		tabs := rootTabs(b.preview.entry.Manifest)
		if len(tabs) != 3 || tabs[0].Label != "Git dashboard" || tabs[1].Label != "Agent monitor" || tabs[2].Label != "Mod health" {
			t.Fatalf("expected three ordered tabs: %s", w.notice)
		}
	}
}
