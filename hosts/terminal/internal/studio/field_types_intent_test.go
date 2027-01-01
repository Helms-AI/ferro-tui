package studio

import (
	"slices"
	"strings"
	"testing"
)

func TestRequestedToggleField(t *testing.T) {
	for input, want := range map[string]string{
		"Add a toggle called Reviewed":               "Reviewed",
		"Please add toggle field named QA sign-off.": "QA sign-off",
		"Add toggle Android_ready":                   "Android_ready",
	} {
		if label, matched, err := requestedToggleField(input); label != want || !matched || err != nil {
			t.Errorf("%q got %q %t %v", input, label, matched, err)
		}
	}
	for _, input := range []string{"Add a toggle", "Add toggle field", "Add toggle named", "Add a toggle called Private and save", "Add a toggle Private then run", "Add toggle Private\nSave", "Add toggle: Private", "Add a toggle Private with Yes, No"} {
		if label, matched, err := requestedToggleField(input); label != "" || !matched || err == nil || !strings.Contains(err.Error(), "Add a toggle") || strings.Contains(err.Error(), "Private") {
			t.Errorf("expected local correction for %q", input)
		}
	}
}

func TestRequestedChoiceField(t *testing.T) {
	for _, tc := range []struct {
		input, label string
		options      []string
	}{
		{"Add a choice field called Priority with Low, Medium, High", "Priority", []string{"Low", "Medium", "High"}},
		{" Please ADD choice field named Release phase WITH In progress,Ready. ", "Release phase", []string{"In progress", "Ready"}},
		{"Add choice field Milestone with 1, 2, Post-release", "Milestone", []string{"1", "2", "Post-release"}},
	} {
		if label, options, matched, err := requestedChoiceField(tc.input); label != tc.label || !slices.Equal(options, tc.options) || !matched || err != nil {
			t.Errorf("%q got %q %v %t %v", tc.input, label, options, matched, err)
		}
	}
	for _, input := range []string{
		"Add a choice field", "Add choice field with Low, High", "Add choice field named with Low, High", "Add choice field Private", "Add choice field Private with Low", "Add choice field Private with Low,,High", "Add choice field Private with Low, High,",
		"Add choice field Private and save with Yes, No", "Add a choice field called Private with A, B then save", "Add choice field Private with A, B; save", "Add choice field Private with A, B with C", "Add choice field Private with A, B\nSave",
	} {
		if label, options, matched, err := requestedChoiceField(input); label != "" || options != nil || !matched || err == nil || !strings.Contains(err.Error(), "Add a choice field") || strings.Contains(err.Error(), "Private") {
			t.Errorf("expected local correction for %q", input)
		}
	}
}

func TestFieldTypesLeaveProseAlone(t *testing.T) {
	for _, input := range []string{"Should I add a toggle called Reviewed?", "Explain how to add a choice field", "Add a choice to Priority", "Add toggles", "Add a choice fieldset", "Add text field Owner"} {
		if _, matched, _ := requestedToggleField(input); matched {
			t.Errorf("captured %q as toggle", input)
		}
		if _, _, matched, _ := requestedChoiceField(input); matched {
			t.Errorf("captured %q as choice", input)
		}
	}
}
