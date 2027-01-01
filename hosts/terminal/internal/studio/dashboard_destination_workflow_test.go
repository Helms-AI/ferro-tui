package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRequestedWorkflowDestination(t *testing.T) {
	for _, tc := range []struct {
		text   string
		want   mod.DestinationID
		remove bool
	}{
		{"Add a link to workflow release-gate", "workflow:release-gate", false},
		{"Remove the link to workflow release-gate", "workflow:release-gate", true},
		{" Please REMOVE link to WORKFLOW unavailable_id2. ", "workflow:unavailable_id2", true},
		{"Add link to workflow " + strings.Repeat("a", 48), mod.DestinationID("workflow:" + strings.Repeat("a", 48)), false},
	} {
		id, remove, matched, err := requestedDestinationEdit(tc.text)
		if id != tc.want || remove != tc.remove || !matched || err != nil {
			t.Errorf("%q got %q remove=%t matched=%t err=%v", tc.text, id, remove, matched, err)
		}
	}
}

func TestRequestedWorkflowDestinationRejectsAmbiguity(t *testing.T) {
	for _, text := range []string{
		"Add a link to workflow", "Add a link to workflow Release gate", "Remove the link to workflow Release-gate",
		"Add a link to workflow private.run", "Add a link to workflow ../private", "Remove a link to workflow 2private",
		"Add a link to workflow private then run tests", "Add a link to workflow private\nnext",
		"Add link to workflow " + strings.Repeat("a", 49),
	} {
		id, _, matched, err := requestedDestinationEdit(text)
		if id != "" || !matched || err == nil || strings.Contains(err.Error(), "private") || !strings.Contains(err.Error(), "workflow ID") {
			t.Errorf("missing safe workflow ID correction for %q", text)
		}
	}
	for _, text := range []string{"Open workflow release-gate", "Add workflow release-gate", "How can I add a link to workflow release-gate?"} {
		if _, _, matched, _ := requestedDestinationEdit(text); matched {
			t.Errorf("claimed %q", text)
		}
	}
}
