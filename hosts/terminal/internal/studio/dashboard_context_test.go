package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func editDashboardFixture(t *testing.T, pane string) (*workspace, mod.Entry) {
	t.Helper()
	m, err := decodeDashboardDesign(roundTripDashboard)
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name, m.Menu = "pulse", "Private name", "Private group"
	w, _ := revisionFixture(t, m)
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
	if err != nil || len(entries) != 1 || !entries[0].Supports("codex") {
		t.Fatal("missing provider binding", err)
	}
	w.receiveMods(modEvent{done: true, entries: entries, providers: w.agents})
	e := entries[0]
	w.layout, w.focus = node{Pane: pane}, 0
	if pane == "mod" {
		w.layout.Mod = e.ID
	} else {
		w.prefs.Panes = map[string]paneBinding{pane: {Dashboard: e.ID, Path: e.Path}}
	}
	return w, e
}

func TestEditFocusedDashboard(t *testing.T) {
	for _, pane := range []string{"mod", "tools", "chat"} {
		t.Run(pane, func(t *testing.T) {
			w, e := editDashboardFixture(t, pane)
			w.draft.set("private draft")
			w.attachment = "private attachment"
			w.history = []turn{{who: "You", body: "private history"}}
			screen := composerScreen(t, 40, 14)
			w.paint(screen)
			if !strings.Contains(screenText(screen), "Project Pulse") {
				t.Fatal("dashboard did not render", screenText(screen))
			}
			w.key(tcell.NewEventKey(tcell.KeyRune, '/', tcell.ModAlt))
			if w.menu != "" {
				t.Fatal("modified slash opened builder")
			}
			typeText(w, "/")
			b := &w.mods.builder
			if w.menu != builderMenu || b.original == nil || b.original.Path != e.Path || b.original.Digest != e.Digest || b.stage != builderChat || b.request.Prompt != "" || b.replies != nil {
				t.Fatal("slash did not start a local revision of the focused dashboard", w.menu, w.notice)
			}
			typeText(w, "Make this more compact")
			keyboard(w, tcell.KeyEnter)
			if b.stage != builderReview || b.replies != nil || !strings.Contains(b.request.Prompt, "Make this more compact") || !strings.Contains(b.request.Prompt, "Project Pulse") || strings.Contains(strings.ToLower(b.request.Prompt), "private") || strings.Contains(b.request.Prompt, e.Path) {
				t.Fatal("review must contain only the dashboard projection and instruction")
			}
			keyboard(w, tcell.KeyEscape)
			keyboard(w, tcell.KeyEscape)
			typeText(w, "y")
			if w.menu != "" || w.active().Pane != pane || w.draft.text() != "private draft" || w.attachment != "private attachment" || w.busy != "" || w.confirm != nil {
				t.Fatal("leaving the editor lost context")
			}
		})
	}
}

func TestEditFocusedDashboardRequiresPaintedIdentity(t *testing.T) {
	for _, change := range []string{"unpainted", "new digest", "new registration", "unsupported", "disabled", "modified file", "busy"} {
		t.Run(change, func(t *testing.T) {
			w, e := editDashboardFixture(t, "mod")
			if change != "unpainted" {
				w.paint(composerScreen(t, 120, 28))
			}
			switch change {
			case "new digest":
				w.active().state.dashboard.digest = "old"
			case "new registration":
				w.active().state.dashboard.path = "other"
			case "unsupported":
				w.modNamed(e.ID).Bindings = nil
			case "disabled":
				w.modNamed(e.ID).Disabled = true
			case "modified file":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			case "busy":
				w.busy = "active request"
			}
			typeText(w, "/")
			if w.menu != "" || w.mods.builder.original != nil || w.mods.builder.replies != nil {
				t.Fatal("opened a stale or unavailable dashboard")
			}
		})
	}
}
