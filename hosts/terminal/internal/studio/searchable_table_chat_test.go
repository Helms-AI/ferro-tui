package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestSearchableTableFromChat(t *testing.T) {
	const request = "Build a searchable table called Services\n| Name | Owner |\n| --- | --- |\n| API | @core |"
	for _, mode := range []string{"build", "malformed", "busy"} {
		t.Run(mode, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.attachment = "private"
			text := request
			if mode == "malformed" {
				text += "\n| unexpected |"
			}
			if mode == "busy" {
				w.busy = "testing"
			}
			w.draft.set(text)
			w.submit()
			if !w.localDashboardRequest(text) || w.confirm != nil || w.mods.builder.request.Prompt != "" || w.attachment != "private" {
				t.Fatal("table data left local flow")
			}
			if mode != "build" {
				if w.menu == builderMenu || w.draft.text() != text || w.notice == "" {
					t.Fatal(w.menu, w.notice)
				}
				return
			}
			b := &w.mods.builder
			if w.menu != builderMenu || b.preview.entry.Title != "Services" || w.draft.text() != "" {
				t.Fatal(w.menu, w.notice)
			}
			tables, err := b.preview.entry.Manifest.DashboardTables()
			if err != nil || len(tables) != 1 || tables[0].Rows[0][1] != "@core" {
				t.Fatal(tables, err)
			}
			if b.focus {
				keyboard(w, tcell.KeyTab)
			}
			add := strings.Replace(request, "Build a searchable table called Services", "Add a searchable table called Clients", 1)
			w.pasting = true
			for i, line := range strings.Split(add, "\n") {
				if i > 0 {
					keyboard(w, tcell.KeyEnter)
				}
				typeText(w, line)
			}
			w.pasting = false
			if b.instruction.text() != add {
				t.Fatal("lost pasted table line boundaries")
			}
			keyboard(w, tcell.KeyEnter)
			tables, err = b.preview.entry.Manifest.DashboardTables()
			if err != nil || len(tables) != 2 || b.request.Prompt != "" || w.confirm != nil {
				t.Fatal(tables, err, w.notice)
			}
			keyboard(w, tcell.KeyCtrlZ)
			tables, _ = b.preview.entry.Manifest.DashboardTables()
			if len(tables) != 1 {
				t.Fatal("not atomic")
			}
			keyboard(w, tcell.KeyCtrlS)
			if w.confirm != nil || w.menu != wizardMenu || !w.mods.wizard.fromBuilder || w.modNamed("services") != nil {
				t.Fatal("expected host save review")
			}
		})
	}
}
