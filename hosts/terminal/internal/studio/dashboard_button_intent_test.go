package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRequestedButtonEdit(t *testing.T) {
	for _, tc := range []struct {
		text   string
		want   mod.DashboardActionID
		remove bool
	}{
		{"Add a Run tests button", "test", false},
		{"Remove the Test button", "test", true},
		{"Add a Build project button", "build", false},
		{"Add a Check button", "check", false},
		{" Please remove CHECK PROJECT button. ", "check", true},
		{"Remove the build button", "build", true},
	} {
		id, remove, matched, err := requestedButtonEdit(tc.text)
		if err != nil || !matched || remove != tc.remove || id != tc.want {
			t.Errorf("%q got %q remove=%t matched=%t err=%v", tc.text, id, remove, matched, err)
		}
	}
}

func TestRequestedButtonCorrection(t *testing.T) {
	for _, text := range []string{"Add a button", "Remove the button", "Add a private button", "Add a button to run private", "Add a Check button and run tests", "Remove the Test button then save", "Add a Run\ntests button", "Add a Test button; publish", "Add a Build and Check button"} {
		id, _, matched, err := requestedButtonEdit(text)
		if !matched || id != "" || err == nil || strings.Contains(err.Error(), "private") {
			t.Errorf("expected local correction for %q", text)
			continue
		}
		for _, action := range mod.DashboardCapabilities().Actions {
			if !strings.Contains(strings.ToLower(err.Error()), action) {
				t.Errorf("missing supported action %q in %q", action, err)
			}
		}
	}
}

func TestRequestedButtonLeavesOtherEditsAlone(t *testing.T) {
	for _, text := range []string{"Add Tests", "Remove the Tests metric", "Add run.build", "Remove run.test", "Add a link to Paused Mods", "Remove the link to Saved dashboards", "Add a Test metric", "How do I add a Build project button?", "Run tests", "Remove the Test group"} {
		if id, _, matched, err := requestedButtonEdit(text); matched || id != "" || err != nil {
			t.Errorf("claimed unrelated edit %q", text)
		}
	}
}
