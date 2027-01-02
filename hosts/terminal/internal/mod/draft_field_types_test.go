package mod_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDraftFormFieldTypes(t *testing.T) {
	var d mod.Draft
	original := draftForm("Review")
	if err := d.Push(original); err != nil {
		t.Fatal(err)
	}
	if err := d.AddToggleField("Needs review"); err != nil {
		t.Fatal(err)
	}
	toggle, ok := d.Current()
	if !ok || d.Revision() != 2 || len(toggle.Fields) != 2 || !reflect.DeepEqual(toggle.Fields[1], mod.Field{ID: "needs_review", Label: "Needs review", Kind: "toggle"}) || toggle.Fields[1].Initial() != "false" || toggle.Template != original.Template+"\n\n**Needs review**   {needs_review}" {
		t.Fatal("invalid toggle", toggle)
	}
	options := []string{"Not started", "In progress", "Ready"}
	if err := d.AddChoiceField("Release Stage", options); err != nil {
		t.Fatal(err)
	}
	options[0] = "altered"
	choice, ok := d.Current()
	if !ok || d.Revision() != 3 || len(choice.Fields) != 3 || !reflect.DeepEqual(choice.Fields[2], mod.Field{ID: "release_stage", Label: "Release Stage", Kind: "select", Options: []string{"Not started", "In progress", "Ready"}}) || choice.Fields[2].Initial() != "Not started" || !reflect.DeepEqual(choice.Commands, original.Commands) {
		t.Fatal("invalid choice", choice)
	}
	result, err := choice.PreviewTemplate(map[string]string{"needs_review": "true", "release_stage": "In progress"})
	if err != nil || result.Template != "Current status: Ready\n\n**Needs review**   true\n\n**Release Stage**   In progress" {
		t.Fatal("incorrect rendering", result, err)
	}
	if !d.Undo() {
		t.Fatal("missing choice undo")
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, toggle) {
		t.Fatal("undo lost toggle")
	}
	if !d.Undo() {
		t.Fatal("missing toggle undo")
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, original) {
		t.Fatal("undo lost original")
	}
	if !d.Redo() || !d.Redo() {
		t.Fatal("missing redo")
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, choice) {
		t.Fatal("redo lost choices")
	}
}

func TestDraftChoiceLimits(t *testing.T) {
	c := mod.FormCapabilities()
	var d mod.Draft
	if err := d.Push(draftForm("Daily")); err != nil {
		t.Fatal(err)
	}
	options := make([]string, c.MaxOptions)
	for i := range options {
		options[i] = fmt.Sprintf("Choice %d", i)
	}
	options[0] = strings.Repeat("a", 80)
	if err := d.AddChoiceField("Capacity", options); err != nil {
		t.Fatal(err)
	}
	if err := d.AddChoiceField("Minimum", []string{"1", "2"}); err != nil {
		t.Fatal(err)
	}
	if !d.Undo() {
		t.Fatal("expected new choice revision")
	}
	for _, invalid := range [][]string{nil, {"One"}, {"A", "A"}, {"Ready", "ready"}, {"Ready", " Ready"}, {"A", ""}, {"A", "Private\n"}, {"A", "\u202ePrivate"}, {"A", strings.Repeat("x", 81)}, append(options, "Extra")} {
		err := d.AddChoiceField("Invalid", invalid)
		if err == nil || strings.Contains(err.Error(), "Private") || len(err.Error()) > 100 || d.Revision() != 4 {
			t.Fatalf("accepted invalid options or unsafe error %v", err)
		}
	}
	if d.AddToggleField("Capacity") == nil || d.AddChoiceField("STATUS", []string{"A", "B"}) == nil || d.AddToggleField("Bad {field}") == nil || !d.Redo() {
		t.Fatal("collision or invalid request discarded redo")
	}
	if got, _ := d.Current(); len(got.Fields) != 3 || len(got.Fields[1].Options) != 64 || got.Fields[2].ID != "minimum" {
		t.Fatal("wrong future revision")
	}
}

func TestDraftFormFieldTypeGuards(t *testing.T) {
	var d mod.Draft
	reject := func() {
		t.Helper()
		before := d.Revision()
		if d.AddToggleField("Flag") == nil || d.AddChoiceField("Choice", []string{"A", "B"}) == nil || d.Revision() != before {
			t.Fatal("unexpected field edit")
		}
	}
	reject()
	dashboard, err := mod.Dashboard("Health", dashboardView())
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Push(dashboard); err != nil {
		t.Fatal(err)
	}
	reject()
	form := draftForm("Full")
	for i := 1; i < mod.FormCapabilities().MaxFields; i++ {
		form.Fields = append(form.Fields, mod.Field{ID: fmt.Sprintf("field%d", i), Label: "Another", Kind: "text"})
	}
	if err := d.Push(form); err != nil {
		t.Fatal(err)
	}
	reject()
}
