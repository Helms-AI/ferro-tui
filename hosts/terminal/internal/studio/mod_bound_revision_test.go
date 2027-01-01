package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func boundRevisionReview(t *testing.T) (*workspace, mod.Entry) {
	t.Helper()
	w, e := editDashboardFixture(t, "tools")
	w.layout = node{Split: "row", Ratio: 40, A: &node{Pane: "chat"}, B: &node{Pane: "tools"}}
	w.name, w.focus, w.zoom = "Team", 1, true
	w.prefs.Layouts = map[string]node{"Team": w.layout.clone()}
	screen := composerScreen(t, 120, 32)
	w.paint(screen)
	typeText(w, "/")
	if w.menu != builderMenu {
		t.Fatal("could not edit dashboard", w.notice)
	}
	revisionReply(t, w, `{"title":"Updated Pulse","view":[{"kind":"button","action":"check"}]}`)
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm == nil || !strings.Contains(w.question, "Updated Pulse") || string(mustRead(t, e.Path)) != e.Source {
		t.Fatal("missing review or premature write", w.notice)
	}
	return w, e
}

func TestBoundRevisionKeepsLayout(t *testing.T) {
	w, e := boundRevisionReview(t)
	leaf := w.active()
	state := leaf.local()
	typeText(w, "y")
	finishRevisionScan(t, w)
	if w.menu != "" || w.focus != 1 || w.active() != leaf || w.active().state != state || w.name != "Team" || !w.zoom || w.layout.Ratio != 40 || len(w.layout.leaves()) != 2 || w.active().Pane != "tools" {
		t.Fatal("save changed the bound layout", w.focus, w.name, w.zoom, w.active().Pane, w.notice)
	}
	updated := w.boundDashboard(w.active())
	if updated == nil || updated.Title != "Updated Pulse" || updated.Path != e.Path || !updated.Current() || updated.Digest == e.Digest || !updated.CanRestore {
		t.Fatal("missing reviewed revision", w.notice)
	}
	leaf.dashboardFor(updated)
	if !state.dashboard.reselect || w.busy != "" || w.confirm != nil {
		t.Fatal("reused stale dashboard action")
	}
}

func TestBoundRevisionContextChanges(t *testing.T) {
	for _, phase := range []string{"before approval", "during reload"} {
		for _, change := range []string{"rebound", "removed", "replaced"} {
			t.Run(phase+"/"+change, func(t *testing.T) {
				w, e := boundRevisionReview(t)
				if phase == "during reload" {
					typeText(w, "y")
				}
				switch change {
				case "rebound":
					w.prefs.Panes["tools"] = paneBinding{Dashboard: e.ID, Path: e.Path + ".other"}
				case "removed":
					w.layout, w.focus = node{Pane: "chat"}, 0
				case "replaced":
					w.layout.B = &node{Pane: "tools"}
				}
				leaf, focus := w.active(), w.focus
				if phase == "before approval" {
					typeText(w, "y")
					if w.menu != builderMenu || w.mods.events != nil || string(mustRead(t, e.Path)) != e.Source {
						t.Fatal("changed target accepted the save", w.menu, w.notice)
					}
				} else {
					finishRevisionScan(t, w)
					if w.active() != leaf || w.focus != focus || leaf.Mod != "" || w.name != "Team" || !w.zoom || strings.Contains(w.notice, "Ready") {
						t.Fatal("save redirected into a different pane", w.focus, w.notice)
					}
				}
			})
		}
	}
}

func TestBoundRevisionConcurrentChange(t *testing.T) {
	w, e := boundRevisionReview(t)
	leaf := w.active()
	typeText(w, "y")
	for w.mods.events != nil {
		select {
		case ev := <-w.mods.events:
			if ev.done {
				if err := os.WriteFile(e.Path, []byte(e.Source), 0600); err != nil {
					t.Fatal(err)
				}
			}
			w.receiveMods(ev)
		case <-t.Context().Done():
			t.Fatal("rescan canceled")
		}
	}
	if w.active() != leaf || w.menu != modSetup || strings.Contains(w.notice, "Ready") || string(mustRead(t, e.Path)) != e.Source {
		t.Fatal("accepted stale scan", w.menu, w.notice)
	}
}
