package studio

import (
	"strings"
	"testing"
)

func TestParseWorkflowExport(t *testing.T) {
	for _, tc := range []struct{ text, name, path string }{
		{"Export workflow Release gate to team.json", "Release gate", "team.json"},
		{"Export workflow Release gate", "Release gate", ""},
		{"Please export workflow release-gate.", "release-gate", ""},
		{"  PLEASE EXPORT workflow Revue  QA TO ~/Team  Work/Équipe.JSON.  ", "Revue  QA", "~/Team  Work/Équipe.JSON"},
		{"Export workflow How-to to ../How-to.json", "How-to", "../How-to.json"},
	} {
		if name, path, matched, err := parseWorkflowExport(tc.text); !matched || err != nil || name != tc.name || path != tc.path {
			t.Errorf("%q returned %q %q %v %v", tc.text, name, path, matched, err)
		}
	}
	for _, text := range []string{
		"Export workflow", "Export workflow: Private", "Export workflow to private.json", "Export workflow Private to",
		"Export workflow Private to to team.json", "Export workflow Private to team.json TO public.json",
		"Export workflow Private and publish", "Export workflow Private to private.json then run tests", "Export workflow Private to private.json. Publish",
		"Export workflow Private to private.json && run", "Export workflow Private to private.json | echo", "Export workflow Private to private.json; run",
		"Export workflow Private to private.json\nrun", "Export workflow Private to private\u202e.json", "Export workflow Private to private/",
		"Export workflow Private to " + strings.Repeat("x", 4097),
	} {
		if name, path, matched, err := parseWorkflowExport(text); !matched || name != "" || path != "" || err == nil || strings.Contains(strings.ToLower(err.Error()), "private") || len(err.Error()) > 100 {
			t.Errorf("unsafe correction for %.65q", text)
		}
	}
	for _, text := range []string{"Export workflows", "Export workflow.yml", "How do I export workflow Daily?", "Export dashboard Daily", "Open workflow Daily", "/mod workflows"} {
		if name, path, matched, err := parseWorkflowExport(text); matched || name != "" || path != "" || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}
