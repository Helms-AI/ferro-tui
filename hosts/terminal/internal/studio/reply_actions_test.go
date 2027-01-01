package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestReplyDesignCommands(t *testing.T) {
	for _, tc := range []struct{ body, label, title string }{
		{"Service | Owner\n--- | ---\nAPI | Core", "Make reply table searchable", "Chat table"},
		{"- [ ] Review API", "Create board from checklist", "Project board"},
	} {
		t.Run(tc.title, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.draft.set("")
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.history = []turn{{who: "You", body: "private prompt"}, {who: "Codex", body: tc.body}}
			w.attachment = "private notes"
			keyboard(w, tcell.KeyCtrlP)
			typeText(w, tc.label)
			rows := w.options()
			if len(rows) != 1 || rows[0].label != tc.label || strings.Contains(rows[0].detail, "API") {
				t.Fatal("missing local action", w.menu, rows)
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != builderMenu || w.mods.builder.preview.entry.Title != tc.title || w.confirm != nil || w.attachment != "private notes" || w.mods.builder.request.Prompt != "" {
				t.Fatal(w.menu, w.notice)
			}
		})
	}
}
