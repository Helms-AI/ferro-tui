package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"testing"
)

func TestRepairUnavailableStaysLocal(t *testing.T) {
	for _, kind := range []string{"missing", "offline", "healthy", "duplicate ID", "duplicate path", "disabled", "malformed"} {
		t.Run(kind, func(t *testing.T) {
			w, e := editDashboardFixture(t, "mod")
			request := "Repair Mod " + e.ID
			switch kind {
			case "missing":
				request = "Repair Mod Missing"
			case "offline":
				w.agents = nil
			case "disabled":
				w.mods.entries[0].Disabled = true
			case "duplicate ID":
				other := e
				other.Path += "-copy"
				w.mods.entries = []mod.Entry{e, other}
			case "duplicate path":
				other := e
				other.ID = "other"
				w.mods.entries = []mod.Entry{e, other}
			case "malformed":
				request = "Repair Mod Pulse then run tests"
			}
			w.notice = ""
			w.draft.set(request)
			w.attachment = "private"
			if !w.localDashboardRequest(request) || !w.modChat(request) || w.confirm != nil || w.notice == "" || w.draft.text() != request || w.attachment != "private" || w.busy != "" || len(w.history) > 0 {
				t.Fatal("missing local guidance or unexpected side effect", w.notice)
			}
		})
	}
}
