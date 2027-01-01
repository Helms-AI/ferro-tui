package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestIndependentStatusFormViews(t *testing.T) {
	m := modWizard{name: "Team greeting", menu: "Mods"}.manifest()
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	s := composerScreen(t, 64, 16)
	p := painter{s, w.prefs.palette(), 64, 16}
	n := &node{Pane: "status"}
	paint := func(n *node) {
		s.Clear()
		w.drawStatusForm(p, rect{0, 0, 64, 16}, n, &e, true)
		s.Show()
	}
	paint(n)
	f := w.paintedStatusForm(n, &e)
	if f == nil || f == w.mods.forms[e.ID] {
		t.Fatal("missing isolated form")
	}
	f.fields["name"].set("Casey")
	copy := n.clone()
	paint(&copy)
	if other := w.paintedStatusForm(&copy, &e); other == nil || other == f || other.fields["name"].text() != "" {
		t.Fatal("cloned pane shared private input")
	}
	e.Digest = "replacement"
	if w.paintedStatusForm(n, &e) != nil {
		t.Fatal("stale hit target")
	}
	paint(n)
	next := w.paintedStatusForm(n, &e)
	if next == nil || !next.reselect || next.fields["name"].text() != "Casey" || !strings.Contains(screenText(s), "changed") {
		t.Fatal(screenText(s))
	}
}

func TestBoundStatusFormEndToEnd(t *testing.T) {
	m := modWizard{name: "Team greeting", menu: "Mods"}.manifest()
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "status"}, 0
	w.prefs.Panes = map[string]paneBinding{"status": {Form: e.ID, Path: e.Path}}
	w.draft.set("pending")
	s := composerScreen(t, 60, 17)
	w.paint(s)
	if !strings.Contains(screenText(s), "Team greeting") {
		t.Fatal(screenText(s))
	}
	typeText(w, "Casey")
	keyboard(w, tcell.KeyEnter)
	w.paint(s)
	if !strings.Contains(screenText(s), "Hello, Casey!") || w.draft.text() != "pending" || w.busy != "" || w.confirm != nil || w.modContext(e.ID).body != "" {
		t.Fatal(screenText(s), w.notice)
	}
}
