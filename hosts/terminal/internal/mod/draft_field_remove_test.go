package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRemoveField(t *testing.T) {
	for _, mode := range []string{"generated", "custom prefix", "inline", "suffix", "twice", "missing", "last"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.TextWorkflow("Weekly", []string{"Name", "Owner", "Team"})
			if err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "custom prefix":
				m.Template = "Intro\n\n" + m.Template
			case "inline":
				m.Template = "Review with {owner}"
			case "suffix":
				m.Template = "Intro\n\n**Owner**   {owner} tail"
			case "twice":
				m.Template += "\n\nSee {owner}"
			case "missing":
				m.Template = "Hello {name}"
			case "last":
				m, err = mod.TextWorkflow("Daily", []string{"Owner"})
				if err != nil {
					t.Fatal(err)
				}
			}
			var d mod.Draft
			if err := d.Push(m); err != nil {
				t.Fatal(err)
			}
			err = d.RemoveField("owner")
			got, _ := d.Current()
			if mode != "generated" && mode != "custom prefix" {
				if err == nil || !reflect.DeepEqual(got, m) || d.Revision() != 1 {
					t.Fatal("unexpected change")
				}
				return
			}
			if err != nil || len(got.Fields) != 2 || got.Fields[1].ID != "team" || got.Template != strings.Replace(m.Template, "\n\n**Owner**   {owner}", "", 1) || !d.Undo() {
				t.Fatal("incorrect removal", err)
			}
			original, _ := d.Current()
			if !reflect.DeepEqual(original, m) {
				t.Fatal("undo lost fields")
			}
		})
	}
}

func TestUndoDepthAfterFieldRevisions(t *testing.T) {
	var d mod.Draft
	m, err := mod.TextWorkflow("Daily", []string{"Name", "Owner"})
	if err != nil {
		t.Fatal(err)
	}
	for range 25 {
		if err := d.Push(m); err != nil {
			t.Fatal(err)
		}
	}
	if d.UndoDepth() != 19 || !d.Undo() || d.UndoDepth() != 18 {
		t.Fatal("undo depth should follow the bounded history cursor")
	}
}
