package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestModDiagnosis(t *testing.T) {
	for _, state := range []string{"ready", "disabled", "broken", "unbound", "binding", "stale"} {
		t.Run(state, func(t *testing.T) {
			w, e := workflowLookupFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			entry := &w.mods.entries[0]
			want := "Ready offline"
			switch state {
			case "disabled":
				entry.Disabled = true
				want = "Disabled"
			case "broken":
				entry.Problem = "private error"
				want = "Needs repair"
			case "binding", "unbound":
				w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
				w.prefs.Agent = "codex"
				want = "No route for Codex"
				if state == "binding" {
					entry.Bindings = []mod.Binding{{Provider: "codex", Problem: "private detail"}}
					want = "Repair the Codex binding"
				}
			}
			const request = "Diagnose Mod Weekly Review"
			w.draft.set(request)
			w.submit()
			if w.menu != "Mod status" || !w.localDashboardRequest(request) || w.confirm != nil || w.busy != "" || len(w.history) > 0 || w.attachment != "private notes" {
				t.Fatal("expected private local diagnosis", w.menu, w.notice)
			}
			w.notice = "private prior notice"
			s := composerScreen(t, 40, 14)
			w.paint(s)
			text := screenText(s)
			for _, field := range []string{want, "Chat access", "Weekly Review", "Enter Manage"} {
				if !strings.Contains(text, field) {
					t.Fatalf("missing %q in %s", field, text)
				}
			}
			if strings.Contains(text, "private") || strings.Contains(text, e.Path) {
				t.Fatal("sensitive display", text)
			}
			if state == "stale" {
				entry.Digest = "other"
				w.paint(s)
				if strings.Contains(screenText(s), "Enter Manage") || !strings.Contains(screenText(s), "changed") {
					t.Fatal(screenText(s))
				}
				keyboard(w, tcell.KeyEnter)
				if w.menu == modDetailMenu {
					t.Fatal("followed stale entry")
				}
				return
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != modDetailMenu || w.mods.path != e.Path || w.confirm != nil || len(w.runs.latest) > 0 {
				t.Fatal("failed to open management", w.menu)
			}
		})
	}
}

func TestSharedMetricDiagnosis(t *testing.T) {
	for name, want := range map[string][]string{
		"mixed": {"Dashboard links", "empty · Ready", "Shared metrics", "empty · No metrics", "missing · Missing", "pulse · Ready"},
		"pulse": {"Shared metrics", "pulse · Self reference"},
	} {
		w := sharedMetricHealthFixture(t)
		w.draft.set("Diagnose Mod " + name)
		w.submit()
		s := composerScreen(t, 80, 32)
		w.paint(s)
		got := screenText(s)
		if w.menu != diagnosisMenu || w.confirm != nil || w.busy != "" || len(w.history) > 0 || strings.Contains(strings.ToLower(got), "private") {
			t.Fatal("expected private local diagnosis", w.menu, got)
		}
		for _, field := range want {
			if strings.Count(got, field) != 1 {
				t.Errorf("expected %q once: %s", field, got)
				break
			}
		}
	}
}
