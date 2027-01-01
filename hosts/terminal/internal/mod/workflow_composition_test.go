package mod_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func compositionForm(t *testing.T, title, field string) mod.Manifest {
	t.Helper()
	m, err := mod.TextWorkflow(title, []string{field})
	if err != nil {
		t.Fatal(err)
	}
	m.Fields[0].Default = "private answer"
	return m
}

func TestComposeWorkflows(t *testing.T) {
	for n := 2; n <= 4; n++ {
		forms := []mod.Manifest{
			compositionForm(t, "Intake", "Owner"),
			compositionForm(t, "Routing", "Team"),
			compositionForm(t, "Review", "Notes"),
			compositionForm(t, "Release", "Risks"),
		}
		forms[1].Fields[0].Kind = "select"
		forms[1].Fields[0].Options = []string{"Alpha", "Beta"}
		forms[1].Fields[0].Default = "Beta"
		forms[1].Template = "Assign to {team}.\nCheck {team} again."
		req := mod.WorkflowComposition{Title: "Delivery", Templates: forms[:n]}
		history, err := mod.ComposeWorkflows(req)
		if err != nil {
			t.Fatal(err)
		}
		if forms[0].Fields[0].Default != "private answer" || forms[1].Fields[0].Default != "Beta" {
			t.Fatal("changed source defaults")
		}
		var sections []string
		var fields []mod.Field
		for _, f := range req.Templates {
			sections = append(sections, "## "+f.Title+"\n\n"+f.Template)
			field := f.Fields[0]
			field.Default = ""
			fields = append(fields, field)
		}
		fields[1].Options = []string{"Alpha", "Beta"}
		forms[1].Fields[0].Options[0] = "changed"
		got, ok := history.Current()
		if !ok || history.Revision() != 2 || history.UndoDepth() != 1 || got.Title != req.Title || got.Template != strings.Join(sections, "\n\n") || !reflect.DeepEqual(got.Fields, fields) {
			t.Fatal("expected complete ordered independent composition", n)
		}
		if len(got.Commands) != 1 || got.Commands[0].Action != "render" || got.Commands[0].Label != "Show workflow" || mod.Validate(got) != nil {
			t.Fatal("expected one local render command")
		}
		if !history.Undo() {
			t.Fatal("missing undo")
		}
		base, err := mod.TextWorkflow(req.Title, []string{"Owner"})
		if first, ok := history.Current(); err != nil || !ok || !reflect.DeepEqual(first, base) || history.Undo() || !history.Redo() {
			t.Fatal("undo should restore renamed first workflow without defaults")
		}
		if again, _ := history.Current(); !reflect.DeepEqual(again, got) {
			t.Fatal("redo changed workflow")
		}
	}
}

func TestComposeWorkflowGuards(t *testing.T) {
	a := compositionForm(t, "Intake", "Owner")
	b := compositionForm(t, "Routing", "Team")
	sameID := compositionForm(t, "Other", "Owner")
	sameID.Fields[0].Label = "Person"
	sameLabel := compositionForm(t, "Other", "Other")
	sameLabel.Fields[0].Label = " OWNER "
	duplicate := b
	duplicate.Title = " INTAKE "
	placeholder := b
	placeholder.Title = "To {owner}"
	invalid := b
	invalid.Template = "{owner}"
	saved := b
	saved.ID = "saved"
	action := b
	action.Commands = []mod.Command{{ID: "check", Action: "check", Label: "Check"}}
	large := b
	large.Template = strings.Repeat("x", 8190)
	for _, inputs := range [][]mod.Manifest{
		nil, {a}, {a, b, a, b, a}, {a, sameID}, {a, sameLabel}, {a, duplicate}, {a, placeholder},
		{a, invalid}, {a, saved}, {a, action}, {a, large}, {a, tabDraft(t, "Board", mod.Component{Kind: "text", Value: "hello"})},
	} {
		d, err := mod.ComposeWorkflows(mod.WorkflowComposition{Title: "Team", Templates: inputs})
		if len(inputs) == 2 {
			var source *mod.CompositionSourceError
			if !errors.As(err, &source) || source.Index != 1 {
				t.Errorf("expected second source error, got %v", err)
			}
		}
		if _, ok := d.Current(); err == nil || ok || d.Revision() != 0 || strings.Contains(err.Error(), "private") {
			t.Error("invalid sources must leave no draft or disclose defaults", err)
		}
	}
	for _, title := range []string{"", "  ", "Notes for {owner}"} {
		d, err := mod.ComposeWorkflows(mod.WorkflowComposition{Title: title, Templates: []mod.Manifest{a, b}})
		if err == nil || d.Revision() != 0 {
			t.Error("accepted unsafe workflow title", title)
		}
	}
}
