package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestDashboardLibraryChatRoutes(t *testing.T) {
	for _, text := range []string{"Show my dashboards", "List my dashboards", "Show saved dashboards", "/mod dashboards", "  Please SHOW MY DASHBOARDS.  "} {
		t.Run(text, func(t *testing.T) {
			w, _ := offlineRevisionFixture(t, "chat")
			w.attachment = "private"
			w.draft.set(text)
			if !w.localDashboardRequest(text) || w.menu != "" || w.draft.text() != text {
				t.Error("classifier missed request or changed state")
			}
			w.submit()
			if w.menu != dashboardLibrary || w.busy != "" || w.draft.text() != text || w.attachment != "private" || len(w.history) != 0 || w.confirm != nil {
				t.Fatal("expected a local picker with preserved draft", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEscape)
			if w.menu != "" || w.draft.text() != text || w.attachment != "private" {
				t.Fatal("cancel lost the draft", w.notice)
			}
		})
	}
}

func TestDashboardLibraryRegisteredCommandWins(t *testing.T) {
	for _, field := range []string{"id", "name"} {
		m := previewExample()
		if field == "id" {
			m.ID = "dashboards"
		} else {
			m.Name = "Dashboards"
		}
		w, _ := withMod(t, m, nil)
		w.layout, w.focus = node{Pane: "chat"}, 0
		const command = "/mod dashboards"
		w.draft.set(command)
		if w.localDashboardRequest(command) {
			t.Fatal("classifier claimed registered command")
		}
		w.submit()
		if w.menu != "" || w.active().Mod != m.ID || w.draft.text() != "" {
			t.Fatal("registered Mod lost precedence", field, w.menu, w.notice)
		}
	}
}

func TestDashboardLibraryLeavesOtherChatAlone(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	for _, text := range []string{"Show my dashboards in a grid", "List my dashboards and run tests", "Where are my dashboards?", "Show saved dashboards\ninspect files", "/dashboards"} {
		if w.localDashboardRequest(text) || w.modChat(text) {
			t.Fatalf("claimed unrelated message %q", text)
		}
	}
}

func TestDashboardLibraryFollowupEdit(t *testing.T) {
	w := queueTwo(t)
	keyboard(w, tcell.KeyCtrlY)
	finishChat(t, w, false)
	const request = "Show my dashboards"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	if w.chat.editing == nil || w.draft.text() != request || w.menu != "" || len(w.history) != 2 || w.busy != "" {
		t.Fatal("picker request sent or consumed by follow-up editor", w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if len(w.chat.queue) != 2 || w.chat.queue[0].text != "First" {
		t.Fatal("original queue lost")
	}
}
