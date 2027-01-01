package studio

import (
	"os"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestMissionWorkflowGuide(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private notes"
	w.draft.set("What can form Mods do?")
	keyboard(w, tcell.KeyEnter)
	if w.menu != formGuide {
		t.Fatal("missing form guide", w.menu, w.notice)
	}
	typeText(w, "mission")
	if len(w.options()) != 1 {
		t.Fatal("expected one mission planning example", len(w.options()))
	}
	keyboard(w, tcell.KeyEnter)
	const request = "Create a mission planning workflow"
	b := &w.mods.builder
	if w.menu != "" || w.draft.text() != request || !w.localDashboardRequest(request) || b.history.Revision() != 0 {
		t.Fatal("expected staged local mission workflow request", w.menu, w.draft.text())
	}
	keyboard(w, tcell.KeyEnter)
	m, ok := b.history.Current()
	if !ok || w.menu != builderMenu || b.stage != builderChat || b.history.Revision() != 1 || b.original != nil || m.Title != "Mission planning" || m.SchemaVersion != 1 || len(m.Fields) == 0 || len(m.Commands) != 1 || m.Commands[0].Action != "render" {
		t.Fatal("missing local render-only mission preview", w.menu, w.notice)
	}
	if w.draft.text() != "" || w.attachment != "private notes" || len(w.history) != 0 || w.confirm != nil || w.busy != "" || w.parallel.busy() || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
		t.Fatal("preview dispatched work or lost Chat state", w.notice)
	}
	if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 {
		t.Fatal("preview wrote or registered a Mod", err)
	}
}

func TestMissionWorkflowDuplicateName(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Daily", menu: "Mods"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private notes"
	const request = "Create a mission planning workflow called Daily"
	w.draft.set(request)
	w.notice = ""
	keyboard(w, tcell.KeyEnter)
	if !w.localDashboardRequest(request) || w.menu != "" || w.notice == "" || w.draft.text() != request || w.mods.builder.history.Revision() != 0 {
		t.Fatal("expected local duplicate name correction", w.menu, w.notice)
	}
	if !e.Current() || len(w.mods.entries) != 1 || w.attachment != "private notes" || len(w.history) != 0 || w.confirm != nil || w.busy != "" || w.parallel.busy() || len(w.runs.latest) != 0 || w.mods.builder.request.Prompt != "" || w.mods.builder.replies != nil {
		t.Fatal("duplicate request changed registration or dispatched work", w.notice)
	}
}
