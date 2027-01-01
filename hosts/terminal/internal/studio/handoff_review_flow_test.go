package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestHandoffReviewFlow(t *testing.T) {
	board, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{{Title: "Review API", Status: "In progress"}, {Title: "private archive", Status: "Done"}, {Title: "Plan tests", Status: "To do"}})
	if err != nil {
		t.Fatal(err)
	}
	board.ID, board.Name = "desk", "Desk"
	w, saved := withMod(t, board, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.prefs.Agent = "offline"
	w.agents = nil
	w.prefs.ModDirectory = t.TempDir()
	keyboard(w, tcell.KeyF2)
	w.attachment = "private notes"
	w.draft.set("Create a handoff from open tasks on Desk")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.original != nil {
		t.Fatal("expected local handoff preview", w.menu, w.notice)
	}
	m := b.preview.entry.Manifest
	const cue = "Which verification checks or stop conditions"
	if !strings.Contains(m.ReviewQuestion, cue) {
		t.Fatal("missing handoff review question")
	}
	if !strings.Contains(m.Template, "Review API · In progress") || !strings.Contains(m.Template, "Plan tests · To do") || strings.Contains(m.Template+m.ReviewQuestion, "private") || strings.Contains(m.Template, cue) {
		t.Fatal("expected scoped tasks and a separate question")
	}
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != wizardMenu || w.mods.wizard.step != 5 || w.mods.wizard.manifest().ReviewQuestion != m.ReviewQuestion {
		t.Fatal("save review lost handoff question", w.menu, w.notice)
	}
	screen := composerScreen(t, 160, 60)
	w.paint(screen)
	text := screenText(screen)
	if !strings.Contains(text, cue) || !strings.Contains(text, "Approval required") {
		t.Fatal("missing question disclosure in review")
	}
	if !saved.Current() || len(w.mods.entries) != 1 || w.busy != "" || w.parallel.busy() || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || w.attachment != "private notes" {
		t.Fatal("unexpected write, dispatch or lost attachment")
	}
}
