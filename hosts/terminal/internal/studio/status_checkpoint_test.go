package studio

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestStatusCheckpointRoundTrip(t *testing.T) {
	for _, route := range []string{"comparison", "dashboard"} {
		t.Run(route, func(t *testing.T) {
			w, e, _ := statusInputFixture(t)
			t.Cleanup(w.mods.stop)
			w.layout.divide("row", "status")
			w.name = "Work"
			s := composerScreen(t, 140, 30)
			w.paint(s)
			answers := []string{"first private", "second private"}
			var originals []*modForm
			for i, answer := range answers {
				w.focus = i
				typeText(w, answer)
				keyboard(w, tcell.KeyDown)
				if i == 1 {
					keyboard(w, tcell.KeyRight)
					keyboard(w, tcell.KeyDown)
					keyboard(w, tcell.KeyRight)
				}
				keyboard(w, tcell.KeyEnter)
				f := w.paintedStatusForm(w.active(), e)
				if f == nil || f.result == "" {
					t.Fatal("no initial preview")
				}
				f.fields["who"].checkpoint()
				originals = append(originals, f)
			}
			var saved *layoutCheckpoint
			if route == "comparison" {
				w.compareProviders([]agent.Provider{{ID: "codex"}})
				saved = w.parallel.prior.layout
			} else {
				w.installDashboard(node{Pane: "chat"})
				saved = w.priorLayout
			}
			for _, old := range originals {
				old.fields["who"].set("changed after leaving")
			}
			if route == "comparison" {
				w.backToWorkspace()
			} else {
				w.undoDashboard()
			}
			w.paint(s)
			if w.focus != 1 || w.attachment != "private" || w.draft.text() != "unsent" {
				t.Fatal("return disturbed focus or Chat")
			}
			for i, n := range w.layout.leaves() {
				f := w.paintedStatusForm(n, e)
				if f == nil || f.fields["who"].text() != answers[i] || f.chosen != i+1 ||
					(f.fields["rank"].text() == "High") != (i == 1) || (f.fields["done"].text() == "true") != (i == 1) {
					t.Fatalf("lost answers or selection in pane %d", i)
				}
				if f.result != "" || f.renderID != "" || f.provenance != nil || len(f.fields["who"].edits.undo) != 0 {
					t.Fatal("restored private history or result")
				}
				if v := saved.forms[i]; v != nil && (v.form.fields["who"] == f.fields["who"] || v.form.result != "" || len(v.form.fields["who"].edits.undo) != 0) {
					t.Fatal("retained editor or result in checkpoint")
				}
			}
			data, err := json.Marshal(w.prefs)
			if err != nil || strings.Contains(string(data), "first private") || strings.Contains(string(data), "second private") {
				t.Fatal("private answer persisted")
			}
		})
	}
}

func TestStatusCheckpointRejectsStaleBinding(t *testing.T) {
	for _, kind := range []string{"digest", "path", "provider", "changed on disk", "disabled"} {
		t.Run(kind, func(t *testing.T) {
			w, e, s := statusInputFixture(t)
			t.Cleanup(w.mods.stop)
			typeText(w, "private")
			w.installDashboard(node{Pane: "chat"})
			switch kind {
			case "digest":
				e.Digest = "updated"
			case "path":
				e.Path = "other"
			case "provider":
				w.agents = []agent.Provider{{ID: "codex"}}
				w.prefs.Agent = "codex"
			case "changed on disk":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			case "disabled":
				e.Disabled = true
			}
			w.undoDashboard()
			w.paint(s)
			if v := w.active().local().statusForm; v != nil && v.form.fields["who"].text() != "" {
				t.Fatal("restored stale private answer")
			}
		})
	}
}
