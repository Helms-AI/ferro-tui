package mod_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestMetricReferences(t *testing.T) {
	root := orderedTabs()
	root.Children[1].Children = append(root.Children[1].Children, mod.Component{Kind: "metrics", Value: "dashboard:release-2"})
	m := tabDraft(t, "Review", mod.Component{Kind: "metrics", Value: "dashboard:work"}, mod.Component{Kind: "navigate", Value: "dashboard:not-a-reference"}, root, mod.Component{Kind: "metrics", Value: "dashboard:work"})
	refs := m.MetricReferences()
	var first string
	for id := range refs {
		first = id
		break
	}
	if first != "work" {
		t.Fatal("missing first reference")
	}
	if got := slices.Collect(refs); !slices.Equal(got, []string{"work", "release-2", "work"}) {
		t.Fatalf("expected repeated raw IDs in display order, got %v", got)
	}
	m.View = []mod.Component{{Kind: "metrics", Value: "workflow:release"}, {Kind: "metrics", Value: "dashboard:private/path"}}
	if got := slices.Collect(m.MetricReferences()); len(got) != 0 {
		t.Fatal("exposed malformed references")
	}
}

func TestReplaceMetricReference(t *testing.T) {
	from := mod.Component{Kind: "metrics", Value: "dashboard:old"}
	to := mod.Component{Kind: "metrics", Value: "dashboard:next"}
	board := func(ref mod.Component, nested bool) mod.Manifest {
		if !nested {
			return tabDraft(t, "Review", ref)
		}
		root := orderedTabs()
		tab := &root.Children[1]
		tab.Children = append(tab.Children, ref, mod.Component{Kind: "navigate", Value: to.Value})
		return tabDraft(t, "Review", root)
	}
	for _, nested := range []bool{false, true} {
		before, after := board(from, nested), board(to, nested)
		var d mod.Draft
		if err := d.Push(before); err != nil {
			t.Fatal(err)
		}
		if err := d.ReplaceMetricReference("old", "next"); err != nil {
			t.Fatal(err)
		}
		if got, _ := d.Current(); d.Revision() != 2 || !reflect.DeepEqual(got, after) {
			t.Error("expected one in-place replacement")
			continue
		}
		if !d.Undo() {
			t.Fatal("missing undo")
		}
		if got, _ := d.Current(); !reflect.DeepEqual(got, before) || !d.Redo() {
			t.Fatal("lost previous version or redo")
		}
		if got, _ := d.Current(); !reflect.DeepEqual(got, after) {
			t.Fatal("redo lost replacement")
		}
	}
}

func TestReplaceMetricReferenceGuards(t *testing.T) {
	ref := mod.Component{Kind: "metrics", Value: "dashboard:old"}
	single := tabDraft(t, "Review", ref)
	group := func(id string) mod.Component {
		return mod.Component{Kind: "group", Children: []mod.Component{{Kind: "metrics", Value: "dashboard:" + id}}}
	}
	for _, tc := range []struct {
		m        mod.Manifest
		from, to string
	}{
		{single, "old", "old"}, {single, "missing", "next"}, {single, "old", "dashboard:private"}, {single, "old", "private/path"}, {single, "Private", "next"},
		{tabDraft(t, "Review", ref, group("old")), "old", "next"},
		{tabDraft(t, "Review", ref, group("next")), "old", "next"},
		{draftForm("Report"), "old", "next"},
	} {
		var d mod.Draft
		if d.Push(tc.m) != nil || d.Push(draftForm("Future")) != nil || !d.Undo() {
			t.Fatal("fixture")
		}
		if err := d.ReplaceMetricReference(tc.from, tc.to); err == nil || strings.Contains(strings.ToLower(err.Error()), "private") {
			t.Error("expected safe failure")
		}
		if got, _ := d.Current(); !reflect.DeepEqual(got, tc.m) || d.Revision() != 3 || !d.Redo() {
			t.Fatal("changed history on failure")
		}
	}
}
