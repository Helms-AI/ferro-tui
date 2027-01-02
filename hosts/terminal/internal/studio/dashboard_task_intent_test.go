package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRequestedDashboardTask(t *testing.T) {
	for _, tc := range []struct {
		text  string
		edit  mod.TaskEdit
		title string
	}{
		{"Add task Review API", mod.TaskAdd, "Review API"},
		{"Start task Review API", mod.TaskStart, "Review API"},
		{"Complete task Review API", mod.TaskComplete, "Review API"},
		{"Reopen task Review API", mod.TaskReopen, "Review API"},
		{" Please COMPLETE task \"Review /api and CI: v2.1!\". ", mod.TaskComplete, "Review /api and CI: v2.1!"},
		{"Start task Révision QA-2.", mod.TaskStart, "Révision QA-2"},
		{"Add task " + strings.Repeat("x", 80), mod.TaskAdd, strings.Repeat("x", 80)},
	} {
		if edit, title, matched, err := requestedDashboardTask(tc.text); !matched || err != nil || edit != tc.edit || title != tc.title {
			t.Errorf("%q returned %v %q %v %v", tc.text, edit, title, matched, err)
		}
	}
	var zero mod.TaskEdit
	for _, text := range []string{
		"Add task", "Start task: Private", "Reopen task \"\"", "Complete task \" \"", "Add task \"Private",
		"Start task " + strings.Repeat("x", 81),
		"Add task Private and run tests", "Complete task Private then publish", "Start task \"Private\" and reopen task CI",
		"Add task Private; send", "Complete task Private. Publish", "Start task Private\nAPI", "Reopen task\"Private\"",
	} {
		if edit, title, matched, err := requestedDashboardTask(text); !matched || err == nil || title != "" || edit != zero || strings.Contains(err.Error(), "Private") {
			t.Errorf("unsafe task request for %q", text)
		}
	}
	for _, text := range []string{"Add tasks Review API", "How do I start task Review API?", "Add a Run tests button", "Complete checklist", "Remove task Review API"} {
		if edit, title, matched, err := requestedDashboardTask(text); matched || err != nil || title != "" || edit != zero {
			t.Errorf("claimed %q", text)
		}
	}
}
