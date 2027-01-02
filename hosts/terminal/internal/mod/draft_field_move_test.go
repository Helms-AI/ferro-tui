package mod_test

import (
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestMoveField(t *testing.T) {
	workflow := func(names ...string) mod.Manifest {
		t.Helper()
		m, err := mod.TextWorkflow("Review", names)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	before := workflow("A", "B", "C", "D", "E")
	for _, tc := range []struct {
		position mod.FieldPosition
		want     mod.Manifest
	}{
		{mod.FieldFirst, workflow("C", "A", "B", "D", "E")},
		{mod.FieldUp, workflow("A", "C", "B", "D", "E")},
		{mod.FieldDown, workflow("A", "B", "D", "C", "E")},
		{mod.FieldLast, workflow("A", "B", "D", "E", "C")},
	} {
		t.Run(string(tc.position), func(t *testing.T) {
			var d mod.Draft
			if err := d.Push(before); err != nil {
				t.Fatal(err)
			}
			if err := d.MoveField("c", tc.position); err != nil {
				t.Fatal(err)
			}
			check := func(want mod.Manifest, rev uint64) {
				t.Helper()
				if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, want) || d.Revision() != rev {
					t.Fatal("incorrect field order or template", got)
				}
			}
			check(tc.want, 2)
			if !d.Undo() {
				t.Fatal("missing undo")
			}
			check(before, 3)
			if !d.Redo() {
				t.Fatal("missing redo")
			}
			check(tc.want, 4)
		})
	}
}

func TestMoveFieldPreservesCustomTemplate(t *testing.T) {
	m := draftForm("Review")
	m.Fields[0].Default = "Blocked"
	m.Fields = append(m.Fields, mod.Field{ID: "who", Label: "Owner", Kind: "text", Default: "Alex"})
	m.Submit = "Preview"
	for _, template := range []string{"Status {status} by {who}", "## Review\n\n**Status**   {status}\n\n**Owner**   {who}\n", "## Earlier\n\n**Status**   {status}\n\n**Owner**   {who}"} {
		m.Template = template
		var d mod.Draft
		if err := d.Push(m); err != nil {
			t.Fatal(err)
		}
		if err := d.MoveField("Status", mod.FieldLast); err != nil {
			t.Fatal(err)
		}
		want := m
		want.Fields = []mod.Field{m.Fields[1], m.Fields[0]}
		if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, want) {
			t.Fatal("changed custom content or field identity", got)
		}
	}
}

func TestMoveFieldGuards(t *testing.T) {
	var empty mod.Draft
	if empty.MoveField("A", mod.FieldLast) == nil || empty.Revision() != 0 {
		t.Fatal("accepted empty draft")
	}
	m, err := mod.TextWorkflow("Test", []string{"A", "B"})
	if err != nil {
		t.Fatal(err)
	}
	ambiguous := draftForm("Review")
	ambiguous.Fields = append(ambiguous.Fields, mod.Field{ID: "other", Label: "STATUS", Kind: "text"})
	for _, tc := range []struct {
		m        mod.Manifest
		name     string
		position mod.FieldPosition
	}{
		{tabDraft(t, "Board", orderedTabs()), "A", "last"}, {draftForm("Only"), "Status", "first"},
		{ambiguous, "status", "last"}, {m, "private", "first"}, {m, " B", "first"}, {m, "A", "private"},
		{m, "A", "up"}, {m, "A", "first"}, {m, "B", "last"}, {m, "B", "down"},
	} {
		var d mod.Draft
		if d.Push(tc.m) != nil || d.Push(draftForm("Later")) != nil || !d.Undo() {
			t.Fatal("fixture")
		}
		if err := d.MoveField(tc.name, tc.position); err == nil {
			t.Fatal("unexpected move", tc.name, tc.position)
		}
		if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, tc.m) || d.Revision() != 3 || !d.Redo() {
			t.Fatal("failed move changed history")
		}
	}
}
