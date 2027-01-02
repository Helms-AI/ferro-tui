package mod_test

import (
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestStarterTabs(t *testing.T) {
	for _, names := range [][]string{
		{"Git dashboard", "Agent monitor"},
		{"agent-monitor", "Git DASHBOARD", "tool-readiness", "Test monitor"},
	} {
		t.Run(names[0], func(t *testing.T) {
			req := mod.StarterTabsRequest{Title: "Team desk", Templates: names}
			draft, err := mod.StarterTabs(req)
			if err != nil {
				t.Fatal(err)
			}
			var groups []mod.Component
			for _, name := range names {
				m, err := mod.BundledDraft(mod.StarterRequest{SchemaVersion: 2, Template: name})
				if err != nil {
					t.Fatal(err)
				}
				groups = append(groups, mod.Component{Kind: "group", Label: m.Title, Children: m.View})
			}
			want := tabDraft(t, req.Title, mod.Component{Kind: "tabs", Children: groups})
			if got, ok := draft.Current(); !ok || !reflect.DeepEqual(got, want) || draft.Revision() != 2 || draft.UndoDepth() != 1 {
				t.Fatal("expected a single composition preserving bundled labels and order")
			}
			if !draft.Undo() {
				t.Fatal("missing undo")
			}
			base := tabDraft(t, req.Title, groups[0].Children...)
			if got, ok := draft.Current(); !ok || !reflect.DeepEqual(got, base) || draft.Undo() {
				t.Fatal("undo should restore only the named base draft")
			}
			if !draft.Redo() {
				t.Fatal("missing redo")
			}
			if got, _ := draft.Current(); !reflect.DeepEqual(got, want) {
				t.Fatal("redo changed the tab composition")
			}
		})
	}
}

func TestStarterTabsRejectPartialHistory(t *testing.T) {
	for _, req := range []mod.StarterTabsRequest{
		{Title: "Desk"},
		{Title: "Desk", Templates: []string{"agent-monitor"}},
		{Title: "Desk", Templates: []string{"agent-monitor", "git-dashboard", "tool-readiness", "project-pulse", "test-monitor"}},
		{Title: "Desk", Templates: []string{"Git dashboard", "git-dashboard"}},
		{Title: "Desk", Templates: []string{"Git dashboard", "greeting"}},
		{Title: "Desk", Templates: []string{"Git dashboard", "Agent"}},
		{Title: "Desk", Templates: []string{"Test monitor", "Git dashboard", "Project explorer"}},
		{Title: " ", Templates: []string{"Git dashboard", "Agent monitor"}},
	} {
		draft, err := mod.StarterTabs(req)
		if _, ok := draft.Current(); err == nil || ok || draft.Revision() != 0 || draft.Redo() || draft.Undo() {
			t.Errorf("invalid batch returned a partial history for %+v", req)
		}
	}
}
