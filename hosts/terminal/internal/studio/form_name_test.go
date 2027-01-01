package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestKeepAnotherStatusReport(t *testing.T) {
	m := modWizard{name: "Status report", menu: "Mods", kind: 2}.manifest()
	w, old := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.prefs.ModDirectory = t.TempDir()
	w.layout, w.focus = node{Pane: "chat"}, 0
	original := paneBinding{Form: old.ID, Path: old.Path}
	w.prefs.Panes = map[string]paneBinding{"status": original}
	w.draft.set("Build a status report form in Status")
	keyboard(w, tcell.KeyEnter)
	if w.menu != builderMenu || w.mods.builder.original != nil {
		t.Fatal("expected a new local preview", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyCtrlS)
	const name, id = "Status report 2", "status-report-2"
	review := w.mods.wizard.manifest()
	if w.menu != wizardMenu || review.Name != name || review.Title != name || review.ID != id {
		t.Fatal("expected distinct name, title and ID at save review", w.menu, review.Name, review.Title, review.ID)
	}
	if !old.Current() || w.modNamed(id) != nil || w.prefs.Panes["status"] != original {
		t.Fatal("premature save or binding")
	}
	keyboard(w, tcell.KeyEnter)
	finishRevisionScan(t, w)
	next := w.modNamed(id)
	if next == nil || next.Name != name || next.Title != name || next.Path == old.Path || next.ChatEnabled || !next.Current() || !old.Current() || string(mustRead(t, old.Path)) != old.Source {
		t.Fatal("expected two independent reports", w.notice)
	}
	if rows := w.options(); w.menu != "Bind Status" || w.choice < 0 || w.choice >= len(rows) || rows[w.choice].label != name || rows[w.choice].detail != "Form · "+id || w.prefs.Panes["status"] != original {
		t.Fatal("binding review did not select the new report independently", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if b := w.prefs.Panes["status"]; b.Form != id || b.Path != next.Path || !old.Current() {
		t.Fatal("wrong form applied", w.notice)
	}
}
