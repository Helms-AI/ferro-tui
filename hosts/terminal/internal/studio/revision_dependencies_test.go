package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestRevisionNamesUnavailableDependenciesBeforeSave(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "metric", Binding: "run.build"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, e := revisionFixture(t, m)
	if !w.openRevision(e, nil) {
		t.Fatal(w.notice)
	}
	typeText(w, "Add a link to workflow missing")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm == nil || !strings.Contains(w.question, "Workflow · missing · Missing") || !strings.Contains(w.question, "workflow:missing") || !e.Current() {
		t.Fatal("missing warning or review", w.notice, w.question)
	}
	keyboard(w, tcell.KeyEscape)
	if w.confirm != nil || w.menu != builderMenu || !e.Current() {
		t.Fatal("cancel changed saved dashboard")
	}
	keyboard(w, tcell.KeyCtrlZ)
	typeText(w, "Add the file count")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm == nil || strings.Contains(w.question, "Missing") || !e.Current() {
		t.Fatal("obsolete warning", w.notice)
	}
}
