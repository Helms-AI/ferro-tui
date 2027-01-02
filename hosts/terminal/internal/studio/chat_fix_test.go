package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestChatFixManifest(t *testing.T) {
	for _, scenario := range []string{"save", "concurrent", "healthy", "unknown"} {
		t.Run(scenario, func(t *testing.T) {
			t.Setenv("PATH", t.TempDir())
			w := newPointerTest(t, "Chat").workspace
			t.Cleanup(w.mods.stop)
			m := modWizard{name: "Greeting", menu: "Utilities"}.manifest()
			if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
				t.Fatal(err)
			}
			scan := func() {
				w.beginModScan("", true)
				finishModScan(t, w)
				keyboard(w, tcell.KeyEscape)
			}
			scan()
			e := *w.modNamed(m.ID)
			write := func(s string) {
				if err := os.WriteFile(e.Path, []byte(s), 0600); err != nil {
					t.Fatal(err)
				}
			}
			broken := " \n?" + e.Source
			if scenario != "healthy" {
				write(broken)
				scan()
			}
			request := "Fix Mod Greeting"
			if scenario == "unknown" {
				request = "Fix Mod Missing"
			}
			typeText(w, request)
			keyboard(w, tcell.KeyEnter)
			if w.busy != "" {
				finishChat(t, w, false)
				t.Fatal("sent a local request")
			}
			if scenario == "healthy" || scenario == "unknown" {
				if w.mods.edit != nil || !strings.Contains(w.notice, "F9") || w.draft.text() != request {
					t.Fatal("missing local guidance", w.notice)
				}
				return
			}
			d := w.mods.edit
			if d == nil || d.issue == nil || d.issue.Line != 2 || d.buffer.pos != 2 || d.buffer.text() != broken || string(mustRead(t, e.Path)) != broken {
				t.Fatal("expected current broken source at line 2", w.notice)
			}
			keyboard(w, tcell.KeyDelete)
			if scenario == "concurrent" {
				write(e.Source)
			}
			keyboard(w, tcell.KeyCtrlS)
			if scenario == "concurrent" {
				if w.mods.edit == nil || string(mustRead(t, e.Path)) != e.Source {
					t.Fatal("lost external change or unsaved draft")
				}
				return
			}
			finishModScan(t, w)
			if w.mods.edit != nil || w.modNamed(m.ID).Problem != "" || string(mustRead(t, e.Path)) != " \n"+e.Source {
				t.Fatal("repair did not reload", w.notice)
			}
		})
	}
}
