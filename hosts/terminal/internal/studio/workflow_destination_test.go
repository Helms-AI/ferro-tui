package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardWorkflowDependency(t *testing.T) {
	for _, mode := range []string{"open", "mouse", "disabled", "ambiguous", "stale", "replaced", "busy", "missing", "preview", "wrong kind"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.Dashboard("Launcher", []mod.Component{{Kind: "navigate", Value: "workflow:brief"}})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "launcher", "Launcher"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			form, err := mod.PromptWorkflow("private instructions")
			if err != nil {
				t.Fatal(err)
			}
			if mode == "wrong kind" {
				form = m
			}
			form.ID, form.Name = "brief", "Weekly Review"
			if err := w.modCatalog().Create(t.TempDir(), form); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			w.draft.set("unsent")
			target := w.modNamed("brief")
			switch mode {
			case "disabled":
				target.Disabled = true
			case "missing":
				w.mods.entries = []mod.Entry{e}
			case "ambiguous":
				w.mods.entries = append(w.mods.entries, *target)
			}
			screen := composerScreen(t, 140, 32)
			if mode == "preview" {
				var d dashboardView
				d.draw(w, painter{screen, defaults().palette(), 140, 32}, rect{0, 0, 60, 6}, &e, true, true)
				if d.selection() >= 0 || d.click(2, 0) != "" {
					t.Fatal("interactive preview")
				}
				return
			}
			w.paint(screen)
			body := screenText(screen)
			if !strings.Contains(body, "brief") || strings.Contains(body, "private instructions") {
				t.Fatal(body)
			}
			switch mode {
			case "missing", "disabled", "ambiguous", "wrong kind":
				if !strings.Contains(body, "Unavailable") || w.active().dashboardFor(&e).selection() >= 0 {
					t.Fatal(body)
				}
			case "busy":
				w.busy = "pending"
			case "stale":
				if err := os.WriteFile(target.Path, []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			case "replaced":
				target.Digest = "replaced"
			}
			if mode == "mouse" {
				w.dashboardAction(&e, w.active().dashboardFor(&e).click(2, 0))
			} else {
				keyboard(w, tcell.KeyEnter)
			}
			if (w.active().Mod == "brief") != (mode == "open" || mode == "mouse") || w.draft.text() != "unsent" || w.confirm != nil || len(w.runs.latest) != 0 || w.menu != "" {
				t.Fatal(w.active().Mod, w.notice)
			}
		})
	}
}
func TestWorkflowLinkSummary(t *testing.T) {
	before, _ := mod.Dashboard("Launcher", []mod.Component{{Kind: "text", Value: "Test"}})
	after, _ := mod.Dashboard("Launcher", []mod.Component{{Kind: "text", Value: "Test"}, {Kind: "navigate", Value: "workflow:brief"}})
	if got := designSummary(before, after); !strings.Contains(got, "Workflow · brief link 0 → 1") {
		t.Fatal(got)
	}
}
