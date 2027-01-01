package mod_test

import (
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestWorkflowLabelIdentity(t *testing.T) {
	for _, tc := range []struct {
		name, original, other string
		distinct              bool
	}{
		{"zero width space", "Objective", "Objec\u200btive", false},
		{"canonical equivalent", "Café", "Cafe\u0301", false},
		{"emoji joiner", "👩\u200d💻", "👩💻", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := compositionForm(t, "Intake", "Objective")
			base.Fields[0].Label = tc.original
			source, err := mod.TextWorkflow("Review", []string{"Objective", "Notes"})
			if err != nil {
				t.Fatal(err)
			}
			source.Fields[0].Label = tc.original
			source.Fields[1].Label = tc.other
			var d mod.Draft
			if err := d.Push(base); err != nil {
				t.Fatal(err)
			}
			err = d.AppendSharedWorkflowStep(source)
			got, _ := d.Current()
			if tc.distinct {
				if err != nil || !reflect.DeepEqual(got.Fields, []mod.Field{base.Fields[0], source.Fields[1]}) {
					t.Error("distinct labels must be preserved when sharing", err)
				}
			} else if err == nil || d.Revision() != 1 || !reflect.DeepEqual(got, base) {
				t.Error("accepted visually identical labels within one source when sharing")
			}

			other := compositionForm(t, "Review", "Notes")
			other.Fields[0].Label = tc.other
			composed, err := mod.ComposeWorkflows(mod.WorkflowComposition{Title: "Release", Templates: []mod.Manifest{base, other}})
			if tc.distinct {
				result, ok := composed.Current()
				if err != nil || !ok || len(result.Fields) != 2 || result.Fields[0].Label != tc.original || result.Fields[1].Label != tc.other {
					t.Error("distinct labels must be preserved across workflows", err)
				}
			} else if err == nil || composed.Revision() != 0 {
				t.Error("accepted visually identical labels across workflows")
			}

			// Even equivalent spellings do not authorize sharing the same field ID.
			var exact mod.Draft
			if err := exact.Push(base); err != nil {
				t.Fatal(err)
			}
			mismatch := compositionForm(t, "Review", "Objective")
			mismatch.Fields[0].Label = tc.other
			if exact.AppendSharedWorkflowStep(mismatch) == nil || exact.Revision() != 1 {
				t.Error("reused field without byte-exact label match")
			}
		})
	}
}
