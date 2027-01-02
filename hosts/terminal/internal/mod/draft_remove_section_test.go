package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDraftRemoveDashboardSection(t *testing.T) {
	view := dashboardView()
	view[0].Children[0].Shortcut = "s"
	view[0].Children[1].Shortcut = "r"
	view = append(view, mod.Component{Kind: "text", Label: "Report", Value: "Keep"})
	before := removalPreview(t, view)
	var d mod.Draft
	if err := d.Push(before); err != nil {
		t.Fatal(err)
	}
	if err := d.RemoveDashboardSection("  REport "); err != nil {
		t.Fatal(err)
	}
	view[0].Children = view[0].Children[:1]
	after := removalPreview(t, view)
	check := func(want mod.Manifest, rev uint64) {
		t.Helper()
		if got, ok := d.Current(); !ok || d.Revision() != rev || !reflect.DeepEqual(got, want) {
			t.Fatalf("wrong preview at revision %d: %+v", rev, got)
		}
	}
	check(after, 2)
	if !d.Undo() {
		t.Fatal("missing undo")
	}
	check(before, 3)
	if !d.Redo() {
		t.Fatal("missing redo")
	}
	check(after, 4)
}

func TestDraftRemoveSectionLastButton(t *testing.T) {
	base := removalPreview(t, []mod.Component{{Kind: "navigate", Value: "dashboards.saved"}})
	var d mod.Draft
	if err := d.Push(base); err != nil {
		t.Fatal(err)
	}
	if err := d.AddDashboardSection("Quality Checks"); err != nil {
		t.Fatal(err)
	}
	if err := d.RemoveDashboardSection("Quality Checks"); err != nil {
		t.Fatal(err)
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, base) {
		t.Fatal("last action removal did not restore render fallback")
	}
}

func TestDraftRemoveSectionGuards(t *testing.T) {
	var empty mod.Draft
	if empty.RemoveDashboardSection("Status") == nil || empty.Revision() != 0 {
		t.Fatal("missing dashboard accepted")
	}
	section := mod.Component{Kind: "group", Label: "Private", Children: []mod.Component{{Kind: "text", Value: "Keep"}}}
	sibling := mod.Component{Kind: "text", Label: "Private", Value: "Keep"}
	nested := mod.Component{Kind: "group", Children: []mod.Component{section}}
	duplicate := section
	duplicate.Label = " PRIVATE "
	for _, tc := range []struct {
		name   string
		before mod.Manifest
		title  string
	}{
		{"form", draftForm("Form"), "Private"},
		{"unnamed", removalPreview(t, []mod.Component{nested, sibling}), "  "},
		{"missing", removalPreview(t, []mod.Component{sibling}), "Private"},
		{"ambiguous", removalPreview(t, []mod.Component{nested, duplicate}), "Private"},
		{"last root", removalPreview(t, []mod.Component{section}), "Private"},
		{"last group child", removalPreview(t, []mod.Component{nested, sibling}), "Private"},
		{"last tab", removalPreview(t, []mod.Component{{Kind: "tabs", Children: []mod.Component{section}}, sibling}), "Private"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			future := draftForm("Later")
			if d.Push(tc.before) != nil || d.Push(future) != nil || !d.Undo() {
				t.Fatal("invalid fixture")
			}
			err := d.RemoveDashboardSection(tc.title)
			if err == nil || strings.Contains(strings.ToLower(err.Error()), "private") || len(err.Error()) > 96 {
				t.Fatalf("expected safe refusal, got %v", err)
			}
			if got, _ := d.Current(); !reflect.DeepEqual(got, tc.before) || d.Revision() != 3 || !d.Redo() {
				t.Fatal("rejection changed history")
			}
			if got, _ := d.Current(); !reflect.DeepEqual(got, future) {
				t.Fatal("redo changed")
			}
		})
	}
}
