package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestStatusFormHiddenReload(t *testing.T) {
	for _, kind := range []string{"removed", "disabled", "paused", "new path", "duplicate", "provider", "compatible", "reverted", "unchanged"} {
		t.Run(kind, func(t *testing.T) {
			w, entry, s := statusInputFixture(t)
			t.Cleanup(w.mods.stop)
			original := *entry
			typeText(w, "private")
			keyboard(w, tcell.KeyEnter)
			if f := w.paintedStatusForm(w.active(), entry); f == nil || f.result == "" {
				t.Fatal("missing private preview")
			}
			w.layout.divide("row", "chat")
			w.focus, w.zoom = 1, true
			w.paint(s)
			next := original
			next.Digest = "edited"
			entries := []mod.Entry{next}
			var providers []agent.Provider
			switch kind {
			case "provider":
				w.prefs.Agent = "codex"
				providers = []agent.Provider{{ID: "codex", Name: "Codex"}}
				entries[0] = original
			case "removed":
				entries = nil
			case "disabled":
				entries[0].Disabled = true
			case "paused":
				entries[0].Problem = "paused"
			case "new path":
				entries[0].Path = "another"
			case "duplicate":
				entries = append(entries, original)
			case "unchanged":
				entries[0] = original
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: providers})
			if kind != "compatible" {
				w.receiveMods(modEvent{done: true, entries: []mod.Entry{original}})
			}
			w.focus = 0
			n := w.active()
			e := w.boundForm(n)
			if e == nil {
				t.Fatal("form did not return")
			}
			if kind != "unchanged" && w.paintedStatusForm(n, e) != nil {
				t.Error("stale input target before repaint")
			}
			w.paint(s)
			f := w.paintedStatusForm(n, e)
			if f == nil {
				t.Fatal("missing repaint")
			}
			switch kind {
			case "compatible", "reverted":
				if f.fields["who"].text() != "private" || f.result != "" || !f.reselect {
					t.Fatal("expected compatible input with a fresh preview")
				}
			case "unchanged":
				if f.fields["who"].text() != "private" || f.result == "" || f.reselect {
					t.Fatal("unchanged catalog discarded the preview")
				}
			default:
				if f.fields["who"].text() != "" || f.result != "" {
					t.Fatal("private state reappeared after an interrupted binding")
				}
			}
		})
	}
}
