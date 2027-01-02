package studio

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDependencyPathBounded(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	for i := 1; i <= 13; i++ {
		name := fmt.Sprintf("node-%d", i)
		m, err := mod.Dashboard(name, []mod.Component{{Kind: "navigate", Value: fmt.Sprintf("dashboard:node-%d", i+1)}})
		if err != nil {
			t.Fatal(err)
		}
		m.ID, m.Name = name, name
		if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	w.draft.set("Show dependencies for dashboard node-1")
	keyboard(w, tcell.KeyEnter)
	for i := 1; i <= 12; i++ {
		rows := w.options()
		if len(rows) != 1 || !strings.HasSuffix(rows[0].label, fmt.Sprintf("node-%d", i+1)) {
			t.Fatalf("unexpected level %d %+v", i, rows)
		}
		for _, cols := range []int{40, 64, 90} {
			hint := w.footer(cols)
			if !strings.Contains(hint, "Tab") || width(hint) > cols-2 {
				t.Fatalf("invalid shortcut at %d: %q", cols, hint)
			}
		}
		keyboard(w, tcell.KeyTab)
	}
	if w.notice == "" || !strings.HasSuffix(w.options()[0].label, "node-13") {
		t.Fatal("expected depth guidance", w.notice)
	}
	for i := 12; i >= 1; i-- {
		keyboard(w, tcell.KeyEsc)
	}
	if w.menu != "" {
		t.Fatal(w.menu)
	}
}
