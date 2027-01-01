package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestModOpenKeyGuards(t *testing.T) {
	for _, mode := range []string{"conflict", "stale"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("PATH", t.TempDir())
			w := newPointerTest(t, "Chat").workspace
			t.Cleanup(w.mods.stop)
			names := []string{"Daily"}
			if mode == "conflict" {
				names = append(names, "Weekly")
			}
			for _, name := range names {
				m := modWizard{name: name, menu: "Utilities"}.manifest()
				if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
					t.Fatal(err)
				}
			}
			catalog := w.modCatalog()
			entries, err := catalog.Scan(t.Context(), nil, nil)
			if err != nil || len(entries) != len(names) {
				t.Fatal("expected registered forms", err)
			}
			for _, entry := range entries {
				raw := strings.Replace(entry.Source, "{", `{"open_key":"3",`, 1)
				if err := os.WriteFile(entry.Path, []byte(raw), 0600); err != nil {
					t.Fatal(err)
				}
			}
			entries, err = catalog.Scan(t.Context(), nil, nil)
			if err != nil || len(entries) != len(names) {
				t.Fatal("missing registered forms", err)
			}
			for _, entry := range entries {
				if entry.Problem != "" || !entry.Current() {
					t.Errorf("expected usable shortcut registration: %s", entry.Problem)
				}
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			w.draft.set("private draft")
			w.attachment = "private notes"
			keyboard(w, tcell.KeyF9)
			if w.menu != "Mods" {
				t.Fatal("expected F9 manager", w.menu)
			}
			if mode == "stale" {
				path := entries[0].Path
				if err := os.WriteFile(path, append(mustRead(t, path), ' '), 0600); err != nil {
					t.Fatal(err)
				}
			}
			before := w.layout.dockingTree()
			focus := w.focus
			w.notice = ""
			w.key(tcell.NewEventKey(tcell.KeyRune, '3', tcell.ModAlt))
			if w.menu != "Mods" || w.focus != focus || !reflect.DeepEqual(w.layout, before) || w.draft.text() != "private draft" || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || w.parallel.busy() {
				t.Fatal("unsafe shortcut opened a pane or dispatched work", w.menu, w.notice)
			}
			notice := strings.ToLower(w.notice)
			if mode == "conflict" {
				if !strings.Contains(notice, "conflict") && !strings.Contains(notice, "multiple") && !strings.Contains(notice, "more than one") && !strings.Contains(notice, "shared") {
					t.Fatal("missing shortcut conflict guidance", w.notice)
				}
			} else if notice == "" {
				t.Fatal("stale shortcut needs guidance")
			}
		})
	}
}
