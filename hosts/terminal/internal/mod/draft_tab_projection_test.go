package mod_test

import (
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardTabProjection(t *testing.T) {
	root := orderedTabs()
	root.Children[0].Children = append(root.Children[0].Children, mod.Component{Kind: "navigate", Value: "dashboard:pulse"})
	before := tabDraft(t, "Review", root)
	var d mod.Draft
	if err := d.Push(before); err != nil {
		t.Fatal(err)
	}
	projection := mod.Component{Kind: "metrics", Value: "dashboard:pulse"}
	if err := d.AddToDashboardTab("Test", projection); err != nil {
		t.Fatal(err)
	}
	root.Children[1].Children = append(root.Children[1].Children, projection)
	want := tabDraft(t, "Review", root)
	if got, _ := d.Current(); !reflect.DeepEqual(got, want) || d.Revision() != 2 || !d.Undo() {
		t.Fatal("projection did not create one isolated tab edit")
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, before) || !d.Redo() {
		t.Fatal("lost previous tab contents or redo")
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, want) {
		t.Fatal("redo lost projection")
	}
}

func TestDashboardTabProjectionGuards(t *testing.T) {
	root := orderedTabs()
	hidden := mod.Component{Kind: "metrics", Value: "dashboard:hidden"}
	root.Children[2].Children = append(root.Children[2].Children, mod.Component{Kind: "group", Children: []mod.Component{hidden}})
	var d mod.Draft
	if err := d.Push(tabDraft(t, "Review", root)); err != nil {
		t.Fatal(err)
	}
	if err := d.Rename("Next"); err != nil || !d.Undo() {
		t.Fatal("expected pending redo", err)
	}
	before, _ := d.Current()
	revision := d.Revision()
	for _, c := range []mod.Component{
		hidden,
		{Kind: "metrics", Value: "workflow:brief"},
		{Kind: "metrics", Value: "dashboard:../private"},
		{Kind: "metrics", Value: "dashboard:pulse", Action: "test"},
		{Kind: "metrics", Value: "dashboard:pulse", Label: "custom"},
	} {
		if err := d.AddToDashboardTab("Test", c); err == nil {
			t.Fatalf("accepted invalid projection %+v", c)
		}
		if got, _ := d.Current(); !reflect.DeepEqual(got, before) || d.Revision() != revision {
			t.Fatal("failed edit changed history")
		}
	}
	if !d.Redo() {
		t.Fatal("lost redo after rejected edit")
	}
}
