package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestRestorePreviousLocalForm(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Daily", menu: "Utilities"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	w.editSavedForm(e.ID)
	typeText(w, "Add a text field called Owner")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlS)
	typeText(w, "y")
	finishRevisionScan(t, w)
	current := w.modNamed(e.ID)
	if current == nil || !current.CanRestore || len(current.Fields) != 2 {
		t.Fatal("missing history", w.notice)
	}
	w.menuAt("")
	w.attachment = "unsent"
	w.draft.set("Restore form Daily")
	w.submit()
	b := &w.mods.builder
	if w.menu != builderMenu || b.history.Revision() != 2 || b.request.Prompt != "" || len(b.preview.entry.Fields) != 1 || w.attachment != "unsent" {
		t.Fatal("missing local preview", w.notice)
	}
	keyboard(w, tcell.KeyCtrlZ)
	if len(b.preview.entry.Fields) != 2 {
		t.Fatal("lost current design")
	}
	keyboard(w, tcell.KeyCtrlY)
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm == nil || !strings.Contains(w.question, "clear") || !strings.Contains(w.question, "Owner") || string(mustRead(t, e.Path)) != current.Source {
		t.Fatal("missing review or warning", w.question)
	}
	typeText(w, "n")
	if string(mustRead(t, e.Path)) != current.Source {
		t.Fatal("cancelled restore wrote file")
	}
	keyboard(w, tcell.KeyCtrlS)
	typeText(w, "y")
	finishRevisionScan(t, w)
	n := w.modNamed(e.ID)
	if n == nil || n.Menu != e.Menu || len(n.Fields) != 1 || n.ChatEnabled || !n.CanRestore || len(w.runs.latest) != 0 {
		t.Fatal("wrong form", w.notice)
	}
}

func TestRestoreFormWithoutHistoryPreservesChat(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Morning", menu: "Utilities"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	w.menuAt("")
	text := "Restore form " + e.Name
	w.draft.set(text)
	w.submit()
	if w.menu != "" || w.notice == "" || w.draft.text() != text || w.confirm != nil || w.mods.builder.history.Revision() != 0 || len(w.history) != 0 {
		t.Fatal("missing history consumed request", w.notice)
	}
}
