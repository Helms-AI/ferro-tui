package mod_test

import (
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestAppendWorkflowStep(t *testing.T) {
	base := compositionForm(t, "Intake", "Owner")
	base.Template = "Prepared by {owner}."
	base.Commands[0].ID, base.Commands[0].Label = "intake", "Show intake"
	source := compositionForm(t, "Routing", "Team")
	source.Fields[0].Kind = "select"
	source.Fields[0].Options = []string{"Alpha", "Beta"}
	source.Fields[0].Default = "Beta"
	source.Template = "Assign to {team}.\nNotify {team}."
	var d mod.Draft
	if err := d.Push(base); err != nil {
		t.Fatal(err)
	}
	if err := d.AppendWorkflowStep(source); err != nil {
		t.Fatal(err)
	}
	if source.Fields[0].Default != "Beta" {
		t.Fatal("modified source")
	}
	want := base
	want.Template += "\n\n## Routing\n\n" + source.Template
	field := source.Fields[0]
	field.Default = ""
	field.Options = []string{"Alpha", "Beta"}
	want.Fields = append(want.Fields, field)
	source.Fields[0].Options[0] = "changed"
	if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, want) || d.Revision() != 2 {
		t.Fatal("expected independent appended step with base defaults and command intact")
	}
	if !d.Undo() {
		t.Fatal("missing undo")
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, base) || d.Undo() || !d.Redo() {
		t.Fatal("expected one reversible edit")
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, want) {
		t.Fatal("redo changed step")
	}
}

func TestAppendWorkflowStepGuards(t *testing.T) {
	base := compositionForm(t, "Intake", "Owner")
	other := compositionForm(t, "Review", "Notes")
	conflict, err := mod.TextWorkflow("Routing", []string{"Team", "Owner"})
	if err != nil {
		t.Fatal(err)
	}
	saved := other
	saved.ID = "saved"
	action := other
	action.Commands = []mod.Command{{ID: "check", Label: "Check", Action: "check"}}
	dashboard, err := mod.Dashboard("Desk", []mod.Component{{Kind: "metric", Binding: "git.branch"}})
	if err != nil {
		t.Fatal(err)
	}
	var d mod.Draft
	if d.AppendWorkflowStep(other) == nil || d.Revision() != 0 {
		t.Fatal("accepted empty draft")
	}
	if err := d.Push(dashboard); err != nil {
		t.Fatal(err)
	}
	if d.AppendWorkflowStep(other) == nil || d.Revision() != 1 {
		t.Fatal("accepted dashboard draft")
	}
	if err := d.Push(base); err != nil {
		t.Fatal(err)
	}
	if err := d.Push(other); err != nil {
		t.Fatal(err)
	}
	if !d.Undo() {
		t.Fatal("missing undo")
	}
	revision := d.Revision()
	for _, bad := range []mod.Manifest{conflict, saved, action, dashboard, compositionForm(t, "INTAKE", "Team")} {
		if d.AppendWorkflowStep(bad) == nil {
			t.Fatal("accepted incompatible step", bad.Title)
		}
		if got, _ := d.Current(); !reflect.DeepEqual(got, base) || d.Revision() != revision {
			t.Fatal("failed edit changed draft")
		}
	}
	if !d.Redo() {
		t.Fatal("failed edit discarded redo")
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, other) {
		t.Fatal("redo restored wrong workflow")
	}
}
