package mod_test

import (
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDraftSectionDuplicateNavigation(t *testing.T) {
	workflow := mod.Component{Kind: "navigate", Value: "workflow:review"}
	paused := mod.Component{Kind: "navigate", Value: "mods.paused"}
	saved := mod.Component{Kind: "navigate", Value: "dashboards.saved"}
	nested := func(link mod.Component) mod.Component {
		return mod.Component{Kind: "tabs", Children: []mod.Component{
			{Kind: "group", Label: "Home", Children: []mod.Component{{Kind: "button", Action: "test"}}},
			{Kind: "group", Label: "Library", Children: []mod.Component{link}},
		}}
	}
	for _, tc := range []struct {
		name     string
		existing mod.Component
		incoming []mod.Component
		label    string
	}{
		{"workflow", nested(workflow), []mod.Component{nested(workflow)}, "Workflow · review"},
		{"inside workflow source", saved, []mod.Component{workflow, nested(workflow)}, "Workflow · review"},
		{"bundled", nested(paused), nil, "Paused Mods"},
		{"saved", nested(saved), []mod.Component{nested(saved)}, "Saved dashboards"},
		{"inside source", saved, []mod.Component{paused, nested(paused)}, "Paused Mods"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := removalPreview(t, []mod.Component{tc.existing})
			var d mod.Draft
			future := draftForm("Later")
			if d.Push(initial) != nil || d.Push(future) != nil || !d.Undo() {
				t.Fatal("invalid history fixture")
			}
			var err error
			if tc.incoming == nil {
				err = d.AddDashboardSection("Mod health")
			} else {
				source, buildErr := mod.Dashboard("Private", tc.incoming)
				if buildErr != nil {
					t.Fatal(buildErr)
				}
				err = d.AddSavedSection(source)
			}
			if err == nil || err.Error() != "Duplicate link to "+tc.label+" · keep only one" {
				t.Fatalf("expected duplicate link guidance, got %v", err)
			}
			if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, initial) || d.Revision() != 3 || !d.Redo() {
				t.Fatal("rejection changed history")
			}
			if got, _ := d.Current(); !reflect.DeepEqual(got, future) {
				t.Fatal("redo changed")
			}
		})
	}
}

func TestDraftSectionKeepsExistingDuplicateNavigation(t *testing.T) {
	saved := mod.Component{Kind: "navigate", Value: "dashboards.saved"}
	initial := removalPreview(t, []mod.Component{saved, saved, {Kind: "button", Action: "build"}, {Kind: "text", Value: "mods.paused"}})
	var d mod.Draft
	if err := d.Push(initial); err != nil {
		t.Fatal(err)
	}
	if err := d.AddDashboardSection("Mod health"); err != nil {
		t.Fatal(err)
	}
	got, ok := d.Current()
	if !ok || len(got.View) != 5 || !reflect.DeepEqual(got.View[:4], initial.View) || !reflect.DeepEqual(got.Commands, initial.Commands) || mod.Validate(got) != nil {
		t.Fatal("unrelated links or actions changed")
	}
	if err := d.RemoveDashboardDestination(mod.DestinationPausedMods); err != nil {
		t.Fatal(err)
	}
}

func TestLauncherConflictsFollowIncomingOrder(t *testing.T) {
	initial := removalPreview(t, []mod.Component{
		{Kind: "navigate", Value: "dashboards.saved"},
		{Kind: "navigate", Value: "themes.preview"},
		{Kind: "navigate", Value: "layouts.saved"},
	})
	var draft mod.Draft
	future := draftForm("Later")
	if draft.Push(initial) != nil || draft.Push(future) != nil || !draft.Undo() {
		t.Fatal("invalid history fixture")
	}
	err := draft.AddDashboardSection("Workspace launcher")
	if err == nil || err.Error() != "Duplicate link to Saved layouts · keep only one" {
		t.Errorf("expected the first conflict in launcher order, got %v", err)
	}
	if got, ok := draft.Current(); !ok || !reflect.DeepEqual(got, initial) || draft.Revision() != 3 || !draft.Redo() {
		t.Fatal("rejection changed history")
	}
	if got, _ := draft.Current(); !reflect.DeepEqual(got, future) {
		t.Fatal("rejection changed the next draft")
	}
}
