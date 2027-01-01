package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestComposeOpenedPack(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	file := filepath.Join(w.dir, "team.json")
	source := `[{"title":"Monitor","view":[{"kind":"metric","binding":"run.test"}]},{"title":"Quality checks","view":[{"kind":"button","action":"build"}]}]`
	if err := os.WriteFile(file, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Open dashboard templates from team.json")
	w.submit()
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.preview.entry.Title != "Monitor" {
		t.Fatal("missing draft", w.menu)
	}
	s := composerScreen(t, 130, 34)
	w.paint(s)
	if !strings.Contains(screenText(s), "Add pack template") {
		t.Fatal("missing composition hint")
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	request := "Add pack template Quality checks as a section"
	typeText(w, request)
	keyboard(w, tcell.KeyEnter)
	if b.history.Revision() != 2 || len(b.preview.entry.View) != 2 || len(b.preview.entry.Commands) != 1 || b.preview.entry.Commands[0].Action != "build" || w.confirm != nil || w.busy != "" || b.request.Prompt != "" {
		t.Fatal("lost the imported snapshot or chose a bundled name", w.notice)
	}
	keyboard(w, tcell.KeyCtrlZ)
	if len(b.preview.entry.View) != 1 {
		t.Fatal("undo failed")
	}
	keyboard(w, tcell.KeyCtrlY)
	typeText(w, request)
	keyboard(w, tcell.KeyEnter)
	if b.history.Revision() != 4 || b.instruction.text() != request || w.notice == "" {
		t.Fatal("duplicate changed the draft")
	}
	keyboard(w, tcell.KeyEscape)
	typeText(w, "y")
	w.previewNamedDashboard("Mod health")
	typeText(w, request)
	keyboard(w, tcell.KeyEnter)
	if b.history.Revision() != 1 || w.notice == "" || b.instruction.text() != request || b.request.Prompt != "" {
		t.Fatal("leaked pack after discard", w.notice)
	}
}
