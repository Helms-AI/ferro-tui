package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"testing"
)

func TestRestoredDashboardRequiresUniqueLocalEntry(t *testing.T) {
	for _, change := range []string{"duplicate ID", "duplicate path", "CLI", "schema", "reload"} {
		t.Run(change, func(t *testing.T) {
			w, e := editDashboardFixture(t, "tools")
			if w.boundDashboard(w.active()) == nil {
				t.Fatal("missing original")
			}
			entries := []mod.Entry{e}
			other := e
			switch change {
			case "duplicate ID":
				other.Path += "-copy"
				entries = append(entries, other)
			case "duplicate path":
				other.ID = "other"
				entries = append(entries, other)
			case "schema":
				entries[0].SchemaVersion = 1
			case "CLI":
				entries[0].CLI = true
			case "reload":
				entries[0].Digest = "fresh"
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: w.agents})
			got := w.boundDashboard(w.active())
			if change == "reload" {
				if got == nil || got.Digest != "fresh" {
					t.Fatal("valid update disappeared")
				}
			} else if got != nil {
				t.Fatal("unexpected dashboard inherited slot")
			}
			if w.prefs.Panes["tools"].Dashboard != e.ID {
				t.Fatal("lost saved selection")
			}
		})
	}
}

func TestPaneRenderersFollowContract(t *testing.T) {
	slots := mod.PaneCapabilities().Slots
	if len(slots) != len(builtins) {
		t.Fatal("contract and renderer counts differ")
	}
	for i, slot := range slots {
		c := builtins[i]
		if c.ID != slot.ID || c.Label != slot.Label || c.draw == nil {
			t.Fatalf("missing renderer for %s", slot.ID)
		}
	}
}
