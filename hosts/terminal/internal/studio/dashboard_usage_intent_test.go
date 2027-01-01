package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestDashboardUsageQuestion(t *testing.T) {
	for _, tc := range []struct {
		text  string
		valid bool
	}{
		{"What uses dashboard quality?", true},
		{"Which dashboards use saved dashboard Quality?", true},
		{"Which dashboards use workflow absent?", true},
		{"What uses workflow BAD?", false},
		{"Which dashboards use workflow brief and run tests?", false},
		{"What uses saved dashboard Unknown?", false},
	} {
		t.Run(tc.text, func(t *testing.T) {
			w, _ := offlineRevisionFixture(t, "chat")
			w.draft.set(tc.text)
			w.submit()
			if !w.localDashboardRequest(tc.text) || w.draft.text() != tc.text || len(w.history) > 0 || w.busy != "" {
				t.Fatal("did not stay local", w.notice)
			}
			if !tc.valid {
				if w.menu != "" || w.notice == "" {
					t.Fatal("missing correction", w.menu)
				}
				return
			}
			s := composerScreen(t, 40, 14)
			w.paint(s)
			if w.menu != "Used by dashboards" || !strings.Contains(screenText(s), "No dashboards found") || strings.Contains(screenText(s), "Enter Diagnose") {
				t.Fatal(w.menu, screenText(s))
			}
			keyboard(w, tcell.KeyEscape)
			if w.draft.text() != tc.text {
				t.Fatal("lost draft")
			}
		})
	}
}
