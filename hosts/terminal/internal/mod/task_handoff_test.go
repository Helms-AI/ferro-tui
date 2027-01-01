package mod_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestTaskHandoff(t *testing.T) {
	root := orderedTabs()
	root.Children[1].Children = append(root.Children[1].Children, taskTable([]string{"Plan 日本語", "To do"}, []string{"private {owner}", "Done"}, []string{"Review API", "In progress"}))
	source := tabDraft(t, "private board", root, mod.Component{Kind: "text", Value: "private text"})
	source.ID, source.Name, source.Menu = "private", "private name", "private menu"
	form, err := source.TaskHandoff(mod.TasksOpen)
	if err != nil {
		t.Fatal(err)
	}
	var draft mod.Draft
	if err := draft.Push(form); err != nil {
		t.Fatal(err)
	}
	fields := []mod.Field{{ID: "owner", Label: "Owner", Kind: "text"}, {ID: "next_step", Label: "Next step", Kind: "text"}, {ID: "risks", Label: "Risks", Kind: "text"}}
	if form.SchemaVersion != 1 || form.Title != "Task handoff" || !reflect.DeepEqual(form.Fields, fields) || len(form.Commands) != 1 || form.Commands[0].Action != "render" || strings.Contains(fmt.Sprint(form), "private") {
		t.Fatal("expected an independent render-only scoped form", form)
	}
	rendered, err := form.PreviewTemplate(map[string]string{"owner": "Alex", "next_step": "Run tests", "risks": "Flaky build"})
	if err != nil {
		t.Fatal(err)
	}
	rest := rendered.Template
	for _, want := range []string{"Open tasks", "Plan 日本語", "To do", "Review API", "In progress", "Alex", "Run tests", "Flaky build"} {
		var ok bool
		_, rest, ok = strings.Cut(rest, want)
		if !ok {
			t.Fatalf("missing or out of order %q in %q", want, rendered.Template)
		}
	}
	form.Fields[0].Label = "Changed"
	form.Commands[0].Action = "test"
	again, err := source.TaskHandoff(mod.TasksOpen)
	if err != nil || again.Fields[0].Label != "Owner" || again.Commands[0].Action != "render" {
		t.Fatal("shared draft state", err)
	}
	source.View[0].Children[1].Children[2].Rows[0][0] = "Updated"
	if !strings.Contains(again.Template, "Plan 日本語") {
		t.Fatal("handoff must snapshot saved tasks")
	}
}

func TestTaskHandoffRejects(t *testing.T) {
	table := taskTable([]string{"private", "Done"})
	board := tabDraft(t, "Board", table)
	reject := func(m mod.Manifest, scope mod.TaskScope) {
		t.Helper()
		got, err := m.TaskHandoff(scope)
		if err == nil || strings.Contains(err.Error(), "private") || !reflect.DeepEqual(got, mod.Manifest{}) {
			t.Fatal("expected safe rejection without partial handoff", err)
		}
	}
	reject(board, "")
	reject(board, "private")
	reject(board, mod.TasksOpen)
	reject(tabDraft(t, "Missing", orderedTabs()), mod.TasksCompleted)
	reject(tabDraft(t, "Ambiguous", table, table), mod.TasksCompleted)
	reject(draftForm("Form"), mod.TasksCompleted)
	for _, token := range []string{"{owner}", "{{next_step}}", "{risks}", "{private}"} {
		reject(tabDraft(t, "Board", taskTable([]string{"First", "Done"}, []string{"private " + token, "Done"})), mod.TasksCompleted)
	}
}

func TestTaskHandoffFullTable(t *testing.T) {
	rows := make([][]string, 32)
	for i := range rows {
		rows[i] = []string{fmt.Sprintf("%02d%s", i, strings.Repeat("x", 78)), "In progress"}
	}
	form, err := tabDraft(t, "Board", taskTable(rows...)).TaskHandoff(mod.TasksActive)
	if err != nil {
		t.Fatal(err)
	}
	rest := form.Template
	for _, row := range rows {
		var found bool
		_, rest, found = strings.Cut(rest, row[0])
		if !found {
			t.Fatal("task truncated or reordered", row[0])
		}
	}
}
