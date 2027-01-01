package studio

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestTaskBrowserKeepsDraftOnSizeLimit(t *testing.T) {
	m, err := mod.Dashboard("Release", []mod.Component{{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Review", "To do"}}}})
	if err != nil {
		t.Fatal(err)
	}
	// Fill valid text blocks to the preview limit, including the final newline.
	// Starting the task needs six more bytes for "In progress".
	for range 32 {
		m.View = append(m.View, mod.Component{Kind: "text", Value: "Note"})
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	remaining := (16 << 10) - len(raw) - 1
	for i := 1; i < len(m.View) && remaining > 0; i++ {
		n := min(512-len(m.View[i].Value), remaining)
		m.View[i].Value += strings.Repeat("x", n)
		remaining -= n
	}
	if remaining != 0 || mod.Validate(m) != nil {
		t.Fatal("expected a valid full dashboard preview")
	}
	m.ID, m.Name = "release", "Release"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	keyboard(w, tcell.KeyF2)
	const request = "Show tasks on Release"
	w.draft.set(request)
	w.submit()
	keyboard(w, tcell.KeyEnter)
	if w.menu != taskActionsMenu || len(w.options()) == 0 || w.options()[0].label != "Start task" || w.draft.text() != request {
		t.Fatal("did not reach Start task with the original draft", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if !strings.Contains(w.notice, "16 KiB") || !e.Current() || w.confirm != nil {
		t.Fatal("expected local size rejection without a save", w.notice)
	}
	if w.draft.text() != request {
		t.Fatalf("failed task edit lost the initiating draft: got %q", w.draft.text())
	}
}
