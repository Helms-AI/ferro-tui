package studio

import (
	"strings"
	"testing"
)

func TestParseTemplateRequest(t *testing.T) {
	for _, tc := range []struct{ text, source, path string }{
		{"Open dashboard templates", "", ""},
		{"Please open dashboard templates.", "", ""},
		{"Open dashboard templates from team views.json", "", "team views.json"},
		{"  OPEN dashboard templates FROM ~/Team  Views/Builds.JSON.  ", "", "~/Team  Views/Builds.JSON"},
		{"Open dashboard templates from ./templates", "", "./templates"},
		{"Export dashboard Pulse", "Pulse", ""},
		{"Export dashboard Pulse to team.json", "Pulse", "team.json"},
		{"Please EXPORT dashboard Project  Pulse TO ../My Work/QA  Report.json.", "Project  Pulse", "../My Work/QA  Report.json"},
		{"Export dashboard how-to to /tmp/Tokyo.json", "how-to", "/tmp/Tokyo.json"},
	} {
		got, ok := parseTemplateRequest(tc.text)
		if !ok || got != (templateRequestSpec{Source: tc.source, Path: tc.path}) {
			t.Errorf("unexpected parse %q: %+v, matched %v", tc.text, got, ok)
		}
	}
}

func TestParseTemplateRequestLocalCorrection(t *testing.T) {
	for _, text := range []string{
		"Open dashboard templates from", "Open dashboard templates: private.json", "Open dashboard templates private.json",
		"Open dashboard templates from private.json from more.json", "Open dashboard templates from from private.json",
		"Open dashboard templates from private.json and run tests", "Open dashboard templates from private.json. Run tests",
		"Export dashboard", "Export dashboard: private", "Export dashboard to private.json", "Export dashboard Pulse to",
		"Export dashboard Pulse to private.json to more.json", "Export dashboard Pulse to to private.json",
		"Export dashboard Pulse and publish", "Export dashboard Pulse to private.json && run tests", "Open dashboard templates from private.json | echo", "Export dashboard Pulse to private.json; deploy", "Export dashboard Pulse to private.json then run",
		"Export dashboard Pulse to private.json\nDelete files", "Export dashboard Pulse to private\u202e.json", "Open dashboard templates from private/",
		"Open dashboard templates from " + strings.Repeat("x", 4097),
	} {
		got, ok := parseTemplateRequest(text)
		if !ok || got.Problem == "" || len(got.Problem) > 100 || strings.Contains(got.Problem, "private") || got.Path != "" || got.Source != "" {
			t.Errorf("unsafe correction for %.60q: %+v, matched %v", text, got, ok)
		}
	}
}

func TestParseTemplateRequestLeavesOtherChatAlone(t *testing.T) {
	for _, text := range []string{"Open dashboard Pulse", "Open dashboard", "Open dashboards", "Open dashboard template", "Open dashboard templates.json", "Export dashboard.json", "Export dashboards", "How do I export dashboard Pulse?", "Show dashboard templates", "/mod templates"} {
		if got, ok := parseTemplateRequest(text); ok || got != (templateRequestSpec{}) {
			t.Errorf("intercepted %q", text)
		}
	}
}

func TestParseTemplateRequestPackExport(t *testing.T) {
	for _, tc := range []struct {
		text string
		want templateRequestSpec
	}{
		{"Export a dashboard pack for Pulse to team.json", templateRequestSpec{Source: "Pulse", Path: "team.json", Pack: true}},
		{"Export a dashboard pack for Pulse", templateRequestSpec{Source: "Pulse", Pack: true}},
		{"Please EXPORT a dashboard pack for Team  Health TO ~/My Work/Team  Views.json.", templateRequestSpec{Source: "Team  Health", Path: "~/My Work/Team  Views.json", Pack: true}},
		{"Export dashboard pack for Pulse to team.json", templateRequestSpec{Source: "pack for Pulse", Path: "team.json"}},
		{"Export dashboard Pack to example.json", templateRequestSpec{Source: "Pack", Path: "example.json"}},
	} {
		if got, ok := parseTemplateRequest(tc.text); !ok || got != tc.want {
			t.Errorf("unexpected export %q: %+v matched=%t", tc.text, got, ok)
		}
	}
}

func TestParseTemplateRequestPackCorrection(t *testing.T) {
	for _, text := range []string{
		"Export a dashboard pack to private.json", "Export a dashboard pack for", "Export a dashboard pack for to private.json", "Export a dashboard pack for: private", "Export a dashboard pack for Pulse to", "Export a dashboard pack for Pulse to private.json to other.json", "Export a dashboard pack for Pulse to private.json then publish", "Export a dashboard pack for Pulse and run tests", "Export a dashboard pack for Pulse to private.json\nrun tests",
	} {
		got, matched := parseTemplateRequest(text)
		if !matched || !strings.Contains(got.Problem, "Export a dashboard pack for") || strings.Contains(got.Problem, "private") || got.Path != "" || got.Source != "" {
			t.Errorf("expected a private correction for %q, got %+v", text, got)
		}
	}
	for _, text := range []string{"How can I export a dashboard pack for Pulse?", "Export a dashboard pack format spec", "Export a dashboard pack forever"} {
		if _, matched := parseTemplateRequest(text); matched {
			t.Errorf("claimed unrelated request %q", text)
		}
	}
}
