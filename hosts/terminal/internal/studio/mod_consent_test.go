package studio

import (
	"github.com/gdamore/tcell/v2"
	"os"
	"strings"
	"testing"
)

func TestLocalChatConsent(t *testing.T) {
	for _, mode := range []string{"grant and revoke", "cancel", "stale", "draft", "disabled", "busy", "duplicate", "malformed"} {
		t.Run(mode, func(t *testing.T) {
			w, e := workflowLookupFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			request := "Grant Chat access to Mod Weekly Review"
			blocked := true
			switch mode {
			case "disabled":
				w.mods.entries[0].Disabled = true
			case "busy":
				w.busy = "pending"
			case "duplicate":
				w.mods.entries = append(w.mods.entries, e)
			case "malformed":
				request += " and publish"
			default:
				blocked = false
			}
			w.draft.set(request)
			w.submit()
			if !w.localDashboardRequest(request) || len(w.history) != 0 || w.attachment != "private notes" || w.modNamed(e.ID).ChatEnabled {
				t.Fatal("request not isolated", w.notice)
			}
			if blocked {
				if w.confirm != nil || w.draft.text() != request {
					t.Fatal("unexpected approval", w.notice)
				}
				return
			}
			if w.confirm == nil || !strings.Contains(w.question, "across projects") || !strings.Contains(w.question, "providers") || strings.Contains(w.question, "private") || strings.Contains(w.question, e.Path) {
				t.Fatal(w.question)
			}
			if mode == "cancel" {
				typeText(w, "n")
				if w.draft.text() != request || w.modNamed(e.ID).ChatEnabled {
					t.Fatal("cancel lost state")
				}
				return
			}
			if mode == "stale" {
				if err := os.WriteFile(e.Path, []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "draft" {
				w.draft.set("newer")
			}
			typeText(w, "y")
			finishModScan(t, w)
			if mode == "stale" {
				if w.modNamed(e.ID).ChatEnabled || w.draft.text() != request {
					t.Fatal("stale grant")
				}
				return
			}
			if !w.modNamed(e.ID).ChatEnabled {
				t.Fatal(w.notice)
			}
			if mode == "draft" {
				if w.draft.text() != "newer" {
					t.Fatal("draft overwritten")
				}
				return
			}
			if w.menu != "" {
				keyboard(w, tcell.KeyEscape)
			}
			w.draft.set("Revoke Chat access for Mod brief")
			w.submit()
			if w.confirm == nil || !strings.Contains(w.question, "Revoke") || !w.modNamed(e.ID).ChatEnabled {
				t.Fatal(w.notice, w.question)
			}
			typeText(w, "y")
			finishModScan(t, w)
			if w.modNamed(e.ID).ChatEnabled || w.modNamed(e.ID).Disabled || w.draft.text() != "" || len(w.history) > 0 || w.attachment != "private notes" {
				t.Fatal("revocation affected registration", w.notice)
			}
		})
	}
}
