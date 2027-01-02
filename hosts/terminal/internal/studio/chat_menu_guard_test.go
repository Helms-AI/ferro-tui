package studio

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestChatMenuWorkflowGuards(t *testing.T) {
	const request = "Move workflow Daily to the Engineering menu"
	for _, mode := range []string{"approved", "external change"} {
		t.Run(mode, func(t *testing.T) {
			daily, err := mod.TextWorkflow("Daily", []string{"Owner", "Notes"})
			if err != nil {
				t.Fatal(err)
			}
			daily.ID, daily.Name, daily.Menu, daily.OpenKey, daily.Before = "daily", "Daily", "Tools", "3", "Build"
			w, e := withMod(t, daily, nil)
			t.Cleanup(w.mods.stop)
			w.layout, w.focus = node{Pane: "chat"}, 0
			scriptedChat(t, w, "unexpected dispatch", false)
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
			if err != nil || len(entries) != 1 || !entries[0].Supports("codex") {
				t.Fatal("invalid workflow registration", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: w.agents})
			w.attachment = "private notes"
			w.draft.set(request)
			local := func() {
				t.Helper()
				if w.active().Pane != "chat" || w.busy != "" || w.parallel.busy() || len(w.history) != 0 || len(w.chat.queue) != 0 || w.attachment != "private notes" || len(w.runs.latest) != 0 || w.mods.builder.request.Prompt != "" || w.mods.builder.replies != nil {
					t.Fatal("menu request dispatched work or changed Chat", w.notice)
				}
			}
			if !w.localDashboardRequest(request) {
				t.Error("menu move could escape local routing")
			}
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || !strings.Contains(w.question, "Daily") || !strings.Contains(w.question, "Engineering") || strings.Contains(w.question, w.attachment) || !e.Current() {
				t.Fatal("expected menu review before writing", w.notice)
			}
			local()
			switch mode {
			case "approved":
				typeText(w, "y")
				finishRevisionScan(t, w)
				want := daily
				want.Menu, want.Before = "Engineering", ""
				got := w.modNamed(daily.ID)
				if got == nil || !got.Current() || got.Path != e.Path || !reflect.DeepEqual(got.Manifest, want) {
					t.Fatal("expected only menu and previous placement to change", w.notice)
				}
			case "external change":
				daily.Title = "External revision"
				daily.OpenKey = "7"
				raw, err := json.Marshal(daily)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(e.Path, raw, 0600); err != nil {
					t.Fatal(err)
				}
				typeText(w, "y")
				if string(mustRead(t, e.Path)) != string(raw) {
					t.Fatal("stale confirmation replaced external changes")
				}
			}
			if w.confirm != nil {
				t.Fatal("menu confirmation still active", w.notice)
			}
			local()
		})
	}
}
