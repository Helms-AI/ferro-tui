package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestWorkflowHeadingRenameAndMove(t *testing.T) {
	workflow := func(title string, fields ...string) mod.Manifest {
		t.Helper()
		m, err := mod.TextWorkflow(title, fields)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	before := workflow("Owner", "Owner", "Next step")
	renamed := workflow("Review 日本語", "Owner", "Next step")
	moved := workflow("Review 日本語", "Next step", "Owner")
	var d mod.Draft
	check := func(want mod.Manifest, rev uint64) {
		t.Helper()
		if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, want) || d.Revision() != rev {
			t.Errorf("revision %d got template %q, want %q", d.Revision(), got.Template, want.Template)
		}
	}
	if err := d.Push(before); err != nil {
		t.Fatal(err)
	}
	if err := d.Rename(renamed.Title); err != nil {
		t.Fatal(err)
	}
	check(renamed, 2)
	if err := d.MoveField("Next step", mod.FieldFirst); err != nil {
		t.Fatal(err)
	}
	check(moved, 3)
	if !d.Undo() {
		t.Fatal("missing move undo")
	}
	check(renamed, 4)
	if !d.Undo() {
		t.Fatal("missing rename undo")
	}
	check(before, 5)
	if !d.Redo() || !d.Redo() {
		t.Fatal("missing redo")
	}
	check(moved, 7)
}

func TestWorkflowHeadingCustomTemplate(t *testing.T) {
	m, err := mod.TextWorkflow("Review", []string{"Owner"})
	if err != nil {
		t.Fatal(err)
	}
	for _, template := range []string{m.Template + "\n", m.Template + "\n\nKeep Review unchanged", "## Review\n\nOwner: {owner}", "## Earlier\n\n**Owner**   {owner}"} {
		var d mod.Draft
		m.Template = template
		if err := d.Push(m); err != nil {
			t.Fatal(err)
		}
		if err := d.Rename("Updated"); err != nil {
			t.Fatal(err)
		}
		want := m
		want.Title = "Updated"
		if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, want) {
			t.Fatal("custom output changed", got.Template)
		}
	}
}

func TestWorkflowHeadingRejectsInterpolation(t *testing.T) {
	before, err := mod.TextWorkflow("Review", []string{"Owner"})
	if err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"private {owner}", "private {{owner}}", "private {unknown}"} {
		var d mod.Draft
		later := draftForm("Later")
		if d.Push(before) != nil || d.Push(later) != nil || !d.Undo() {
			t.Fatal("fixture")
		}
		if err := d.Rename(title); err == nil || strings.Contains(err.Error(), "private") {
			t.Error("expected safe rejection of interpolated heading", err)
		}
		if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, before) || d.Revision() != 3 || !d.Redo() {
			t.Error("rejected rename changed draft history")
		} else if got, _ := d.Current(); !reflect.DeepEqual(got, later) {
			t.Error("redo target changed")
		}
	}
}
