package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardStarterFlow(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	const request = "Create a dashboard called My desk from a template"
	w.draft.set(request)
	w.attachment = "private notes"
	b := &w.mods.builder
	checkLocal := func() {
		t.Helper()
		if w.attachment != "private notes" || w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || w.parallel.threads != nil {
			t.Fatal("unexpected dispatch or lost context", w.notice)
		}
		if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 {
			t.Fatal("unexpected write or registration", err)
		}
	}
	templates, err := mod.DashboardTemplates()
	if err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Choose dashboard template" || len(w.options()) != len(templates) || b.history.Revision() != 0 {
		t.Fatal("expected local dashboard template picker", w.menu, w.notice)
	}
	var launcher mod.Manifest
	for _, m := range templates {
		if m.Title == "Workspace launcher" {
			launcher = m
		}
	}
	for _, row := range w.options() {
		if !strings.Contains(row.detail, "Built-in") {
			t.Fatal("missing template origin", row.label, row.detail)
		}
	}
	typeText(w, "workspace launcher")
	if rows := w.options(); len(rows) != 1 || rows[0].label != "Workspace launcher" {
		t.Fatal("expected only Workspace launcher")
	}
	checkLocal()
	keyboard(w, tcell.KeyEnter)
	checkDraft := func() {
		t.Helper()
		preview := b.preview.entry
		if w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 || w.draft.text() != "" || preview.Title != "My desk" || !reflect.DeepEqual(preview.View, launcher.View) || !reflect.DeepEqual(preview.Commands, launcher.Commands) {
			t.Fatal("expected independent My desk launcher preview", w.menu, w.notice)
		}
		checkLocal()
	}
	checkDraft()
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != wizardMenu || w.mods.wizard.step != 5 || w.mods.wizard.manifest().Name != "My desk" {
		t.Fatal("expected My desk save review", w.menu, w.notice)
	}
	checkLocal()
	keyboard(w, tcell.KeyEscape)
	checkDraft()
}
