package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestPackReadyGuards(t *testing.T) {
	for _, mode := range []string{"duplicate link", "single template"} {
		t.Run(mode, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.attachment = "private notes"
			design := func(title, link string) mod.Manifest {
				t.Helper()
				m, err := mod.Dashboard(title, []mod.Component{
					{Kind: "text", Value: "private static content"},
					{Kind: "navigate", Value: link},
				})
				if err != nil {
					t.Fatal(err)
				}
				return m
			}
			pack := []mod.Manifest{design("Release beta", "agents.status")}
			choice := 0
			if mode == "duplicate link" {
				// The conflicting template is outside the filtered list.
				pack = []mod.Manifest{design("Overview", "agents.status"), design("Release alpha", "layouts.saved"), pack[0]}
				choice = 1
			}
			w.openTemplatePack(pack)
			typeText(w, "Release")
			if choice != 0 {
				keyboard(w, tcell.KeyDown)
			}
			selected := func() {
				t.Helper()
				rows := w.options()
				if w.menu != templatePackMenu || w.query.text() != "Release" || w.choice != choice || len(rows) != choice+1 || rows[choice].label != "Release beta" {
					t.Fatal("lost filtered selection", w.menu, w.query.text(), w.choice)
				}
			}
			selected()
			keyboard(w, tcell.KeyTab)
			screen := composerScreen(t, 100, 30)
			check := func() {
				t.Helper()
				w.paint(screen)
				text := screenText(screen)
				if w.menu != templateDetailMenu || !strings.Contains(text, "Release beta") || strings.Contains(text, "private") || strings.Contains(text, "Ctrl+T") || strings.Contains(text, "^T") {
					t.Fatal("unavailable action or private details shown", text)
				}
				if mode == "duplicate link" && !strings.Contains(text, "Duplicate link") {
					t.Error("missing reason for unavailable tab composition", text)
				}
			}
			check()
			keyboard(w, tcell.KeyCtrlT)
			check()
			keyboard(w, tcell.KeyEscape)
			selected()
			files, err := os.ReadDir(w.prefs.ModDirectory)
			b := &w.mods.builder
			if err != nil || len(files) != 0 || len(w.mods.entries) != 0 || b.history.Revision() != 0 || w.draft.text() != "private draft" || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
				t.Fatal("unavailable action changed draft or dispatched work", err, w.notice)
			}
		})
	}
}
