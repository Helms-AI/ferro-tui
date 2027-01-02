package studio

import (
	"fmt"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

// Exercise a single workspace and catalog throughout. A new fixture per edit
// would hide accumulated registrations, pane splits and pending requests.
func TestModEndurance100Cycles(t *testing.T) {
	m, err := mod.Dashboard("Summary", []mod.Component{{Kind: "text", Value: "Ready"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name, m.Menu = "summary", "Summary", "Tools"
	w, original := revisionFixture(t, m)
	providers := w.agents
	paneCount, commandCount := len(w.layout.leaves()), len(w.commands)
	toolID := "mod." + m.ID
	manage := func(cycle int, name string) {
		t.Helper()
		w.mods.path = original.Path
		w.menuAt(modDetailMenu)
		for _, item := range w.modActions() {
			if item.label != name {
				continue
			}
			item.choose()
			if name == "Restore previous version" {
				if w.confirm == nil {
					t.Fatalf("cycle %d: restore was not reviewed", cycle)
				}
				typeText(w, "y")
			}
			finishRevisionScan(t, w)
			if w.mods.issue != "" {
				t.Fatalf("cycle %d: %s: %s", cycle, name, w.mods.issue)
			}
			keyboard(w, tcell.KeyEscape)
			return
		}
		t.Fatalf("cycle %d: missing %s", cycle, name)
	}
	for cycle := 1; cycle <= 100; cycle++ {
		// A real rescan discovers no installed agents on the isolated PATH.
		w.agents = providers
		w.prefs.Agent = "codex"
		if !w.modChat("/mod edit Summary") || w.menu != builderMenu {
			t.Fatalf("cycle %d: %s", cycle, w.notice)
		}
		title := fmt.Sprintf("Summary %d", cycle)
		revisionReply(t, w, fmt.Sprintf(`{"title":%q,"view":[{"kind":"button","action":"test"}]}`, title))
		keyboard(w, tcell.KeyCtrlZ)
		b := &w.mods.builder
		if b.preview.entry.Title != m.Title || b.preview.entry.Commands[0].Action != "render" {
			t.Fatalf("cycle %d: undo retained an action", cycle)
		}
		keyboard(w, tcell.KeyCtrlY)
		if b.preview.entry.Title != title {
			t.Fatalf("cycle %d: wrong redo target", cycle)
		}
		keyboard(w, tcell.KeyCtrlS)
		if w.confirm == nil {
			t.Fatalf("cycle %d: save was not reviewed", cycle)
		}
		typeText(w, "y")
		finishRevisionScan(t, w)
		saved := w.modNamed(m.ID)
		if saved == nil || saved.Title != title || !saved.CanRestore || !saved.Current() || saved.Commands[0].Action != "test" {
			t.Fatalf("cycle %d: save did not reload", cycle)
		}
		manage(cycle, "Disable")
		if saved.Current() || w.ready[toolID] || len(w.commands) != commandCount-1 || len(w.mods.forms) != 0 {
			t.Fatalf("cycle %d: disabled action still available", cycle)
		}
		manage(cycle, "Enable")
		manage(cycle, "Restore previous version")
		restored := w.modNamed(m.ID)
		if restored == nil || !restored.Current() || restored.Source != original.Source || restored.ChatEnabled || saved.Current() || restored.Commands[0].Action != "render" {
			t.Fatalf("cycle %d: stale revision or grant", cycle)
		}
		if len(w.mods.entries) != 1 || len(w.mods.forms) != 1 || !w.ready[toolID] || len(w.commands) != commandCount || len(w.layout.leaves()) != paneCount || w.active().Mod != m.ID {
			t.Fatalf("cycle %d: registration or pane leaked", cycle)
		}
		if b.history.Revision() != 0 || len(b.turns) != 0 || b.original != nil || b.replies != nil || b.cancel != nil || b.progress != nil || b.partial != nil || w.mods.events != nil || w.mods.cancel != nil || w.mods.manual || w.mods.openTarget != nil {
			t.Fatalf("cycle %d: request or scan leaked", cycle)
		}
		if w.confirm != nil || w.mods.running != nil || w.busy != "" || len(w.updates) != 0 || len(w.runs.latest) != 0 || len(w.chat.queue) != 0 || w.chat.waiting || w.chat.action != nil || w.chat.deferred != nil || len(w.chat.receipts) != 0 || len(w.history) != 0 {
			t.Fatalf("cycle %d: unexpected tool, chat or approval state", cycle)
		}
	}
}
