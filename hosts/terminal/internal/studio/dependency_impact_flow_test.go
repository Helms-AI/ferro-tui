package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestWorkflowDependencyImpactReview(t *testing.T) {
	for _, action := range []string{"Disable", "Unregister"} {
		t.Run(action, func(t *testing.T) {
			w, target := workflowLookupFixture(t)
			board, err := mod.Dashboard("Private title", []mod.Component{{Kind: "text", Value: "Private notes"}, {Kind: "navigate", Value: "workflow:brief"}})
			if err != nil {
				t.Fatal(err)
			}
			board.ID, board.Name = "desk", "Private label"
			if err := w.modCatalog().Create(t.TempDir(), board); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil || len(entries) != 2 {
				t.Fatal("missing fixture", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			w.layout, w.focus = node{Pane: "chat"}, 0
			const request = "Disable Mod Weekly Review"
			w.draft.set(request)
			if action == "Disable" {
				keyboard(w, tcell.KeyEnter)
			} else {
				w.mods.path = target.Path
				w.menuAt(modDetailMenu)
				for _, item := range w.modActions() {
					if item.label == "Unregister" {
						item.choose()
						break
					}
				}
			}
			if w.confirm == nil || !strings.Contains(w.question, action) {
				t.Fatal("missing confirmation", w.notice)
			}
			if !strings.Contains(w.question, "Available dashboards · desk") {
				t.Error("missing dashboard impact", w.question)
			}
			for _, excluded := range []string{board.Name, board.Title, "Private notes", "private instructions", "private notes"} {
				if strings.Contains(w.question, excluded) {
					t.Error("confirmation disclosed private data")
				}
			}
			typeText(w, "n")
			if w.confirm != nil || w.mods.events != nil || w.draft.text() != request || w.attachment != "private notes" || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || w.mods.builder.request.Prompt != "" {
				t.Fatal("cancel dispatched work or consumed Chat")
			}
			current, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil || len(current) != 2 || !target.Current() || !w.modNamed(board.ID).Current() {
				t.Fatal("cancel changed registration or saved files", err)
			}
			for _, entry := range current {
				if entry.Disabled {
					t.Fatal("cancel disabled a Mod")
				}
			}
		})
	}
}
