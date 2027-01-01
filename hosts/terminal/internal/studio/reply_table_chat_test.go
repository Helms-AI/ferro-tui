package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestReplyTableChat(t *testing.T) {
	for _, mode := range []string{"preview", "windows", "side", "failed", "unfinished", "missing", "newer", "malformed", "busy"} {
		t.Run(mode, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			const table = "| Service | Team |\n| --- | --- |\n| API | Core |"
			const request = "Turn this table into a searchable Mod called Services"
			w.history = []turn{{who: "You", body: "private prompt"}, {who: "Codex", body: "private intro\n\n" + table + "\n\nprivate notes"}}
			switch mode {
			case "windows":
				w.history[1].body = strings.ReplaceAll(w.history[1].body, "\n", "\r\n")
			case "side":
				w.history[1].report = &requestReport{state: requestComplete, side: true}
			case "failed":
				w.history[1].report = &requestReport{state: requestFailed}
			case "unfinished":
				w.history[1].incomplete = true
			case "missing":
				w.history = nil
			case "newer":
				w.history = append(w.history, turn{who: "You", body: "next"}, turn{who: "Codex", body: "No table."})
			case "malformed":
				w.history[1].body = table + " | extra |"
			case "busy":
				w.busy = "testing"
			}
			w.draft.set(request)
			w.attachment = "private attachment"
			w.submit()
			if !w.localDashboardRequest(request) || w.confirm != nil || w.attachment != "private attachment" || w.mods.builder.request.Prompt != "" {
				t.Fatal("not isolated")
			}
			if mode != "preview" && mode != "windows" {
				if w.draft.text() != request || w.menu != "" || w.notice == "" {
					t.Fatal("failed guard", mode, w.menu, w.notice)
				}
				return
			}
			b := w.mods.builder.preview.entry
			if w.menu != builderMenu || w.draft.text() != "" || b.Title != "Services" {
				t.Fatal(w.menu, w.notice)
			}
			tables, err := b.Manifest.DashboardTables()
			if err != nil || len(tables) != 1 || len(tables[0].Rows) != 1 || tables[0].Rows[0][1] != "Core" {
				t.Fatal("extra data", err)
			}
			keyboard(w, tcell.KeyCtrlS)
			if w.menu != wizardMenu || w.modNamed("services") != nil {
				t.Fatal("expected save review")
			}
		})
	}
}
