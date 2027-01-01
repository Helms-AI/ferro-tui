package studio

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestVersionedPackFromChat(t *testing.T) {
	for _, version := range []int{1, 2} {
		t.Run(fmt.Sprintf("v%d", version), func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			scriptedChat(t, w, "unexpected provider dispatch", false)
			w.draft.set("")
			w.attachment = "private attachment"
			w.ready["test"] = true
			const file = "Team views.json"
			const request = "Open dashboard templates from " + file
			const secret = "private project note"
			path := filepath.Join(w.dir, file)
			source := fmt.Sprintf(`{"pack_version":%d,"dashboard_schema":2,"templates":[{"title":"Release","view":[{"kind":"text","value":"%s"},{"kind":"button","action":"test"}]}]}`, version, secret)
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			b := &w.mods.builder
			assertLocal := func() {
				t.Helper()
				if w.draft.text() != request || w.attachment != "private attachment" || strings.Contains(w.notice, secret) {
					t.Fatal("pack import changed private context or disclosed the source")
				}
				if len(w.history) != 0 || len(w.chat.queue) != 0 || b.request.Prompt != "" || b.replies != nil {
					t.Fatal("pack import staged a provider request")
				}
				if w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 || len(w.mods.entries) != 0 || w.mods.events != nil {
					t.Fatal("pack import attempted registration or execution")
				}
				if string(mustRead(t, path)) != source {
					t.Fatal("import changed the pack")
				}
				for _, dir := range []string{w.prefs.ModDirectory, w.config} {
					files, err := os.ReadDir(dir)
					if err != nil || len(files) != 0 {
						t.Fatal("import wrote to the Mods or configuration folder", err)
					}
				}
			}
			typeText(w, request)
			keyboard(w, tcell.KeyEnter)
			if w.menu != templateFileField || w.query.text() != file || len(w.mods.pack) != 0 || b.history.Revision() != 0 {
				t.Fatal("expected editable local path before opening", w.menu)
			}
			assertLocal()
			keyboard(w, tcell.KeyEnter)
			assertLocal()
			if version != 1 {
				if w.menu != templateFileField || w.query.text() != file || w.input == nil || len(w.mods.pack) != 0 || b.history.Revision() != 0 || !strings.Contains(w.notice, "pack_version 1") || !strings.Contains(w.notice, "dashboard_schema 2") {
					t.Fatal("unsupported pack must leave a correctable path and explain supported versions")
				}
				keyboard(w, tcell.KeyEscape)
				assertLocal()
				return
			}
			if rows := w.options(); w.menu != templatePackMenu || len(rows) != 1 || rows[0].label != "Release" || strings.Contains(rows[0].detail, secret) || b.history.Revision() != 0 {
				t.Fatal("expected private pack picker before preview", w.menu)
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != builderMenu || !b.focus || b.original != nil || b.history.Revision() != 1 || b.preview.entry.Title != "Release" || len(b.preview.entry.View) != 2 || b.preview.entry.View[0].Value != secret {
				t.Fatal("expected independent local preview")
			}
			screen := composerScreen(t, 80, 24)
			w.paint(screen)
			keyboard(w, tcell.KeyEnter)
			assertLocal()
			if w.menu != builderMenu || b.history.Revision() != 1 {
				t.Fatal("preview button must remain inert")
			}
		})
	}
}
