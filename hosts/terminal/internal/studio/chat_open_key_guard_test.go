package studio

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestChatOpenKeyGuards(t *testing.T) {
	for _, mode := range []string{"conflict", "changed before clear"} {
		t.Run(mode, func(t *testing.T) {
			daily, err := mod.TextWorkflow("Daily", []string{"Owner", "Notes"})
			if err != nil {
				t.Fatal(err)
			}
			daily.ID, daily.Name, daily.OpenKey = "daily", "Daily", "4"
			w, e := withMod(t, daily, nil)
			t.Cleanup(w.mods.stop)
			w.layout, w.focus = node{Pane: "chat"}, 0
			scriptedChat(t, w, "unexpected dispatch", false)
			other := daily
			other.ID, other.Name, other.Title, other.OpenKey = "weekly", "Weekly", "Weekly", "3"
			if err := w.modCatalog().Create(t.TempDir(), other); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
			if err != nil || len(entries) != 2 {
				t.Fatal("expected two registered workflows", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: w.agents})
			weekly := w.modNamed("weekly")
			if weekly == nil || !weekly.Current() || !e.Current() {
				t.Fatal("invalid fixture")
			}
			request := "Set shortcut Alt+3 for workflow Daily"
			if mode == "changed before clear" {
				request = "Clear shortcut for workflow Daily"
			}
			w.draft.set(request)
			w.attachment = "private notes"
			w.notice = ""
			if !w.localDashboardRequest(request) {
				t.Error("shortcut request could escape local routing")
			}
			keyboard(w, tcell.KeyEnter)
			expected := e.Source
			if string(mustRead(t, e.Path)) != expected {
				t.Fatal("changed shortcut before approval")
			}
			if mode == "conflict" {
				if w.confirm != nil || w.notice == "" || w.draft.text() != request {
					t.Fatal("conflicting shortcut should preserve draft without approval", w.notice)
				}
			} else {
				if w.confirm == nil {
					t.Fatal("missing clear shortcut review", w.notice)
				}
				daily.Title = "External revision"
				daily.OpenKey = "7"
				raw, err := json.Marshal(daily)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(e.Path, raw, 0600); err != nil {
					t.Fatal(err)
				}
				expected = string(raw)
				typeText(w, "y")
			}
			if string(mustRead(t, e.Path)) != expected || string(mustRead(t, weekly.Path)) != weekly.Source {
				t.Fatal("shortcut request overwrote a registration")
			}
			if w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.chat.queue) != 0 || w.attachment != "private notes" || len(w.runs.latest) != 0 || w.parallel.busy() {
				t.Fatal("shortcut request dispatched work or changed Chat", w.notice)
			}
		})
	}
}
