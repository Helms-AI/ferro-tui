package studio

import (
	"strings"
	"testing"
)

func TestRequestedWorkflowField(t *testing.T) {
	for _, tc := range []struct{ input, literal, label string }{
		{`Replace "feature/orders" with a field called Branch`, "feature/orders", "Branch"},
		{`Turn “feature/orders” into a text field named Branch`, "feature/orders", "Branch"},
		{`  Please REPLACE “例/α and β 🚀” with a text field named Release branch.  `, "例/α and β 🚀", "Release branch"},
		{`Turn "café  v2" into a field called Service 2`, "café  v2", "Service 2"},
	} {
		literal, label, matched, err := requestedWorkflowField(tc.input)
		if !matched || err != nil || literal != tc.literal || label != tc.label {
			t.Errorf("%q returned %q, %q, %v, %v", tc.input, literal, label, matched, err)
		}
	}
	for _, text := range []string{
		`Replace Private with a field called Owner`, `Turn “Private" into a text field named Owner`,
		`Replace "" with a field called Owner`, `Replace "  " with a field called Owner`,
		`Replace "Private" with a field`, `Replace "Private" with a field called`,
		`Turn “Private” into a field named Owner then run tests`, `Replace "Private" with a text field called Branch and save it`,
		`Replace "Private" with a field called Branch; deploy`, `Turn "Private" into a field named ../invalid`,
		`Replace "Private" and "other" with a field called Branch`,
		"Turn “Private\nvalue” into a field named Branch", "Replace “Private\u202e” with a field called Branch",
	} {
		literal, label, matched, err := requestedWorkflowField(text)
		if !matched || err == nil || literal != "" || label != "" || strings.Contains(err.Error(), "Private") {
			t.Errorf("missing safe correction for %q", text)
		}
	}
	for _, text := range []string{
		`Replace "feature/orders" with "main"`, `How do I replace "x" with a field called Owner?`,
		"Replace Tests with Tools", "Turn this chat into a workflow", "Add a text field called Owner", "Replace the first field label", "Turn on the field highlight",
	} {
		if literal, label, matched, err := requestedWorkflowField(text); matched || err != nil || literal != "" || label != "" {
			t.Errorf("intercepted %q", text)
		}
	}
}
