package studio

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestChatRepairCurrentProvider(t *testing.T) {
	for _, scenario := range []string{"cancel", "provider change", "changed during confirmation", "approve"} {
		t.Run(scenario, func(t *testing.T) {
			bin := t.TempDir()
			t.Setenv("PATH", bin)
			for _, id := range []string{"codex", "claude"} {
				if err := os.WriteFile(filepath.Join(bin, id), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
					t.Fatal(err)
				}
			}
			p := newPointerTest(t, "Chat")
			w := p.workspace
			t.Cleanup(w.mods.stop)
			w.prefs.Agent = "claude"
			m := modWizard{name: "Greeting", menu: "Utilities"}.manifest()
			if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
				t.Fatal(err)
			}
			scan := func() {
				t.Helper()
				w.beginModScan("", true)
				finishModScan(t, w)
				keyboard(w, tcell.KeyEscape)
			}
			scan()
			e := w.modNamed(m.ID)
			if e == nil || !e.Supports("codex") || !e.Supports("claude") {
				t.Fatal("missing test bindings", w.notice)
			}
			var codex, claude string
			for _, b := range e.Bindings {
				switch b.Provider {
				case "codex":
					codex = b.Path
				case "claude":
					claude = b.Path
				}
			}
			source := mustRead(t, e.Path)
			other := mustRead(t, codex)
			original := mustRead(t, claude)
			modified := []byte(`{"custom":"local edit"}`)
			if err := os.WriteFile(claude, modified, 0600); err != nil {
				t.Fatal(err)
			}
			scan()
			if w.provider().ID != "claude" || w.modNamed(m.ID).Supports("claude") || !w.modNamed(m.ID).Supports("codex") {
				t.Fatal("expected only Claude binding to be paused")
			}
			const request = "Repair Mod Greeting"
			w.attachText("context", "private notes")
			typeText(w, request)
			keyboard(w, tcell.KeyEnter)
			if w.busy != "" {
				finishChat(t, w, false)
				t.Fatal("repair request sent to provider")
			}
			if w.confirm == nil || !strings.Contains(w.question, "Claude Code") || !strings.Contains(w.question, claude) || strings.Contains(w.question, codex) || !bytes.Equal(mustRead(t, claude), modified) {
				t.Fatal("expected explicit review of only the modified Claude binding", w.question, w.notice)
			}
			want := modified
			switch scenario {
			case "cancel":
				typeText(w, "n")
			case "provider change":
				w.prefs.Agent = "codex"
				typeText(w, "y")
			case "changed during confirmation":
				want = []byte(`{"custom":"later edit"}`)
				if err := os.WriteFile(claude, want, 0600); err != nil {
					t.Fatal(err)
				}
				typeText(w, "y")
				if w.notice == "" {
					t.Fatal("missing stale repair notice")
				}
			case "approve":
				want = original
				typeText(w, "y")
				finishModScan(t, w)
				if !w.modNamed(m.ID).Supports("claude") {
					t.Fatal("repair did not restore Claude", w.notice)
				}
			}
			if w.confirm != nil || !bytes.Equal(mustRead(t, claude), want) || !bytes.Equal(mustRead(t, e.Path), source) || !bytes.Equal(mustRead(t, codex), other) {
				t.Fatal("unexpected file or confirmation state", w.notice)
			}
			if scenario == "cancel" && w.draft.text() != request {
				t.Fatal("cancel lost repair request")
			}
			if w.attachment != "private notes" || len(w.history) != 0 || w.busy != "" || w.modNamed(m.ID).ChatEnabled {
				t.Fatal("repair affected Chat or permissions")
			}
		})
	}
}
