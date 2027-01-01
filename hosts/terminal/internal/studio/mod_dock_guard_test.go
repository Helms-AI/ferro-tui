package studio

import (
	"os"
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestModDockGuards(t *testing.T) {
	const request = "Move Chat to the right of dashboard Desk"
	for _, mode := range []string{"file changed", "duplicate", "disabled", "absent"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "metric", Binding: "run.test"}})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "desk", "Desk"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			scriptedChat(t, w, "unexpected dispatch", false)
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
			if err != nil || len(entries) != 1 || !entries[0].Supports("codex") {
				t.Fatal("expected bound dashboard", err)
			}
			entries[0].Disabled = mode == "disabled"
			w.receiveMods(modEvent{done: true, entries: entries, providers: w.agents})
			w.layout = node{Split: "row", Ratio: 52, A: &node{Pane: "chat"}, B: &node{Pane: "mod", Mod: e.ID}}
			w.focus = 0
			switch mode {
			case "duplicate":
				w.layout.B = &node{Split: "column", Ratio: 50, A: &node{Pane: "mod", Mod: e.ID}, B: &node{Pane: "mod", Mod: e.ID}}
			case "absent":
				w.layout.B = &node{Pane: "tools"}
			}
			w.paint(composerScreen(t, 160, 52))
			if len(w.frame.panes) != len(w.layout.leaves()) {
				t.Fatal("expected all panes visible")
			}
			before := w.layout.dockingTree()
			w.draft.set(request)
			w.attachment = "private notes"
			w.notice = ""
			if !w.localDashboardRequest(request) {
				t.Error("dashboard dock request could escape local routing")
			}
			keyboard(w, tcell.KeyEnter)
			if mode == "file changed" {
				if d := w.pointer.dock; d == nil || d.to != 1 || d.side != "right" || d.blocked != "" || !reflect.DeepEqual(before, w.layout) {
					t.Fatal("expected preview against standalone Desk", w.notice)
				}
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
				keyboard(w, tcell.KeyEnter)
			}
			if w.busy != "" || len(w.history) != 0 || len(w.chat.queue) != 0 || w.confirm != nil || w.menu != "" || w.attachment != "private notes" || w.draft.text() != request {
				t.Fatal("invalid target dispatched work or changed Chat", w.notice)
			}
			if w.pointer.dock != nil || w.lastChatMove != nil || w.notice == "" || w.focus != 0 || !reflect.DeepEqual(before, w.layout) {
				t.Fatal("unsafe dashboard move offered or applied", w.notice)
			}
		})
	}
}
