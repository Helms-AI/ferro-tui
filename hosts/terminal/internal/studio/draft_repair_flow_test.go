package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDraftRepairFlow(t *testing.T) {
	for _, mode := range []string{"replace", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			w, target := workflowLookupFixture(t)
			t.Cleanup(w.mods.builder.stop)
			board, err := mod.Dashboard("Overview", []mod.Component{{Kind: "navigate", Value: "workflow:lost"}})
			if err != nil {
				t.Fatal(err)
			}
			board.ID, board.Name = "overview", "Overview"
			if err := w.modCatalog().Create(t.TempDir(), board); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			source := *w.modNamed(board.ID)
			w.layout, w.focus = node{Pane: "chat"}, 0
			if !w.reviseMod(source) {
				t.Fatal(w.notice)
			}
			screen := composerScreen(t, 40, 14)
			b := &w.mods.builder
			check := func(rev uint64, value string) string {
				t.Helper()
				w.paint(screen)
				text := screenText(screen)
				if w.menu != builderMenu || b.history.Revision() != rev || len(b.preview.entry.View) != 1 || b.preview.entry.View[0].Value != value {
					t.Fatal("unexpected draft", w.menu, w.notice, text)
				}
				if w.draft.text() != "private draft" || w.attachment != "private notes" || w.busy != "" || len(w.runs.latest) != 0 || w.confirm != nil || b.replies != nil || b.request.Prompt != "" || len(w.history) != 0 || strings.Contains(text, "private instructions") || !source.Current() || !target.Current() {
					t.Fatal("repair must stay local and preserve both files and Chat", w.notice)
				}
				return text
			}
			const instruction = "Fix broken links"
			typeText(w, instruction)
			keyboard(w, tcell.KeyEnter)
			if text := check(1, "workflow:lost"); !strings.Contains(text, "Repair link") || !strings.Contains(text, "lost") {
				t.Fatal("missing link picker", text)
			}
			keyboard(w, tcell.KeyEnter)
			if text := check(1, "workflow:lost"); !strings.Contains(text, "Choose replacement") || !strings.Contains(text, target.Name) {
				t.Fatal("missing replacement picker", text)
			}
			if mode == "cancel" {
				keyboard(w, tcell.KeyEscape)
				if text := check(1, "workflow:lost"); !strings.Contains(text, "Repair link") {
					t.Fatal("expected link picker", text)
				}
				keyboard(w, tcell.KeyEscape)
				if text := check(1, "workflow:lost"); b.instruction.text() != instruction || !strings.Contains(text, instruction) || strings.Contains(text, "Repair link") {
					t.Fatal("lost original instruction", text)
				}
				return
			}
			keyboard(w, tcell.KeyEnter)
			if text := check(2, "workflow:brief"); b.instruction.text() != "" || strings.Contains(text, "Choose replacement") {
				t.Fatal("did not return to builder", text)
			}
			keyboard(w, tcell.KeyCtrlZ)
			check(3, "workflow:lost")
			keyboard(w, tcell.KeyCtrlY)
			check(4, "workflow:brief")
		})
	}
}
