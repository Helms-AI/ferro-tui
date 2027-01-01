package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestProjectBoardTabProjection(t *testing.T) {
	source, err := mod.Dashboard("Private source", []mod.Component{{Kind: "metric", Binding: "run.build", Label: "Private build"}, {Kind: "text", Value: "Private notes"}, {Kind: "button", Action: "build", Label: "Private action"}})
	if err != nil {
		t.Fatal(err)
	}
	source.ID, source.Name = "qa-source", "Quality"
	w, saved := revisionFixture(t, source)
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	newBoard := func() mod.Manifest {
		t.Helper()
		m, err := mod.ProjectBoardWithTasks("Project board", []mod.TaskSnapshot{{Title: "Review", Status: "To do"}})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	original := newBoard()
	expected := newBoard()
	checks := &expected.View[0].Children[2]
	if checks.Label != "Checks" {
		t.Fatal("missing Checks tab")
	}
	checks.Children = append(checks.Children, mod.Component{Kind: "metrics", Value: "dashboard:qa-source"})
	if !w.previewDashboardTemplate(original) {
		t.Fatal(w.notice)
	}
	b := &w.mods.builder
	screen := composerScreen(t, 120, 32)
	w.paint(screen)
	keyboard(w, tcell.KeyTab)
	typeText(w, "Add live metrics from dashboard Quality to tab Checks")
	keyboard(w, tcell.KeyEnter)
	check := func(revision uint64, want mod.Manifest) {
		t.Helper()
		w.paint(screen)
		if w.menu != builderMenu || b.stage != builderChat || b.history.Revision() != revision || !reflect.DeepEqual(b.preview.entry.Manifest, want) {
			t.Fatalf("expected revision %d with only the requested reference change: %s", revision, w.notice)
		}
		if b.replies != nil || b.request.Prompt != "" || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 || !saved.Current() || len(w.mods.entries) != 1 {
			t.Fatal("draft edit sent a request, ran an action or changed saved Mods")
		}
		if strings.Contains(screenText(screen), "Private") {
			t.Fatal("preview disclosed source content")
		}
	}
	check(2, expected)
	if b.preview.dashboard.tabs["/0"] != 2 || b.instruction.text() != "" {
		t.Fatal("edited Checks tab was not selected")
	}
	keyboard(w, tcell.KeyCtrlZ)
	check(3, original)
	keyboard(w, tcell.KeyCtrlY)
	check(4, expected)
}
