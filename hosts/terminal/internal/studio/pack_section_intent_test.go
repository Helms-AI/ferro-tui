package studio

import (
	"strings"
	"testing"
)

func TestRequestedPackSection(t *testing.T) {
	for text, want := range map[string]string{
		"Add pack template Mod operations as a section":                  "Mod operations",
		" Please ADD pack template Release-Watch 2 AS A SECTION. ":       "Release-Watch 2",
		`Add pack template "Build and Test" as a section`:                "Build and Test",
		`Add pack template "QA: status / v1.0" as a section.`:            "QA: status / v1.0",
		"Add pack template Déploiement as a section":                     "Déploiement",
		"Add pack template " + strings.Repeat("é", 40) + " as a section": strings.Repeat("é", 40),
	} {
		if got, matched, err := requestedPackSection(text); !matched || err != nil || got != want {
			t.Errorf("unexpected pack section for %q: %q %t %v", text, got, matched, err)
		}
	}
}

func TestRequestedPackSectionCorrection(t *testing.T) {
	for _, text := range []string{
		"Add pack template", "Add pack template as a section", "Add pack template Private", "Add pack template: Private as a section", "Add pack template Private as a section then run tests", "Add pack template Private and run tests as a section", "Add pack template Private\nnotes as a section", "Add pack template Private as a section; save",
		`Add pack template "" as a section`, `Add pack template "  " as a section`, `Add pack template "Private as a section`, `Add pack template "Private" and "Other" as a section`,
		"Add pack template " + strings.Repeat("é", 41) + " as a section",
	} {
		title, matched, err := requestedPackSection(text)
		if !matched || title != "" || err == nil || !strings.Contains(err.Error(), "Add pack template") || strings.Contains(err.Error(), "Private") {
			t.Errorf("missing local correction for %q", text)
		}
	}
}

func TestRequestedPackSectionOtherIntents(t *testing.T) {
	for _, text := range []string{"Add Tool Readiness as a section", "Add saved dashboard Pulse as a section", "Add saved dashboard Pack template as a section", "Add pack templates to the repository", "Can I add pack template Pulse as a section?", "Add a link to Saved dashboards", "Add run.check"} {
		if title, matched, err := requestedPackSection(text); matched || title != "" || err != nil {
			t.Errorf("claimed unrelated request %q", text)
		}
	}
}
