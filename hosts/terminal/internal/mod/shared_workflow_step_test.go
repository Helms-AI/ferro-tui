package mod_test

import (
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestAppendSharedWorkflowStep(t *testing.T) {
	base, err := mod.TextWorkflow("Intake", []string{"Team", "Owner", "Item", "Start", "End", "ETA", "Risks", "Scope", "Budget", "State", "Notes"})
	if err != nil {
		t.Fatal(err)
	}
	base.Fields[0].Kind = "select"
	base.Fields[0].Options = []string{"Alpha", "Beta"}
	base.Fields[0].Default = "Alpha"
	base.Fields[1].Default = "original"
	var d mod.Draft
	if err := d.Push(base); err != nil {
		t.Fatal(err)
	}
	source, err := mod.TextWorkflow("Routing", []string{"Owner", "Reviewer", "Team"})
	if err != nil {
		t.Fatal(err)
	}
	source.Fields[0].Default = "incoming"
	source.Fields[1].Default = "private"
	source.Fields[2] = base.Fields[0]
	source.Fields[2].Default = "Beta"
	if d.AppendWorkflowStep(source) == nil {
		t.Fatal("ordinary append silently reused fields")
	}
	if err := d.AppendSharedWorkflowStep(source); err != nil {
		t.Fatal(err)
	}
	want := base
	want.Template += "\n\n## Routing\n\n" + source.Template
	field := source.Fields[1]
	field.Default = ""
	want.Fields = append(want.Fields, field)
	if got, _ := d.Current(); !reflect.DeepEqual(got, want) || d.Revision() != 2 || source.Fields[1].Default != "private" {
		t.Fatal("expected one edit preserving original defaults, appending unique fields and clearing incoming defaults")
	}
	if !d.Undo() {
		t.Fatal("missing undo")
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, base) {
		t.Fatal("base changed")
	}
	for _, mode := range []string{"no match", "id", "label", "case", "kind", "option order", "invalid default", "ambiguous", "capacity", "saved"} {
		t.Run(mode, func(t *testing.T) {
			bad := source
			bad.Fields = append([]mod.Field(nil), source.Fields...)
			switch mode {
			case "no match":
				bad = compositionForm(t, "Other", "Person")
			case "id":
				bad.Fields[0].ID = "someone"
				bad.Template = "{someone} {team}"
			case "label":
				bad.Fields[0].Label = "Someone"
			case "case":
				bad.Fields[0].Label = "OWNER"
			case "kind":
				bad.Fields[0].Kind = "toggle"
				bad.Fields[0].Default = ""
			case "option order":
				bad.Fields[2].Options = []string{"Beta", "Alpha"}
			case "invalid default":
				bad.Fields[2].Default = "Invalid"
			case "ambiguous":
				bad.Fields[1].Label = " Owner "
			case "capacity":
				bad.Fields = append(bad.Fields, mod.Field{ID: "extra", Label: "Extra", Kind: "text"})
			case "saved":
				bad.ID = "saved"
			}
			if d.AppendSharedWorkflowStep(bad) == nil || d.Revision() != 3 {
				t.Fatal("incompatible step changed draft")
			}
		})
	}
	if !d.Redo() {
		t.Fatal("failed edit discarded redo")
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, want) {
		t.Fatal("redo changed workflow")
	}
	allShared := compositionForm(t, "Confirm", "Owner")
	if err := d.AppendSharedWorkflowStep(allShared); err != nil {
		t.Fatal(err)
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got.Fields, want.Fields) || got.Template != want.Template+"\n\n## Confirm\n\n"+allShared.Template {
		t.Fatal("all shared step should only extend template")
	}
}

func TestAppendSharedWorkflowStepAmbiguousBase(t *testing.T) {
	base, err := mod.TextWorkflow("Base", []string{"Owner", "Reviewer"})
	if err != nil {
		t.Fatal(err)
	}
	base.Fields[1].Label = "owner"
	var d mod.Draft
	if err := d.Push(base); err != nil {
		t.Fatal(err)
	}
	if d.AppendSharedWorkflowStep(compositionForm(t, "Check", "Owner")) == nil || d.Revision() != 1 {
		t.Fatal("accepted ambiguous base label")
	}
}
