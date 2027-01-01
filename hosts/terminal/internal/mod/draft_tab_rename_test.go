package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRenameDashboardTab(t *testing.T) {
	var d mod.Draft
	before := tabDraft(t, "Review", orderedTabs())
	if err := d.Push(before); err != nil {
		t.Fatal(err)
	}
	root := orderedTabs()
	root.Children[1].Label = strings.Repeat("é", 40)
	want := tabDraft(t, "Review", root)
	if err := d.RenameDashboardTab("  teST ", root.Children[1].Label); err != nil {
		t.Fatal(err)
	}
	if got, _ := d.Current(); d.Revision() != 2 || !reflect.DeepEqual(got, want) {
		t.Fatal("rename changed shortcuts, commands, content or siblings")
	}
	if !d.Undo() {
		t.Fatal("missing undo")
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, before) || !d.Redo() {
		t.Fatal("lost original or redo")
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, want) {
		t.Fatal("redo changed content")
	}
}

func TestRenameDashboardTabGuards(t *testing.T) {
	var d mod.Draft
	if d.RenameDashboardTab("Test", "QA") == nil || d.Revision() != 0 {
		t.Fatal("missing preview accepted")
	}
	root := orderedTabs()
	root.Children[0].Children = append(root.Children[0].Children, mod.Component{Kind: "group", Label: "Nested", Children: []mod.Component{{Kind: "text", Value: "Summary"}}})
	before := tabDraft(t, "Review", root)
	if d.Push(before) != nil || d.Push(draftForm("Later")) != nil || !d.Undo() {
		t.Fatal("invalid history")
	}
	for _, next := range []string{"Test", "", "  ", "nested", " CHECK ", "private\t", "private\n", "private\u202e", "private\xff", strings.Repeat("é", 41)} {
		if err := d.RenameDashboardTab("Test", next); err == nil || strings.Contains(err.Error(), "private") {
			t.Errorf("expected safe rejection of %q", next)
		}
	}
	for _, source := range []string{"private", "Nested"} {
		if err := d.RenameDashboardTab(source, "QA"); err == nil || strings.Contains(err.Error(), "private") {
			t.Errorf("invalid source %q", source)
		}
	}
	if got, _ := d.Current(); d.Revision() != 3 || !reflect.DeepEqual(got, before) || !d.Redo() {
		t.Fatal("failed rename changed history")
	}
	if d.RenameDashboardTab("Test", "QA") == nil {
		t.Fatal("form accepted")
	}
	root.Children[2].Label = " TEST "
	if err := d.Push(tabDraft(t, "Review", root)); err != nil {
		t.Fatal(err)
	}
	if d.RenameDashboardTab("Test", "QA") == nil {
		t.Fatal("ambiguous tab accepted")
	}
}
