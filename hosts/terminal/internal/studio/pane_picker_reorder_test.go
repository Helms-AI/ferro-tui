package studio

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestBindChatPreservesDashboardAcrossReorder(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	w := fixture(t)
	t.Cleanup(w.mods.stop)
	root := t.TempDir()
	for _, name := range []string{"Morning", "Evening"} {
		m, err := mod.Dashboard(name, []mod.Component{{Kind: "text", Value: name}})
		if err != nil {
			t.Fatal(err)
		}
		m.Name, m.ID = name, modID(name)
		if err := w.modCatalog().Create(filepath.Join(root, m.ID), m); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 2 {
		t.Fatalf("scan returned %d dashboards: %v", len(entries), err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	w.menuAt("Pane bindings")
	manageOption(t, w, "Chat")
	if w.menu != "Bind Chat" || len(w.options()) != 4 {
		t.Fatal("missing dashboard choices", w.menu)
	}
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyDown)
	selected := w.choice
	want := entries[0]
	if w.options()[selected].label != want.Title {
		t.Fatal("failed to highlight first dashboard")
	}
	reordered := slices.Clone(entries)
	slices.Reverse(reordered)
	w.receiveMods(modEvent{done: true, entries: reordered})
	if rows := w.options(); len(rows) != 4 || w.choice != selected || rows[selected].label != want.Title || rows[selected].detail != "Mod · "+want.ID {
		t.Errorf("catalog reorder changed highlighted dashboard from %q", want.Title)
	}
	keyboard(w, tcell.KeyEnter)
	prefs, err := loadSettings(w.config)
	if err != nil {
		t.Fatal(err)
	}
	if b := prefs.Panes["chat"]; b.Dashboard != want.ID || b.Path != want.Path {
		t.Errorf("Enter saved %q instead of highlighted %q", b.Dashboard, want.ID)
	}
	manageOption(t, w, "Chat")
	if rows := w.options(); len(rows) != 4 || rows[selected].label != reordered[0].Title || rows[selected].detail != "Mod · "+reordered[0].ID {
		t.Fatal("reopened picker kept obsolete catalog order")
	}
}
