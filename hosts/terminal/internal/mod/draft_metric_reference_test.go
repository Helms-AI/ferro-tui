package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDraftMetricReference(t *testing.T) {
	ref := mod.Component{Kind: "metrics", Value: "dashboard:project-pulse"}
	link := mod.Component{Kind: "navigate", Value: ref.Value}
	tabs := orderedTabs()
	first := &tabs.Children[0]
	first.Children = append(first.Children, ref)
	for _, tc := range []struct {
		name          string
		before, after mod.Manifest
	}{
		{"root", tabDraft(t, "Review", link), tabDraft(t, "Review", link, ref)},
		{"tabs", tabDraft(t, "Review", orderedTabs()), tabDraft(t, "Review", tabs)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			if err := d.Push(tc.before); err != nil {
				t.Fatal(err)
			}
			if err := d.AddMetricReference("project-pulse"); err != nil {
				t.Fatal(err)
			}
			if got, _ := d.Current(); d.Revision() != 2 || !reflect.DeepEqual(got, tc.after) {
				t.Fatal("expected one reference without changing layout, commands or links")
			}
			if err := d.RemoveMetricReference("project-pulse"); err != nil {
				t.Fatal(err)
			}
			if got, _ := d.Current(); d.Revision() != 3 || !reflect.DeepEqual(got, tc.before) {
				t.Fatal("did not restore original structure")
			}
			if !d.Undo() {
				t.Fatal("missing undo")
			}
			if got, _ := d.Current(); !reflect.DeepEqual(got, tc.after) || !d.Redo() {
				t.Fatal("lost reference or redo")
			}
			if got, _ := d.Current(); !reflect.DeepEqual(got, tc.before) {
				t.Fatal("incorrect redo")
			}
		})
	}
}

func TestDraftMetricReferenceGuards(t *testing.T) {
	const key = "release"
	ref := mod.Component{Kind: "metrics", Value: "dashboard:" + key}
	root := orderedTabs()
	root.Children[2].Children = append(root.Children[2].Children, ref)
	nested := tabDraft(t, "Board", root)
	var d mod.Draft
	if d.AddMetricReference(key) == nil || d.RemoveMetricReference(key) == nil {
		t.Fatal("accepted empty draft")
	}
	reject := func(m mod.Manifest, id string, add bool) {
		t.Helper()
		var d mod.Draft
		if d.Push(m) != nil || d.Push(draftForm("Future")) != nil || !d.Undo() {
			t.Fatal("fixture")
		}
		edit := d.RemoveMetricReference
		if add {
			edit = d.AddMetricReference
		}
		if err := edit(id); err == nil || strings.Contains(err.Error(), "private") {
			t.Fatalf("unsafe rejection for %q, add=%t", id, add)
		}
		if got, _ := d.Current(); d.Revision() != 3 || !reflect.DeepEqual(got, m) || !d.Redo() {
			t.Fatal("rejection mutated draft or history")
		}
	}
	for _, add := range []bool{false, true} {
		for _, id := range []string{"", "dashboard:private", "private/path", " private", "Private", strings.Repeat("x", 49)} {
			reject(nested, id, add)
		}
		reject(draftForm("Report"), key, add)
		reject(tabDraft(t, "Board", root, ref), key, add)
	}
	reject(nested, key, true)
	reject(nested, "absent", false)
	reject(tabDraft(t, "Board", ref), key, false)
	reject(tabDraft(t, "Board", mod.Component{Kind: "group", Children: []mod.Component{ref}}, orderedTabs()), key, false)
	reject(tabDraft(t, "Board", ref, ref, ref, ref), "other", true)
	if err := d.Push(nested); err != nil {
		t.Fatal(err)
	}
	if err := d.RemoveMetricReference(key); err != nil {
		t.Fatal(err)
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, tabDraft(t, "Board", orderedTabs())) {
		t.Fatal("did not remove from inactive tab")
	}
}
