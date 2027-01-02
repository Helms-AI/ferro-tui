package studio

import (
	"bytes"
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestTableAppendPickerGuards(t *testing.T) {
	for _, mode := range []string{"stale board", "changed draft"} {
		t.Run(mode, func(t *testing.T) {
			board, err := mod.ProjectBoardWithTasks("Checkout", []mod.TaskSnapshot{{Title: "Review API", Status: "In progress"}})
			if err != nil {
				t.Fatal(err)
			}
			board.ID, board.Name = "checkout", "Checkout"
			w, e := withMod(t, board, nil)
			t.Cleanup(w.mods.stop)
			keyboard(w, tcell.KeyF2)
			const answer = "| Name | Region |\n| --- | --- |\n| API | West |\n\nSecond table\n\n| Service | Owner |\n| --- | --- |\n| Checkout | Payments |"
			w.history = []turn{{who: "You", body: "List services"}, {who: "Codex", body: answer}}
			w.attachment = "private notes"
			draft := "Add this table to Checkout as Services"
			w.draft.set(draft)
			w.submit()
			if w.menu != replyTablesMenu || len(w.options()) != 2 || w.draft.text() != draft || !w.localDashboardRequest(draft) || !e.Current() || w.confirm != nil {
				t.Fatal("missing local two-table picker", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyDown)
			expected, err := os.ReadFile(e.Path)
			if err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "stale board":
				expected = append(expected, ' ')
				if err := os.WriteFile(e.Path, expected, 0600); err != nil {
					t.Fatal(err)
				}
			case "changed draft":
				draft = "Keep this replacement draft"
				w.draft.set(draft)
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu == builderMenu || w.mods.builder.history.Revision() != 0 || w.confirm != nil || w.notice == "" {
				t.Fatal("stale picker activated", w.menu, w.notice)
			}
			if w.draft.text() != draft || w.attachment != "private notes" || w.busy != "" || w.chat.waiting || len(w.history) != 2 || w.mods.builder.request.Prompt != "" {
				t.Fatal("lost Chat state or attempted dispatch")
			}
			if got, err := os.ReadFile(e.Path); err != nil || !bytes.Equal(got, expected) {
				t.Fatal("saved dashboard overwritten", err)
			}
		})
	}
}
