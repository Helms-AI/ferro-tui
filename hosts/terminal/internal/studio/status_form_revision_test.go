package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func statusFormReview(t *testing.T, focus int) (*workspace, mod.Entry) {
	t.Helper()
	w, e := withMod(t, previewExample(), nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.layout = node{Split: "row", Ratio: 58, A: &node{Pane: "chat"}, B: &node{Pane: "status"}}
	w.prefs.Panes = map[string]paneBinding{"status": {Form: e.ID, Path: e.Path}}
	w.name, w.focus = "Team", 1
	w.prefs.Layouts = map[string]node{"Team": w.layout.clone()}
	w.paint(composerScreen(t, 120, 32))
	typeText(w, "sensitive-value")
	keyboard(w, tcell.KeyEnter)
	if f := w.paintedStatusForm(w.active(), &e); f == nil || !strings.Contains(f.result, "sensitive-value") {
		t.Fatal("missing local preview", w.notice)
	}
	w.focus, w.zoom = focus, true
	w.editSavedForm(e.ID)
	if w.menu != builderMenu || w.mods.builder.preview.textField().text() != "" {
		t.Fatal("missing independent edit", w.notice)
	}
	typeText(w, "Add a text field called Owner")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm == nil || !strings.Contains(w.question, "Owner") || strings.Contains(w.question, "sensitive-value") || w.mods.builder.request.Prompt != "" {
		t.Fatal("expected local review without private input", w.notice)
	}
	return w, e
}

func TestStatusFormRevisionKeepsBoundPane(t *testing.T) {
	for focus, name := range []string{"Chat", "Status"} {
		t.Run(name, func(t *testing.T) {
			w, e := statusFormReview(t, focus)
			n := w.layout.B
			state := n.state
			typeText(w, "y")
			finishRevisionScan(t, w)
			if w.menu != "" || len(w.layout.leaves()) != 2 || w.layout.B != n || n.state != state || w.focus != focus || !w.zoom || w.name != "Team" || w.layout.Ratio != 58 {
				t.Fatal("form save disturbed layout or focus", w.notice)
			}
			next := w.boundForm(n)
			if next == nil || next.Digest == e.Digest || len(next.Fields) != 4 || !next.Current() {
				t.Fatal("missing saved revision", w.notice)
			}
			w.zoom = false
			w.paint(composerScreen(t, 120, 32))
			f := w.paintedStatusForm(n, next)
			if f == nil || f.fields["who"].text() != "sensitive-value" || !f.reselect || f.result != "" || w.modContext(e.ID).body != "" || w.mods.forms[e.ID].fields["who"].text() != "" {
				t.Fatal("bound form no longer isolated")
			}
		})
	}
}

func TestStatusFormRevisionRechecksOrigin(t *testing.T) {
	for _, phase := range []string{"before approval", "during reload"} {
		t.Run(phase, func(t *testing.T) {
			w, e := statusFormReview(t, 0)
			if phase == "before approval" {
				delete(w.prefs.Panes, "status")
				typeText(w, "y")
				if w.menu != builderMenu || w.mods.events != nil || string(mustRead(t, e.Path)) != e.Source {
					t.Fatal("saved after unbinding")
				}
			} else {
				typeText(w, "y")
				w.layout.B = &node{Pane: "status"}
				finishRevisionScan(t, w)
				if len(w.layout.leaves()) != 2 || w.focus != 0 || w.menu != modSetup || w.name != "Team" || !w.zoom {
					t.Fatal("redirected save into replacement pane", w.notice)
				}
			}
		})
	}
}
