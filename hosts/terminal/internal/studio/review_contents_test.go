package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardReviewContents(t *testing.T) {
	for _, tc := range []struct {
		name       string
		view       []mod.Component
		disclosure string
		payload    string
	}{
		{"layout", []mod.Component{{Kind: "metric", Label: "Build result", Binding: "run.build"}, {Kind: "navigate", Value: "workflow:brief"}}, "Includes layout and labels", "Build result"},
		{"nested table", []mod.Component{{Kind: "group", Children: []mod.Component{{Kind: "table", Columns: []string{"Service"}, Rows: [][]string{{"billing-service"}}}}}}, "Includes table data", "billing-service"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := mod.Dashboard("Delivery", tc.view)
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "delivery", "Delivery"
			w, _ := revisionFixture(t, m)
			if !w.modChat("/mod edit Delivery") || w.menu != builderMenu {
				t.Fatal("expected saved design", w.menu, w.notice)
			}
			const instruction = "Make the heading more descriptive"
			typeText(w, instruction)
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if b.stage != builderReview || b.replies != nil || w.busy != "" || !strings.Contains(b.request.Prompt, tc.payload) || !strings.HasSuffix(b.request.Prompt, instruction) {
				t.Fatal("expected full design staged for review without dispatch", w.notice)
			}
			screen := composerScreen(t, 40, 14)
			w.paint(screen)
			text := screenText(screen)
			if got := strings.TrimSpace(strings.Split(text, "\n")[1]); got != tc.disclosure {
				t.Errorf("review says %q, want %q", got, tc.disclosure)
			}
			for _, label := range []string{"Send to Codex?", "No live readings or chat history", "Enter Send", "Esc Edit"} {
				if !strings.Contains(text, label) {
					t.Errorf("missing %q in review\n%s", label, text)
				}
			}
			keyboard(w, tcell.KeyEscape)
			if b.stage != builderChat || b.replies != nil || b.instruction.text() != instruction || b.history.Revision() != 1 {
				t.Fatal("cancel changed the design or lost the instruction")
			}
		})
	}
}
