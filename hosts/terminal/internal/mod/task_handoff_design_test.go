package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestTaskHandoffWithSavedWorkflow(t *testing.T) {
	board := tabDraft(t, "Board", taskTable([]string{"Build", "To do"}, []string{"Private", "Done"}, []string{"Test", "In progress"}))
	m := sample("brief")
	m.Fields[0].Default = "Private answer"
	m.ReviewQuestion = "What needs testing?"
	_, e := exportSource(t, m)
	e.Template, e.ReviewQuestion = "tampered", "tampered"
	e.Fields[0].Label = "tampered"
	for _, heading := range []string{"Open tasks", "Selected tasks"} {
		t.Run(heading, func(t *testing.T) {
			var got mod.Manifest
			var err error
			if heading == "Open tasks" {
				got, err = board.TaskHandoffWith(mod.TasksOpen, e)
			} else {
				marks := mod.TaskMarks(0).Toggle(2).Toggle(0)
				got, err = board.TaskViewHandoffWith(mod.TaskQuery{Marked: marks}, e)
			}
			if err != nil {
				t.Fatal(err)
			}
			want := sample("preview")
			want.Name, want.Title, want.Menu, want.After = "Preview", "Task handoff", "Mods", ""
			want.Template = "## " + heading + "\n\n- Build · To do\n- Test · In progress\n\nHello {name}"
			want.ReviewQuestion = m.ReviewQuestion
			if !reflect.DeepEqual(got, want) {
				t.Fatal("expected verified saved fields, button, question and ordered task snapshot without defaults")
			}
			got.Fields[0].Label = "changed"
			got.Commands[0].Label = "changed"
		})
	}
}

func TestTaskHandoffWithGuards(t *testing.T) {
	for _, mode := range []string{"stale", "disabled", "invalid", "placeholder", "too large", "empty", "missing scope"} {
		t.Run(mode, func(t *testing.T) {
			m := sample("brief")
			title := "Build"
			switch mode {
			case "invalid":
				m.Commands[0].Action = "build"
			case "placeholder":
				title = "Private {name}"
			case "too large":
				m.Template = strings.Repeat("x", mod.FormCapabilities().MaxTemplateBytes)
			}
			c, e := exportSource(t, m)
			if mode == "stale" {
				m.Title = "Changed"
				write(t, e.Path, m)
			}
			if mode == "disabled" {
				if err := c.SetEnabled(e.Path, false); err != nil {
					t.Fatal(err)
				}
			}
			board := tabDraft(t, "Board", taskTable([]string{title, "To do"}))
			scope := mod.TasksOpen
			query := mod.TaskQuery{}
			if mode == "empty" {
				scope = mod.TasksCompleted
				query.Filter = "missing"
			}
			if mode == "missing scope" {
				scope = ""
				query.Scope = "invalid"
			}
			reject := func(got mod.Manifest, err error) {
				t.Helper()
				if err == nil || !reflect.DeepEqual(got, mod.Manifest{}) || strings.Contains(err.Error(), "Private") {
					t.Fatal("expected correction without fallback or private data", err)
				}
			}
			reject(board.TaskHandoffWith(scope, e))
			reject(board.TaskViewHandoffWith(query, e))
		})
	}
}
