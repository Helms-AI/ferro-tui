package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardWorkflowDependency(t *testing.T) {
	testLinkedMod(t, "workflow")
}

func TestLinkedDashboard(t *testing.T) {
	testLinkedMod(t, "dashboard")
}

func testLinkedMod(t *testing.T, kind string) {
	for _, mode := range []string{"open", "mouse", "disabled", "ambiguous", "stale", "replaced", "busy", "missing", "preview", "wrong kind"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.Dashboard("Launcher", []mod.Component{{Kind: "navigate", Value: kind + ":brief"}})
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
			if (kind == "dashboard") != (mode == "wrong kind") {
				form, err = mod.Dashboard("Brief", []mod.Component{{Kind: "navigate", Value: "dashboard:launcher"}, {Kind: "button", Action: "test"}})
				if err != nil {
					t.Fatal(err)
				}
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
			if kind == "dashboard" && mode == "open" {
				count := len(w.layout.leaves())
				w.paint(screen)
				keyboard(w, tcell.KeyEnter)
				if w.active().Mod != "launcher" || len(w.layout.leaves()) != count || w.confirm != nil || len(w.runs.latest) != 0 {
					t.Fatal("back link did not reuse origin", w.notice)
				}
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

func TestLinkedDashboardReusesBoundPane(t *testing.T) {
	m, err := mod.Dashboard("Overview", []mod.Component{{Kind: "navigate", Value: "dashboard:explorer"}})
	if err != nil {
		t.Fatal(err)
	}
	m.Name, m.ID = "Overview", "overview"
	w, _ := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	child, err := mod.Dashboard("Explorer", []mod.Component{{Kind: "navigate", Value: "project.files"}})
	if err != nil {
		t.Fatal(err)
	}
	child.ID, child.Name = "explorer", "Explorer"
	if err := w.modCatalog().Create(t.TempDir(), child); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	w.prefs.Panes = map[string]paneBinding{"files": {Dashboard: "explorer", Path: w.modNamed("explorer").Path}}
	origin := w.active()
	origin.divide("row", "files")
	count := len(w.layout.leaves())
	w.paint(composerScreen(t, 180, 32))
	keyboard(w, tcell.KeyEnter)
	if w.active() != origin.B || len(w.layout.leaves()) != count {
		t.Fatal("opened a duplicate instead of focusing the bound Project pane", w.notice)
	}
}
