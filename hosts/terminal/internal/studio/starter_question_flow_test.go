package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestStarterQuestionFlow(t *testing.T) {
	for _, request := range []string{"Build me a pull request review workflow", "Create a mission planning workflow"} {
		t.Run(request, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.agents = nil
			w.prefs.Agent = "offline"
			w.draft.set(request)
			w.attachment = "private notes"
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 || !w.localDashboardRequest(request) {
				t.Fatal("expected local starter preview", w.menu, w.notice)
			}
			question := b.preview.entry.ReviewQuestion
			if strings.TrimSpace(question) == "" {
				t.Fatal("starter has no review question")
			}
			keyboard(w, tcell.KeyCtrlS)
			if w.menu != wizardMenu || w.mods.wizard.step != 5 || w.mods.wizard.manifest().ReviewQuestion != question {
				t.Fatal("save review lost question", w.menu, w.notice)
			}
			screen := composerScreen(t, 160, 60)
			w.paint(screen)
			text := screenText(screen)
			if !strings.Contains(text, "Approval required") || !strings.Contains(strings.Join(strings.Fields(text), " "), question) {
				t.Fatal("missing question or approval disclosure in save review", text)
			}
			keyboard(w, tcell.KeyEscape)
			if w.menu != builderMenu {
				t.Fatal("cancel lost preview", w.menu, w.notice)
			}
			if b.focus {
				keyboard(w, tcell.KeyTab)
			}
			typeText(w, "Remove the review question")
			keyboard(w, tcell.KeyEnter)
			if b.history.Revision() != 2 || b.preview.entry.ReviewQuestion != "" || b.instruction.text() != "" {
				t.Fatal("could not remove starter question locally", w.notice)
			}
			keyboard(w, tcell.KeyCtrlZ)
			if b.preview.entry.ReviewQuestion != question {
				t.Fatal("undo did not restore starter question")
			}
			if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 {
				t.Fatal("unapproved save", err)
			}
			if w.attachment != "private notes" || w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || w.parallel.busy() || len(w.history) != 0 || len(w.runs.latest) != 0 {
				t.Fatal("unexpected dispatch or Chat change", w.notice)
			}
		})
	}
}
