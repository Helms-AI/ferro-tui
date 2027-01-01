package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestShortcutGuideGuards(t *testing.T) {
	for _, mode := range []string{"stage clear", "changed target"} {
		t.Run(mode, func(t *testing.T) {
			daily, err := mod.TextWorkflow("Daily", []string{"Owner"})
			if err != nil {
				t.Fatal(err)
			}
			daily.ID, daily.Name, daily.OpenKey = "daily", "Daily", "3"
			w, e := withMod(t, daily, nil)
			t.Cleanup(w.mods.stop)
			w.layout, w.focus = node{Pane: "chat"}, 0
			scriptedChat(t, w, "unexpected dispatch", false)
			other := daily
			other.ID, other.Name, other.Title, other.OpenKey = "weekly", "Weekly", "Weekly", "2"
			if err := w.modCatalog().Create(t.TempDir(), other); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
			if err != nil || len(entries) != 2 {
				t.Fatal("expected two workflows", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: w.agents})
			weekly := w.modNamed("weekly")
			if weekly == nil || !weekly.Current() || !e.Current() {
				t.Fatal("invalid fixture")
			}
			const request = "Show Mod shortcuts"
			w.draft.set(request)
			w.attachment = "private notes"
			keyboard(w, tcell.KeyEnter)
			if !w.localDashboardRequest(request) || w.menu == "" || w.busy != "" || len(w.history) != 0 {
				t.Fatal("expected local shortcut guide", w.menu, w.notice)
			}
			typeText(w, "Daily")
			if rows := w.options(); len(rows) != 1 || !strings.Contains(rows[0].label+" "+rows[0].detail, "Daily") {
				t.Fatal("search must isolate Daily", w.menu)
			}
			keyboard(w, tcell.KeyEnter)
			rows := w.options()
			if w.menu == "" || len(rows) < 2 || w.choice != 0 || !strings.Contains(rows[0].label, "Clear") {
				t.Fatal("expected Clear first in slot chooser", w.menu, w.notice)
			}
			for _, row := range rows {
				if strings.Contains(row.label+" "+row.detail, "Alt+2") {
					t.Fatal("chooser offered Weekly's slot")
				}
			}
			expected, draft := e.Source, w.draft.text()
			if mode == "changed target" {
				expected += " "
				if err := os.WriteFile(e.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			}
			w.notice = ""
			keyboard(w, tcell.KeyEnter)
			if mode == "changed target" {
				if w.draft.text() != draft || w.notice == "" {
					t.Fatal("stale target staged a change or lacked feedback", w.notice)
				}
			} else if w.menu != "" || w.draft.text() != "Clear shortcut for workflow daily" {
				t.Fatal("expected editable clear request by ID", w.menu, w.draft.text())
			}
			if string(mustRead(t, e.Path)) != expected || !weekly.Current() || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.chat.queue) != 0 || w.attachment != "private notes" || len(w.runs.latest) != 0 || w.parallel.busy() {
				t.Fatal("guide changed a registration or dispatched work", w.notice)
			}
		})
	}
}
