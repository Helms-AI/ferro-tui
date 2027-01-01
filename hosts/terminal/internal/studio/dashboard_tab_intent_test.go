package studio

import (
	"strings"
	"testing"
)

func TestRequestedDashboardTab(t *testing.T) {
	for _, tc := range []struct {
		text   string
		source dashboardTabSource
		title  string
	}{
		{"Add Agent monitor as a tab", bundledTab, "Agent monitor"},
		{"Add saved dashboard Quality as a tab", savedTab, "Quality"},
		{`Add pack template "Foo" as a tab`, packTab, "Foo"},
		{` Please ADD saved dashboard "QA and release" AS A TAB. `, savedTab, "QA and release"},
		{`Add pack template "QA: status / v1.0" as a tab.`, packTab, "QA: status / v1.0"},
		{"Add pack template Équipe  QA as a tab", packTab, "Équipe  QA"},
		{"Add Tool Readiness as a tab", bundledTab, "Tool Readiness"},
	} {
		source, title, matched, err := requestedDashboardTab(tc.text)
		if source != tc.source || title != tc.title || !matched || err != nil {
			t.Errorf("%q got %v %q %v %v", tc.text, source, title, matched, err)
		}
	}
}

func TestRequestedDashboardTabCorrection(t *testing.T) {
	for _, text := range []string{
		"Add as a tab", "Add saved dashboard as a tab", "Add pack template as a tab", `Add pack template "" as a tab`,
		`Add pack template "Private as a tab`, `Add "Private" and "Other" as a tab`,
		"Add saved dashboard Private then save as a tab", "Add Private as a tab and run tests", "Add Private as a tab; save",
		"Add Private\nname as a tab", "Add pack template " + strings.Repeat("é", 41) + " as a tab",
	} {
		_, title, matched, err := requestedDashboardTab(text)
		if title != "" || !matched || err == nil || strings.Contains(err.Error(), "Private") {
			t.Errorf("missing safe correction for %q", text)
		}
	}
}

func TestRequestedDashboardTabLeavesSectionsAlone(t *testing.T) {
	for _, text := range []string{
		"Add Agent monitor as a section", "Add saved dashboard Quality as a section", `Add pack template "Foo" as a section`,
		`Add pack template "View as a tab" as a section`, "Add a tab", "Add a link to Saved dashboards", "Add run.test", "How do I add Quality as a tab?",
	} {
		if _, title, matched, err := requestedDashboardTab(text); title != "" || matched || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}
