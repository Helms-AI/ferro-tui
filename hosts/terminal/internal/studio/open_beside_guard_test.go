package studio

import (
	"os"
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestOpenBesideGuards(t *testing.T) {
	const request = "Open dashboard Desk to the right of Chat"
	for _, mode := range []string{"changed before placement", "already visible", "unsupported provider", "missing"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "metric", Binding: "run.test"}})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "desk", "Desk"
			if mode == "missing" {
				m.ID, m.Name, m.Title = "other", "Other", "Other"
			}
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			scriptedChat(t, w, "unexpected dispatch", false)
			binding := "codex"
			if mode == "unsupported provider" {
				binding = "claude"
			}
			entries, err := w.modCatalog().Scan(t.Context(), []string{binding}, nil)
			if err != nil || len(entries) != 1 || !entries[0].Supports(binding) || entries[0].Supports("codex") != (binding == "codex") {
				t.Fatal("unexpected provider fixture", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: w.agents})
			w.layout = node{Split: "row", Ratio: 62, A: &node{Pane: "chat"}, B: &node{Pane: "tools"}}
			if mode == "already visible" {
				w.layout.B = &node{Pane: "mod", Mod: e.ID}
			}
			w.focus = 0
			w.paint(composerScreen(t, 200, 54))
			if len(w.frame.panes) != 2 {
				t.Fatal("expected two visible panes")
			}
			before := w.layout.dockingTree()
			w.draft.set(request)
			w.attachment = "private notes"
			w.notice = ""
			if !w.localDashboardRequest(request) {
				t.Error("explicit dashboard placement could escape local routing")
			}
			keyboard(w, tcell.KeyEnter)
			if mode == "changed before placement" {
				if d := w.pointer.dock; d == nil || d.blocked != "" || !reflect.DeepEqual(w.layout, before) || w.draft.text() != request {
					t.Fatal("expected uncommitted Desk preview", w.notice)
				}
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
				keyboard(w, tcell.KeyEnter)
			}
			if w.busy != "" || len(w.history) != 0 || len(w.chat.queue) != 0 || w.confirm != nil || w.menu != "" || w.attachment != "private notes" || w.draft.text() != request {
				t.Fatal("placement dispatched work or changed Chat", w.notice)
			}
			if w.pointer.dock != nil || w.lastChatMove != nil || w.notice == "" || w.focus != 0 || !reflect.DeepEqual(w.layout, before) {
				t.Fatal("unavailable dashboard offered or placed", w.notice)
			}
		})
	}
}
