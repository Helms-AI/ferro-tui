package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestDiscoverDashboardMods(t *testing.T) {
	for _, question := range []string{"/mod capabilities", "What can dashboard Mods do?"} {
		p := newPointerTest(t, "Chat")
		w := p.workspace
		w.agents = nil
		w.attachment = "private"
		w.draft.set(question)
		w.submit()
		if w.menu != "Dashboard Mods" || w.busy != "" || len(w.history) != 0 {
			t.Fatalf("expected local guide for %q, got %s %s", question, w.menu, w.notice)
		}
		p.screen.SetSize(40, 14)
		typeText(w, "run.test")
		p.paint(p.screen)
		if rows := w.options(); len(rows) != 1 || !strings.Contains(screenText(p.screen), "run.test") {
			t.Fatalf("search did not isolate test metric: %s", screenText(p.screen))
		}
		keyboard(w, tcell.KeyEnter)
		if w.menu != "" || !strings.HasPrefix(w.draft.text(), "Build a dashboard") || !strings.Contains(w.draft.text(), "run.test") || w.attachment != "private" || w.busy != "" {
			t.Fatal("expected editable draft without sending", w.draft.text())
		}
		w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
		w.prefs.Agent = "codex"
		w.submit()
		if w.mods.builder.stage != builderReview || strings.Contains(w.mods.builder.request.Prompt, "private") || w.mods.builder.cancel != nil {
			t.Fatal("expected separate review without private data")
		}
	}
}

func TestModCapabilityCompletion(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	typeText(w, "/mod cap")
	keyboard(w, tcell.KeyTab)
	if strings.TrimSpace(w.draft.text()) != "/mod capabilities" {
		t.Fatal(w.draft.text())
	}
}

func TestDashboardGuideKeyboard(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	if opts := w.commandChoices("/"); len(opts) == 0 || opts[0].label != "/help" {
		t.Error("slash no longer starts with help")
	}
	w.draft.set("/mod capabilities")
	w.submit()
	p.screen.SetSize(40, 14)
	typeText(w, "last test")
	p.paint(p.screen)
	for _, word := range []string{"Last test", "Enter Draft", "Esc Back"} {
		if !strings.Contains(screenText(p.screen), word) {
			t.Errorf("missing %s", word)
		}
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.draft.text() != "" || w.busy != "" {
		t.Fatal("guide initiated work on dismiss")
	}
}

func TestDashboardGuideLinks(t *testing.T) {
	for _, tc := range []struct{ label, id, request string }{
		{"Link · Paused Mods", "mods.paused", "Build a dashboard with a link to Paused Mods."},
		{"Link · Saved dashboards", "dashboards.saved", "Build a dashboard with a link to Saved dashboards."},
		{"Link · Saved workflows", "workflows.saved", "Build a dashboard with a link to Saved workflows."},
		{"Link · Agents", "agents.menu", "Build a dashboard with a link to Agents."},
	} {
		t.Run(tc.id, func(t *testing.T) {
			p := newPointerTest(t, "Chat")
			w := p.workspace
			w.agents = nil
			w.attachment = "private notes"
			w.draft.set("/mod capabilities")
			w.submit()
			typeText(w, "link")
			found := false
			for _, row := range w.options() {
				if row.label == tc.label && row.detail == tc.id {
					found = true
					break
				}
				keyboard(w, tcell.KeyDown)
			}
			if !found {
				t.Fatal("missing link example", tc.label, tc.id)
			}
			for _, cols := range []int{40, 90} {
				p.screen.SetSize(cols, 14)
				p.paint(p.screen)
				shown := screenText(p.screen)
				if !strings.Contains(shown, tc.label) || cols == 90 && !strings.Contains(shown, tc.id) {
					t.Fatalf("link not discoverable at %d columns: %s", cols, shown)
				}
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != "" || w.draft.text() != tc.request || w.attachment != "private notes" || w.busy != "" || len(w.history) != 0 || w.mods.builder.history.Revision() != 0 {
				t.Fatal("selection must only stage the link request", w.draft.text())
			}
		})
	}
}

func TestDashboardGuideLinkAndMetricStayDistinct(t *testing.T) {
	w := fixture(t)
	w.draft.set("/mod capabilities")
	w.submit()
	typeText(w, "mods.paused")
	rows := w.options()
	if len(rows) != 2 || rows[0].label != "Paused Mods" || rows[1].label != "Link · Paused Mods" {
		t.Fatal("expected distinct metric and link choices")
	}
	keyboard(w, tcell.KeyEnter)
	if w.draft.text() != "Build a dashboard showing the mods.paused metric." {
		t.Fatal(w.draft.text())
	}
	w.draft.set("/mod capabilities")
	w.submit()
	typeText(w, "navigate")
	keyboard(w, tcell.KeyEnter)
	if w.draft.text() != "Build a dashboard using the navigate component." {
		t.Fatal("lost generic example", w.draft.text())
	}
}

func TestDashboardGuideSharedMetrics(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("/mod capabilities")
	w.submit()
	typeText(w, "shared metrics")
	if rows := w.options(); len(rows) != 1 || rows[0].label != "Component · metrics" || !strings.Contains(rows[0].detail, "Shared metrics") {
		t.Fatalf("missing shared metrics example: %v", rows)
	}
	keyboard(w, tcell.KeyEnter)
	if got := w.draft.text(); got != "Build a dashboard showing metrics from dashboard project-pulse." || w.busy != "" || len(w.history) > 0 {
		t.Fatal(got, w.busy)
	}
}
