package mod_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func draftForm(title string) mod.Manifest {
	return mod.Manifest{
		SchemaVersion: 1, ID: "preview", Name: "Preview", Menu: "Mods", Title: title,
		Fields:   []mod.Field{{ID: "status", Label: "Status", Kind: "select", Options: []string{"Ready", "Blocked"}}},
		Commands: []mod.Command{{ID: "show", Label: "Show", Action: "render"}},
		Template: "Current status: {status}",
	}
}

func TestDraftSnapshotsAreIndependent(t *testing.T) {
	var d mod.Draft
	if _, ok := d.Current(); ok || d.Undo() || d.Redo() || d.Revision() != 0 {
		t.Fatal("empty draft acquired history")
	}
	m := draftForm("First")
	if err := d.Push(m); err != nil {
		t.Fatal(err)
	}
	m.Fields[0].Options[0] = "Changed"
	m.Commands[0].Action = "check"
	m.Fields[0].Label = "New label"
	for range 2 {
		got, ok := d.Current()
		if !ok || got.Fields[0].Options[0] != "Ready" || got.Fields[0].Label != "Status" || got.Commands[0].Action != "render" {
			t.Fatal("mutation escaped a snapshot")
		}
		got.Fields[0].Options[0] = "Changed again"
		got.Fields[0].Label = "New label"
		got.Commands[0].Action = "exec"
	}
	if d.Undo() || d.Redo() || d.Revision() != 1 {
		t.Fatal("first snapshot must stay selected")
	}
}

func TestDraftRejectsInvalidChangesWithoutDiscardingRedo(t *testing.T) {
	for name, edit := range map[string]func(*mod.Manifest){
		"version":    func(m *mod.Manifest) { m.SchemaVersion = 2 },
		"id":         func(m *mod.Manifest) { m.ID = "other" },
		"name":       func(m *mod.Manifest) { m.Name = "Changed" },
		"menu":       func(m *mod.Manifest) { m.Menu = "Tools" },
		"before":     func(m *mod.Manifest) { m.Before = "Settings" },
		"after":      func(m *mod.Manifest) { m.After = "Settings" },
		"empty form": func(m *mod.Manifest) { m.Fields = nil; m.Template = "Empty" },
		"tool":       func(m *mod.Manifest) { m.Commands[0].Action = "check" },
		"exec": func(m *mod.Manifest) {
			m.Commands[0] = mod.Command{ID: "run", Label: "Run", Action: "exec", Program: "bin/tool", SHA256: strings.Repeat("a", 64)}
		},
		"args": func(m *mod.Manifest) { m.Commands[0].Args = []string{"--run"} },
		"none": func(m *mod.Manifest) { m.Commands = nil },
		"extra": func(m *mod.Manifest) {
			m.Commands = append(m.Commands, mod.Command{ID: "more", Label: "More", Action: "render"})
		},
		"invalid field": func(m *mod.Manifest) { m.Fields[0].Kind = "unknown" },
		"unknown slot":  func(m *mod.Manifest) { m.Template = "{missing}" },
		"invalid UTF-8": func(m *mod.Manifest) { m.Title = "\xff" },
	} {
		t.Run(name, func(t *testing.T) {
			var d mod.Draft
			for _, title := range []string{"A", "B"} {
				if err := d.Push(draftForm(title)); err != nil {
					t.Fatal(err)
				}
			}
			if !d.Undo() || d.Revision() != 3 {
				t.Fatal("undo did not advance revision")
			}
			m := draftForm("C")
			edit(&m)
			if err := d.Push(m); err == nil {
				t.Fatal("accepted invalid draft")
			}
			if current, ok := d.Current(); !ok || current.Title != "A" || d.Revision() != 3 {
				t.Fatal("invalid push changed draft")
			}
			if !d.Redo() || d.Revision() != 4 {
				t.Fatal("redo history was lost")
			}
		})
	}
}

func TestDraftRespectsCatalogSizeLimit(t *testing.T) {
	m := draftForm("Large")
	m.Template = strings.Repeat("<", 2600)
	source, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	m.Template += strings.Repeat("a", (16<<10)-len(source)-1)
	var d mod.Draft
	if err := d.Push(m); err != nil {
		t.Fatal(err)
	}
	m.Template += "a"
	if err := d.Push(m); err == nil || d.Revision() != 1 {
		t.Fatal("accepted oversized catalog representation")
	}
}

func TestDraftHistoryAndBranching(t *testing.T) {
	var d mod.Draft
	for i := range 24 {
		if err := d.Push(draftForm(fmt.Sprint(i))); err != nil {
			t.Fatal(err)
		}
	}
	for i := 22; i >= 4; i-- {
		if !d.Undo() {
			t.Fatalf("missing snapshot %d", i)
		}
		if got, ok := d.Current(); !ok || got.Title != fmt.Sprint(i) {
			t.Fatalf("wrong snapshot %d", i)
		}
	}
	if d.Undo() || d.Revision() != 43 || !d.Redo() || d.Revision() != 44 {
		t.Fatal("wrong history bound or revision")
	}
	if err := d.Push(draftForm("Branch")); err != nil {
		t.Fatal(err)
	}
	if d.Redo() || d.Revision() != 45 || !d.Undo() {
		t.Fatal("invalid branch history")
	}
	if m, ok := d.Current(); !ok || m.Title != "5" {
		t.Fatal("branch lost its base")
	}
}
