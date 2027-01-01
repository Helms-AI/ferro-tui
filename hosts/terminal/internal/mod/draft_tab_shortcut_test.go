package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestSetDashboardTabShortcut(t *testing.T) {
	var d mod.Draft
	if err := d.Push(tabDraft(t, "Review", orderedTabs())); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"a", "", "z"} {
		before, _ := d.Current()
		rev := d.Revision()
		if err := d.SetDashboardTabShortcut("  teST ", key); err != nil {
			t.Fatal(err)
		}
		want := orderedTabs()
		want.Children[1].Shortcut = key
		expected := tabDraft(t, "Review", want)
		if got, _ := d.Current(); !reflect.DeepEqual(got, expected) || d.Revision() != rev+1 {
			t.Fatal("shortcut edit changed siblings, actions or history")
		}
		if !d.Undo() {
			t.Fatal("missing undo")
		}
		if got, _ := d.Current(); !reflect.DeepEqual(got, before) || !d.Redo() {
			t.Fatal("lost previous shortcut or redo")
		}
		if got, _ := d.Current(); !reflect.DeepEqual(got, expected) {
			t.Fatal("redo changed shortcut")
		}
	}
}

func TestSetDashboardTabShortcutRejects(t *testing.T) {
	root := orderedTabs()
	root.Children[0].Children = append(root.Children[0].Children, mod.Component{Kind: "tabs", Children: []mod.Component{
		{Kind: "group", Label: "Nested", Shortcut: "n", Children: []mod.Component{{Kind: "text", Value: "Steps"}}},
	}})
	root.Children[2].Shortcut = ""
	before := tabDraft(t, "Review", root)
	var d mod.Draft
	if d.SetDashboardTabShortcut("Test", "x") == nil || d.Revision() != 0 {
		t.Fatal("missing preview accepted")
	}
	if d.Push(before) != nil || d.Push(draftForm("Later")) != nil || !d.Undo() {
		t.Fatal("invalid history")
	}
	for _, tc := range []struct{ title, key string }{
		{"Test", "t"}, {"Test", "c"}, {"Test", "n"}, {"Test", "A"}, {"Test", "é"}, {"Test", " x"}, {"Test", "x "}, {"Test", "0"}, {"Test", "private"}, {"Build", ""}, {"private", "x"}, {"Nested", "x"},
	} {
		if err := d.SetDashboardTabShortcut(tc.title, tc.key); err == nil || strings.Contains(err.Error(), "private") {
			t.Errorf("expected safe rejection of %q %q", tc.title, tc.key)
		}
	}
	if got, _ := d.Current(); d.Revision() != 3 || !reflect.DeepEqual(got, before) || !d.Redo() {
		t.Fatal("failed edits changed history")
	}
	if d.SetDashboardTabShortcut("Test", "x") == nil {
		t.Fatal("form accepted")
	}
	root.Children[2].Label = " TEST "
	if err := d.Push(tabDraft(t, "Duplicate", root)); err != nil {
		t.Fatal(err)
	}
	if d.SetDashboardTabShortcut("Test", "x") == nil {
		t.Fatal("ambiguous tab accepted")
	}
}
