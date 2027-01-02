package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestChatRecoverDraft(t *testing.T) {
	for _, mode := range []string{"discard", "save", "stale", "healthy"} {
		t.Run(mode, func(t *testing.T) {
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
			broken := "?" + e.Source
			if mode != "healthy" {
				write(broken)
				scan()
			}
			const request = "Recover Mod Greeting"
			typeText(w, request)
			keyboard(w, tcell.KeyEnter)
			if w.busy != "" {
				finishChat(t, w, false)
				t.Fatal("sent a local request")
			}
			d := w.mods.edit
			if mode == "healthy" {
				if d != nil || w.draft.text() != request || !strings.Contains(w.notice, "F9") {
					t.Fatal(w.notice)
				}
				return
			}
			if d == nil || d.issue != nil || d.buffer.text() != e.Source || d.entry.Source != broken || string(mustRead(t, e.Path)) != broken {
				t.Fatal("expected unsaved recovery", w.notice)
			}
			screen := composerScreen(t, 40, 14)
			w.paint(screen)
			if !strings.Contains(screenText(screen), "Recovery draft") {
				t.Fatal(screenText(screen))
			}
			switch mode {
			case "discard":
				keyboard(w, tcell.KeyEscape)
				if w.confirm == nil {
					t.Fatal("no discard review")
				}
				typeText(w, "y")
				if w.mods.edit != nil || string(mustRead(t, e.Path)) != broken {
					t.Fatal("discard modified disk")
				}
			case "save":
				keyboard(w, tcell.KeyCtrlS)
				finishModScan(t, w)
				if w.mods.edit != nil || string(mustRead(t, e.Path)) != e.Source || w.modNamed(m.ID).Problem != "" {
					t.Fatal("failed to recover", w.notice)
				}
			case "stale":
				write("other")
				keyboard(w, tcell.KeyCtrlS)
				if w.mods.edit == nil || string(mustRead(t, e.Path)) != "other" {
					t.Fatal("overwrote concurrent change")
				}
			}
		})
	}
}
