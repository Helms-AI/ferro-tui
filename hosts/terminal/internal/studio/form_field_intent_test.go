package studio

import (
	"strings"
	"testing"
)

func TestRequestedTextField(t *testing.T) {
	for input, want := range map[string]string{
		"Add a text field called Owner":            "Owner",
		"Add text field Release manager":           "Release manager",
		" Please ADD a TEXT FIELD named QA lead. ": "QA lead",
		"add text field called Android-owner":      "Android-owner",
		"Add a text field Release_2":               "Release_2",
	} {
		if label, matched, err := requestedTextField(input); label != want || !matched || err != nil {
			t.Errorf("%q got %q %t %v", input, label, matched, err)
		}
	}
}

func TestRequestedTextFieldMalformed(t *testing.T) {
	for _, input := range []string{
		"Add text field", "Add a text field called.", "Please add text field named",
		"Add a text field: Private", "Add text field Private and remove Notes",
		"Add a text field called Private then save", "Add text field Private or Public",
		"Add text field Private; save", "Add text field Private && save",
		"Add text field Private. Save this", "Add text field Private\nthen save",
		"Add a text field named Private, keep this", "Add text field Private | save",
	} {
		if label, matched, err := requestedTextField(input); label != "" || !matched || err == nil || !strings.Contains(err.Error(), "Add a text field") || strings.Contains(err.Error(), "Private") {
			t.Errorf("expected local correction for %q", input)
		}
	}
}

func TestRequestedTextFieldProse(t *testing.T) {
	for _, input := range []string{
		"Can I add a text field called Owner?", "Explain how to add a text field",
		"Add a text fieldset", "Add a metric", "Add text to the field", "Add a date field called Due",
	} {
		if label, matched, err := requestedTextField(input); label != "" || matched || err != nil {
			t.Errorf("captured unrelated request %q", input)
		}
	}
}
