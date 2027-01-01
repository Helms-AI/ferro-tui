package mod_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDraftAddTextField(t *testing.T) {
	before := draftForm("Daily")
	before.Submit = "Preview"
	before.Fields[0].Default = "Blocked"
	var d mod.Draft
	if err := d.Push(before); err != nil {
		t.Fatal(err)
	}
	if err := d.AddTextField("Release owner"); err != nil {
		t.Fatal(err)
	}
	want := before
	want.Fields = append(want.Fields, mod.Field{ID: "release_owner", Label: "Release owner", Kind: "text"})
	want.Template += "\n\n**Release owner**   {release_owner}"
	check := func(expected mod.Manifest, revision uint64) {
		t.Helper()
		current, ok := d.Current()
		if !ok || !reflect.DeepEqual(current, expected) || d.Revision() != revision {
			t.Fatalf("wrong form at revision %d: %+v", d.Revision(), current)
		}
	}
	check(want, 2)
	current, _ := d.Current()
	out, err := current.PreviewTemplate(map[string]string{"release_owner": "Casey"})
	if err != nil || out.Template != "Current status: Blocked\n\n**Release owner**   Casey" {
		t.Fatal("missing labeled field", out.Template, err)
	}
	if !d.Undo() {
		t.Fatal("missing undo")
	}
	check(before, 3)
	if !d.Redo() {
		t.Fatal("missing redo")
	}
	check(want, 4)
}

func TestDraftTextFieldIDs(t *testing.T) {
	for label, id := range map[string]string{"A": "a", "Team - Owner 2": "team_owner_2", "Next_step": "next_step", strings.Repeat("A", 48): strings.Repeat("a", 48)} {
		var d mod.Draft
		if err := d.Push(draftForm("Daily")); err != nil {
			t.Fatal(err)
		}
		if err := d.AddTextField(label); err != nil {
			t.Fatal(err)
		}
		got, _ := d.Current()
		if len(got.Fields) != 2 || got.Fields[1].ID != id || got.Fields[1].Label != label {
			t.Fatal("unstable field identity", got.Fields)
		}
	}
}

func TestDraftTextFieldFailures(t *testing.T) {
	var empty mod.Draft
	if empty.AddTextField("Owner") == nil || empty.Revision() != 0 {
		t.Error("empty draft accepted edit")
	}
	before := draftForm("Daily")
	conflict := draftForm("Daily")
	conflict.Fields[0].Label = "Release Lead"
	full := draftForm("Daily")
	for i := 1; i < 12; i++ {
		full.Fields = append(full.Fields, mod.Field{ID: fmt.Sprintf("text%d", i), Label: fmt.Sprintf("Text %d", i), Kind: "text"})
	}
	long := draftForm("Daily")
	long.Template = strings.Repeat("x", 8192)
	large := draftForm("Daily")
	large.Template = strings.Repeat("<", 2600)
	raw, err := json.MarshalIndent(large, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	large.Template += strings.Repeat("x", (16<<10)-len(raw)-1)
	dashboard, err := mod.Dashboard("Quality", dashboardView())
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name  string
		m     mod.Manifest
		label string
	}{
		{"dashboard", dashboard, "Owner"}, {"duplicate ID", conflict, "Status"}, {"duplicate label", conflict, "RELEASE lead"},
		{"field limit", full, "Owner"}, {"template limit", long, "Owner"}, {"manifest limit", large, "Owner"},
		{"empty", before, ""}, {"whitespace", before, "  "}, {"markup", before, "{status}"}, {"control", before, "Owner\nPrivate"},
		{"numeric", before, "1st"}, {"invalid id", before, "-owner"}, {"oversize ID", before, strings.Repeat("A", 49)},
		{"oversize label", before, "A" + strings.Repeat(" ", 80) + "B"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			after := draftForm("Next")
			for _, m := range []mod.Manifest{tc.m, after} {
				if err := d.Push(m); err != nil {
					t.Fatal(err)
				}
			}
			if !d.Undo() {
				t.Fatal("missing undo")
			}
			err := d.AddTextField(tc.label)
			if err == nil || len(err.Error()) > 100 || strings.Contains(err.Error(), "Private") {
				t.Fatal("unsafe or absent error", err)
			}
			if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, tc.m) || d.Revision() != 3 {
				t.Fatal("failed edit changed draft")
			}
			if !d.Redo() {
				t.Fatal("failed edit discarded redo")
			}
			if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, after) {
				t.Fatal("wrong redo")
			}
		})
	}
}
