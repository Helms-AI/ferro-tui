package studio

import (
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardReferenceReview(t *testing.T) {
	for _, tc := range []struct {
		name       string
		references []mod.Component
		disclosure string
	}{
		{"static only", nil, ""},
		{"shared metrics", []mod.Component{{Kind: "metrics", Value: "dashboard:build"}}, "1 linked Mod ID"},
		{"distinct targets", []mod.Component{
			{Kind: "navigate", Value: "workflow:brief"},
			{Kind: "navigate", Value: "dashboard:build"},
			{Kind: "metrics", Value: "dashboard:build"},
		}, "2 linked Mod IDs"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := []mod.Component{{Kind: "navigate", Value: "mods.paused"}, {Kind: "metric", Binding: "run.build"}}
			view = append(view,
				mod.Component{Kind: "text", Value: "Release"},
				mod.Component{Kind: "list", Rows: [][]string{{"Check"}}},
				mod.Component{Kind: "table", Columns: []string{"Project"}, Rows: [][]string{{"API"}}},
			)
			m, err := mod.Dashboard("Overview", append(view, tc.references...))
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "overview", "Overview"
			w, _ := revisionFixture(t, m)
			w.runs.facts = map[string]runObservation{"build": {outcome: "private-live-result", at: time.Now()}}
			w.history = []turn{{who: "You", body: "private-transcript"}}
			if !w.modChat("/mod edit Overview") || w.menu != builderMenu {
				t.Fatal("missing builder", w.notice)
			}
			const instruction = "Change the heading to Delivery"
			typeText(w, instruction)
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if b.stage != builderReview || b.replies != nil || strings.Contains(b.request.Prompt, "private-") || !strings.HasSuffix(b.request.Prompt, instruction) {
				t.Fatal("expected isolated review before submission", w.notice)
			}
			screen := composerScreen(t, 40, 14)
			var pages strings.Builder
			rows := wrap(b.request.Prompt, 36)
			previous := -1
			for range rows {
				w.paint(screen)
				text := screenText(screen)
				for _, label := range []string{"Send to Codex?", "Includes text, lists and table data", "No live readings or chat history", "Enter Send", "Esc Edit", "PgDn More"} {
					if !strings.Contains(text, label) {
						t.Fatalf("missing %q at offset %d\n%s", label, w.scroll, text)
					}
				}
				if strings.Contains(text, "private-") || (tc.disclosure == "" && strings.Contains(text, "linked Mod ID")) || !strings.Contains(text, tc.disclosure) {
					t.Fatalf("expected disclosure %q at offset %d\n%s", tc.disclosure, w.scroll, text)
				}
				pages.WriteString(text)
				if previous == w.scroll {
					break
				}
				previous = w.scroll
				keyboard(w, tcell.KeyPgDn)
			}
			for _, row := range rows {
				if !strings.Contains(pages.String(), row) {
					t.Fatalf("could not review prompt line %q", row)
				}
			}
			keyboard(w, tcell.KeyEscape)
			if b.stage != builderChat || b.replies != nil || b.instruction.text() != instruction || b.history.Revision() != 1 {
				t.Fatal("cancel must retain the instruction and unedited dashboard")
			}
		})
	}
}
