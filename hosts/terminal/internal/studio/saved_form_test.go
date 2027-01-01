package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestLocalFormRevisionReview(t *testing.T) {
	m := modWizard{name: "Daily", menu: "Utilities"}.manifest()
	m.Fields[0].Default = "Sample"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.mods.forms[e.ID].fields["name"].set("private input")
	w.draft.set("Edit my saved form Daily")
	w.editSavedForm("Daily")
	if w.menu != builderMenu || w.draft.text() != "" || w.mods.builder.preview.textField().text() != "Sample" {
		t.Fatal("expected offline form draft with default", w.notice)
	}
	typeText(w, "Add a text field called Owner")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm == nil || !strings.Contains(w.question, "Owner") || strings.Contains(w.question, "private input") || string(mustRead(t, e.Path)) != e.Source {
		t.Fatal("expected local review", w.notice)
	}
	typeText(w, "y")
	finishRevisionScan(t, w)
	n := w.modNamed(e.ID)
	if n == nil || len(n.Fields) != 2 || n.Menu != m.Menu || n.Fields[0].Default != "Sample" || !n.CanRestore || n.ChatEnabled || w.mods.forms[e.ID].fields["name"].text() != "private input" {
		t.Fatal("bad revision", w.notice)
	}
}
