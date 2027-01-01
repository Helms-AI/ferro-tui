package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestIndependentFormTemplate(t *testing.T) {
	m := modWizard{name: "Daily", kind: 2, menu: "Operations"}.manifest()
	m.Fields[0].Default = "private default"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.mods.forms[e.ID].fields["subject"].set("temporary answer")
	w.prefs.ModDirectory = t.TempDir()
	w.attachment = "private"
	if !w.copyFormFrom("Daily", "Weekly") {
		t.Fatal("copy did not open", w.notice)
	}
	b := &w.mods.builder
	if !b.focus || b.original != nil || b.request.Prompt != "" || b.preview.textField().text() != "" {
		t.Fatal("expected private preview")
	}
	keyboard(w, tcell.KeyTab)
	typeText(w, "Add a toggle called Reviewed")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != wizardMenu || w.modNamed("weekly") != nil {
		t.Fatal("required review missing")
	}
	keyboard(w, tcell.KeyEnter)
	finishRevisionScan(t, w)
	saved := w.modNamed("weekly")
	if saved == nil || saved.ChatEnabled || saved.Menu != "Mods" || len(saved.Fields) != 4 || saved.Fields[3].Kind != "toggle" || strings.Contains(saved.Source, "private") || strings.Contains(saved.Source, "temporary answer") {
		t.Fatal("bad copy", w.notice)
	}
	if w.attachment != "private" || string(mustRead(t, e.Path)) != e.Source || len(w.runs.latest) != 0 {
		t.Fatal("source or context changed")
	}
}

func TestFormCopyGuards(t *testing.T) {
	w, _ := withMod(t, modWizard{name: "Team", menu: "Mods"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	for _, name := range []string{"", "Team", "TEAM", "../notes"} {
		if w.copyFormFrom("Team", name) || w.notice == "" || w.menu == builderMenu {
			t.Fatal("missing name guard", name)
		}
	}
	w.mods.builder.instruction.set("active draft")
	if w.copyFormFrom("Team", "Daily") || w.mods.builder.instruction.text() != "active draft" {
		t.Fatal("lost draft")
	}
}
