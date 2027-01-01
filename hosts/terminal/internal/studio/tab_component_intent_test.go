package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRequestedTabComponent(t *testing.T) {
	for _, tc := range []struct {
		text, title string
		component   mod.Component
	}{
		{"Add the file count to this tab", "", mod.Component{Kind: "metric", Binding: "workspace.files"}},
		{"Add a build button to tab Checks", "Checks", mod.Component{Kind: "button", Action: "build"}},
		{"Add a link to workflow brief to tab Agent monitor", "Agent monitor", mod.Component{Kind: "navigate", Value: "workflow:brief"}},
		{` Please add run.test to tab "QA and Test". `, "QA and Test", mod.Component{Kind: "metric", Binding: "run.test"}},
		{`Add a link to Saved workflows to tab "Équipe:  QA"`, "Équipe:  QA", mod.Component{Kind: "navigate", Value: "workflows.saved"}},
		{"ADD A RUN TESTS BUTTON TO THIS TAB.", "", mod.Component{Kind: "button", Action: "test"}},
	} {
		title, c, matched, err := requestedTabComponent(tc.text)
		if !matched || err != nil || title != tc.title || !reflect.DeepEqual(c, tc.component) {
			t.Errorf("%q got %q %+v %v %v", tc.text, title, c, matched, err)
		}
	}
}

func TestRequestedTabComponentCorrection(t *testing.T) {
	for _, text := range []string{
		"Add the file count to tab", "Add run.test to this tab Private", "Add a build button to tab Private then save",
		"Add run.build and run.test to tab Private", "Add a link to workflow Private to tab Checks", "Add a private button to this tab",
		"Add run.test to tab Private to tab Other", "Add run.test to tab Private\nname", `Add run.test to tab ""`, `Add run.test to tab "Private`,
		"Add run.test to tab " + strings.Repeat("é", 41), "Add run.test to this tab; run tests",
	} {
		title, c, matched, err := requestedTabComponent(text)
		if !matched || err == nil || title != "" || !reflect.DeepEqual(c, mod.Component{}) || strings.Contains(strings.ToLower(err.Error()), "private") {
			t.Errorf("unsafe correction for %q", text)
		}
	}
}

func TestRequestedTabComponentOtherIntents(t *testing.T) {
	for _, text := range []string{
		"Add the file count", "Add a build button", "Add a link to workflow brief", "Add Agent monitor as a tab",
		"Add saved dashboard Quality as a section", `Add pack template "Go to tab QA" as a tab`, `Add pack template "Go to tab QA" as a section`,
		"Move this tab left", "Can I add run.test to this tab?", "Remove the link to tab Quality",
	} {
		if _, _, matched, err := requestedTabComponent(text); matched || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}
