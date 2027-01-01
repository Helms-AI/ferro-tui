package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestReplyActionsGuard(t *testing.T) {
	for _, tc := range []struct{ label, body string }{
		{"Make reply table searchable", "| Service | Team |\n| --- | --- |\n| API | Core |"},
		{"Create board from checklist", "- [ ] Review API\n- [x] Test retries"},
	} {
		for _, mode := range []string{"draft", "missing", "busy", "side", "incomplete", "pending", "stale reply", "stale draft"} {
			t.Run(tc.label+"/"+mode, func(t *testing.T) {
				w, _ := templatePreviewFixture(t)
				w.draft.set("")
				w.layout, w.focus = node{Pane: "chat"}, 0
				w.attachment = "private attachment"
				w.history = []turn{{who: "You", body: "private prompt"}, {who: "Codex", body: tc.body}}
				switch mode {
				case "draft":
					w.draft.set("unsent")
				case "missing":
					w.history = nil
				case "busy":
					w.busy = "testing"
				case "side":
					w.history[1].report = &requestReport{state: requestComplete, side: true}
				case "incomplete":
					w.history = append(w.history, turn{who: "You", body: "new request"}, turn{who: "Codex", body: tc.body, incomplete: true})
				case "pending":
					w.history = append(w.history, turn{who: "You", body: "unanswered"})
				}
				keyboard(w, tcell.KeyCtrlP)
				if w.menu != "Commands" {
					t.Fatal("missing palette", w.menu)
				}
				var choose func()
				for _, row := range w.options() {
					if row.label == tc.label {
						choose = row.choose
						break
					}
				}
				switch mode {
				case "stale reply":
					w.history[1].body = "Updated result\n\n" + tc.body
				case "stale draft":
					w.draft.set("new unsent message")
				default:
					if choose != nil {
						t.Fatal("offered an unavailable action")
					}
					return
				}
				if choose == nil {
					t.Fatal("missing action for a completed reply")
				}
				draft := w.draft.text()
				choose()
				if w.menu == builderMenu || w.mods.builder.history.Revision() != 0 || w.draft.text() != draft || w.attachment != "private attachment" || w.confirm != nil || w.busy != "" || w.mods.builder.request.Prompt != "" {
					t.Fatal("stale action consumed input or started a preview", w.menu, w.notice)
				}
			})
		}
	}
}
