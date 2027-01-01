package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestBrokenLinkSearch(t *testing.T) {
	for _, mode := range []string{"empty", "repair", "changed", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			w, _ := offlineRevisionFixture(t, "chat")
			if mode != "empty" {
				m, err := mod.Dashboard("Operations", []mod.Component{{Kind: "navigate", Value: "dashboard:old-gate"}})
				if err != nil {
					t.Fatal(err)
				}
				m.Name, m.ID = "Operations", "operations"
				if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
					t.Fatal(err)
				}
				entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
				if err != nil {
					t.Fatal(err)
				}
				w.receiveMods(modEvent{entries: entries, done: true})
			}
			const request = "Which dashboards have broken links?"
			w.attachment = "private"
			w.draft.set(request)
			w.submit()
			if w.menu != "Broken links" || !w.localDashboardRequest(request) || w.attachment != "private" || w.busy != "" {
				t.Fatal(w.menu, w.notice)
			}
			s := composerScreen(t, 60, 20)
			w.paint(s)
			if mode == "empty" {
				if !strings.Contains(screenText(s), "No broken links found") || strings.Contains(screenText(s), "Enter Diagnose") {
					t.Fatal(screenText(s))
				}
				return
			}
			if len(w.options()) != 1 || !strings.Contains(screenText(s), "Enter Diagnose") {
				t.Fatal(screenText(s))
			}
			typeText(w, "oper")
			if mode == "cancel" {
				keyboard(w, tcell.KeyEscape)
				if w.draft.text() != request {
					t.Fatal("lost request")
				}
				return
			}
			if mode == "changed" {
				if err := os.WriteFile(w.modNamed("operations").Path, []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			keyboard(w, tcell.KeyEnter)
			if mode == "changed" {
				if w.menu != "Broken links" || w.notice == "" {
					t.Fatal("accepted stale dashboard")
				}
				return
			}
			if w.menu != diagnosisMenu {
				t.Fatal(w.menu, w.notice)
			}
			typeText(w, "r")
			if w.menu != repairMenu {
				t.Fatal(w.menu, w.notice)
			}
		})
	}
}
