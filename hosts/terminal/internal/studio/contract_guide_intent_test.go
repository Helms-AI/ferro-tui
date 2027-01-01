package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestContractGuideChatRoutes(t *testing.T) {
	for _, request := range []string{"/mod contracts", "What can I build with Mods?"} {
		t.Run(request, func(t *testing.T) {
			w := newPointerTest(t, "Chat").workspace
			w.agents = nil
			w.attachment = "private notes"
			w.draft.set(request)
			if !w.localDashboardRequest(request) || w.menu != "" || w.draft.text() != request {
				t.Error("expected a local request without side effects")
			}
			w.submit()
			if w.menu != "Mod contracts" || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || w.mods.builder.request.Prompt != "" {
				t.Fatal("expected local guide", w.menu, w.notice)
			}
		})
	}
}

func TestContractGuideCommandCompletion(t *testing.T) {
	w := newPointerTest(t, "Chat").workspace
	typeText(w, "/mod contr")
	keyboard(w, tcell.KeyTab)
	if strings.TrimSpace(w.draft.text()) != "/mod contracts" {
		t.Fatal("missing contracts completion", w.draft.text())
	}
}

func TestContractGuideInstalledAlias(t *testing.T) {
	for _, field := range []string{"id", "name"} {
		t.Run(field, func(t *testing.T) {
			m := previewExample()
			if field == "id" {
				m.ID = "contracts"
			} else {
				m.Name = "Contracts"
			}
			w, _ := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.draft.set("/mod contracts")
			w.submit()
			if w.menu != "" || w.active().Mod != m.ID || w.draft.text() != "" {
				t.Fatal("installed Mod lost precedence", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyF2)
			w.draft.set("What can I build with Mods?")
			w.submit()
			if w.menu != "Mod contracts" || w.busy != "" {
				t.Fatal("natural language fallback unavailable", w.menu, w.notice)
			}
		})
	}
}

func TestContractGuideFollowupProtection(t *testing.T) {
	for _, request := range []string{"/mod contracts", "What can I build with Mods?"} {
		t.Run(request, func(t *testing.T) {
			w := queueTwo(t)
			keyboard(w, tcell.KeyCtrlY)
			finishChat(t, w, false)
			w.draft.set(request)
			keyboard(w, tcell.KeyEnter)
			if w.chat.editing == nil || w.draft.text() != request || w.menu != "" || len(w.history) != 2 || w.busy != "" {
				t.Fatal("local request sent or consumed by follow-up editor", w.notice)
			}
			keyboard(w, tcell.KeyEscape)
			if len(w.chat.queue) != 2 || w.chat.queue[0].text != "First" {
				t.Fatal("original queue lost")
			}
		})
	}
}
