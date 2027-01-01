package studio

import (
	"strings"
	"testing"
)

func TestParseWorkflowImport(t *testing.T) {
	for text, want := range map[string]string{
		"Import workflow template":                                                "",
		"Please import workflow template.":                                        "",
		"Import workflow template from team.json":                                 "team.json",
		"  PLEASE import  workflow template FROM ~/Team  Files/Übersicht.JSON.  ": "~/Team  Files/Übersicht.JSON",
		"Import workflow template from ../My Work/Review  brief.json":             "../My Work/Review  brief.json",
	} {
		if path, matched, err := parseWorkflowImport(text); !matched || err != nil || path != want {
			t.Errorf("%q returned %q %v %v", text, path, matched, err)
		}
	}
	for _, text := range []string{
		"Import workflow template from", "Import workflow template: private.json", "Import workflow template private.json",
		"Import workflow template from private.json from extra.json", "Import workflow template from from private.json",
		"Import workflow template from private.json then run tests", "Import workflow template from private.json and publish",
		"Import workflow template from private.json. Execute", "Import workflow template from private.json && run tests",
		"Import workflow template from private.json; run", "Import workflow template from private.json | echo", "Import workflow template from private.json\nrun",
		"Import workflow template from private\u202e.json", "Import workflow template from private/", "Import workflow template from " + strings.Repeat("x", 4097),
	} {
		if path, matched, err := parseWorkflowImport(text); !matched || path != "" || err == nil || strings.Contains(err.Error(), "private") || len(err.Error()) > 100 {
			t.Errorf("missing safe correction for %.65q", text)
		}
	}
	for _, text := range []string{"Import workflow", "Import workflow templates", "Import workflow template.json", "How do I import workflow template from team.json?", "Open workflow Daily", "Import dashboard template", "/mod workflows"} {
		if path, matched, err := parseWorkflowImport(text); matched || path != "" || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}
