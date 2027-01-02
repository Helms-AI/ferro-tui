package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestDashboardLauncherFromChat(t *testing.T) {
	for _, mode := range []string{"create", "changed", "cancel", "empty"} {
		t.Run(mode, func(t *testing.T) {
			w, e := offlineRevisionFixture(t, "chat")
			w.attachment = "private"
			other := e.Manifest
			other.ID, other.Name = "other", "Other"
			if err := w.modCatalog().Create(t.TempDir(), other); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "empty" {
				entries = nil
			}
			w.receiveMods(modEvent{entries: entries, done: true})
			const request = "Build a dashboard launcher"
			w.draft.set(request)
			w.submit()
			if w.menu != "Choose dashboards" || !w.localDashboardRequest(request) {
				t.Fatal(w.menu, w.notice)
			}
			s := composerScreen(t, 40, 14)
			w.paint(s)
			if mode == "empty" {
				if !strings.Contains(screenText(s), "No available dashboards") {
					t.Fatal(screenText(s))
				}
				return
			}
			typeText(w, "other")
			keyboard(w, tcell.KeyTab)
			keyboard(w, tcell.KeyCtrlU)
			typeText(w, e.ID)
			keyboard(w, tcell.KeyTab)
			w.paint(s)
			if !strings.Contains(screenText(s), "2 marked") || !strings.Contains(screenText(s), "Enter Preview") {
				t.Fatal(screenText(s))
			}
			if mode == "cancel" {
				keyboard(w, tcell.KeyEscape)
				if w.draft.text() != request || w.menu != "" {
					t.Fatal("lost draft")
				}
				return
			}
			if mode == "changed" {
				if err := os.WriteFile(e.Path, []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			keyboard(w, tcell.KeyEnter)
			if w.attachment != "private" || w.busy != "" || len(w.history) != 0 || w.confirm != nil {
				t.Fatal("unexpected submission")
			}
			if mode == "changed" {
				if w.menu != "Choose dashboards" || w.draft.text() != request || !strings.Contains(w.notice, "changed") {
					t.Fatal(w.menu, w.notice)
				}
				return
			}
			v := w.mods.builder.preview.entry.View
			if w.menu != builderMenu || len(v) != 2 || v[0].Value != "dashboard:other" || v[1].Value != "dashboard:"+e.ID {
				t.Fatal(w.menu, v, w.notice)
			}
		})
	}
}
