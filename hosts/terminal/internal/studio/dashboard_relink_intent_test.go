package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRequestedWorkflowRelink(t *testing.T) {
	for _, tc := range []struct {
		text     string
		from, to mod.DestinationID
	}{
		{"Replace workflow link old-gate with release-gate", "workflow:old-gate", "workflow:release-gate"},
		{"  Please REPLACE workflow link qa_gate2 WITH  unavailable-id.  ", "workflow:qa_gate2", "workflow:unavailable-id"},
	} {
		if from, to, matched, err := requestedModRelink(tc.text); !matched || err != nil || from != tc.from || to != tc.to {
			t.Errorf("%q got %q %q %v %v", tc.text, from, to, matched, err)
		}
	}
	for _, text := range []string{
		"Replace workflow link", "Replace workflow link: private", "Replace workflow link private", "Replace workflow link private with",
		"Replace workflow link with private", "Replace workflow link Private with release", "Replace workflow link private with Release",
		"Replace workflow link private with a name", "Replace workflow link private with ../path", "Replace workflow link workflow:private with release",
		"Replace workflow link private with release and run", "Replace workflow link private with release with another", "Replace workflow link private\nwith release", "Replace workflow link private with " + strings.Repeat("x", 49),
	} {
		if from, to, matched, err := requestedModRelink(text); !matched || err == nil || from != "" || to != "" || strings.Contains(strings.ToLower(err.Error()), "private") {
			t.Errorf("unsafe correction for %q", text)
		}
	}
	for _, text := range []string{
		"Replace Tests with Tools", "Replace workflow links in my code", "Replace workflow link.css", "Replace workflow linkage", "How do I replace workflow link old with new?", "Add a link to workflow release", "Remove the link to workflow old", `Replace "workflow link" with a field called Branch`,
	} {
		if from, to, matched, err := requestedModRelink(text); matched || err != nil || from != "" || to != "" {
			t.Errorf("claimed %q", text)
		}
	}
}

func TestRequestedDashboardRelink(t *testing.T) {
	for _, text := range []string{
		"Replace dashboard link old-gate with project-explorer",
		"  Please REPLACE DASHBOARD link old-gate WITH project-explorer. ",
	} {
		if from, to, matched, err := requestedModRelink(text); !matched || err != nil || from != "dashboard:old-gate" || to != "dashboard:project-explorer" {
			t.Errorf("%q got %q %q %v %v", text, from, to, matched, err)
		}
	}
	for _, text := range []string{
		"Replace dashboard link", "Replace dashboard link: private", "Replace dashboard link private with",
		"Replace dashboard link Private with next", "Replace dashboard link private with Next", "Replace dashboard link private with ../next",
		"Replace dashboard link private with workflow:next", "Replace dashboard link workflow:private with next",
		"Replace dashboard link private with next then save", "Replace dashboard link private\nwith next",
	} {
		if from, to, matched, err := requestedModRelink(text); !matched || err == nil || from != "" || to != "" || !strings.Contains(err.Error(), "dashboard IDs") || strings.Contains(strings.ToLower(err.Error()), "private") {
			t.Errorf("unsafe correction for %q", text)
		}
	}
	for _, text := range []string{"Replace dashboard links in source", "Replace dashboard link.css", "How do I replace dashboard link old with new?", "Add a link to dashboard release"} {
		if _, _, matched, err := requestedModRelink(text); matched || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}
