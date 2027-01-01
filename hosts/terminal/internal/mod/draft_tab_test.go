package mod_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func tabDraft(t *testing.T, title string, nodes ...mod.Component) mod.Manifest {
	t.Helper()
	m, err := mod.Dashboard(title, nodes)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestDraftComposeTabs(t *testing.T) {
	templates, err := mod.DashboardTemplates()
	if err != nil {
		t.Fatal(err)
	}
	source := savedSectionSource(t)
	pack, err := mod.NewDashboardSections([]mod.Manifest{source})
	if err != nil {
		t.Fatal(err)
	}
	source.View[0].Children[0].Label = "changed"
	for _, kind := range []string{"bundled", "saved", "pack"} {
		t.Run(kind, func(t *testing.T) {
			initial := tabDraft(t, "Release", mod.Component{Kind: "text", Value: "Review"}, mod.Component{Kind: "button", Action: "build"})
			var d mod.Draft
			if err := d.Push(initial); err != nil {
				t.Fatal(err)
			}
			incoming := savedSectionSource(t)
			var err error
			switch kind {
			case "bundled":
				incoming = templates[0]
				err = d.AddDashboardTab(" project PULSE ")
			case "saved":
				err = d.AddSavedTab(incoming)
			case "pack":
				err = d.AddPackTab(pack, " HEALTH ")
			}
			if err != nil {
				t.Fatal(err)
			}
			root := mod.Component{Kind: "tabs", Children: []mod.Component{
				{Kind: "group", Label: initial.Title, Children: initial.View},
				{Kind: "group", Label: incoming.Title, Children: incoming.View},
			}}
			want := tabDraft(t, initial.Title, root)
			incoming.View[0].Children[0].Label = "caller edit"
			check := func(expected mod.Manifest, rev uint64) {
				t.Helper()
				if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, expected) || d.Revision() != rev {
					t.Fatal("unexpected composition", rev)
				}
			}
			check(want, 2)
			if err := d.AddDashboardTab("Tool Readiness"); err != nil {
				t.Fatal(err)
			}
			root = want.View[0]
			root.Children = append(root.Children, mod.Component{Kind: "group", Label: templates[1].Title, Children: templates[1].View})
			third := tabDraft(t, initial.Title, root)
			check(third, 3)
			if !d.Undo() {
				t.Fatal("missing append undo")
			}
			check(want, 4)
			if !d.Undo() {
				t.Fatal("missing wrap undo")
			}
			check(initial, 5)
			if !d.Redo() || !d.Redo() {
				t.Fatal("missing redo")
			}
			check(third, 7)
		})
	}
}

func TestDraftTabMixedRoots(t *testing.T) {
	initial := tabDraft(t, "Release", dashboardView()...)
	var d mod.Draft
	if d.Push(initial) != nil || d.AddDashboardTab("Project Pulse") != nil {
		t.Fatal("mixed root composition failed")
	}
	got, _ := d.Current()
	if len(got.View) != 1 || got.View[0].Kind != "tabs" || len(got.View[0].Children) != 2 || !reflect.DeepEqual(got.View[0].Children[0].Children, initial.View) {
		t.Fatal("mixed root layout changed")
	}
}

func TestDraftTabGuards(t *testing.T) {
	text := mod.Component{Kind: "text", Value: "Review"}
	group := func(label string) mod.Component {
		return mod.Component{Kind: "group", Label: label, Children: []mod.Component{text}}
	}
	tabs := func(label string, count int) mod.Component {
		n := mod.Component{Kind: "tabs"}
		for i := range count {
			child := group(fmt.Sprintf("%s%d", label, i))
			child.Shortcut = string(rune('a' + i))
			n.Children = append(n.Children, child)
		}
		return n
	}
	initial := tabDraft(t, "Start", text)
	incoming := tabDraft(t, "Release", text)
	bad := tabDraft(t, "Invalid", text)
	bad.Commands[0].Action = "exec"
	full := make([]mod.Component, mod.DashboardCapabilities().MaxComponents-2)
	for i := range full {
		full[i] = text
	}
	deep := text
	for i := 1; i < mod.DashboardCapabilities().MaxDepth; i++ {
		deep = mod.Component{Kind: "group", Children: []mod.Component{deep}}
	}
	link := mod.Component{Kind: "navigate", Value: "workflow:review"}
	for _, tc := range []struct {
		name           string
		before, source mod.Manifest
	}{
		{"form", draftForm("Form"), incoming},
		{"source form", initial, draftForm("Form")},
		{"invalid commands", initial, bad},
		{"self", initial, tabDraft(t, " start ", text)},
		{"duplicate tab", tabDraft(t, "Start", group(" RELEASE ")), incoming},
		{"ambiguous source", initial, tabDraft(t, "Release", group(" release "))},
		{"ambiguous wrap", tabDraft(t, "Start", group(" START ")), incoming},
		{"shared group", tabDraft(t, "Start", group("Tests")), tabDraft(t, "Release", group("tests"))},
		{"shortcut", tabDraft(t, "Start", tabs("Report", 1)), tabDraft(t, "Release", tabs("Review", 1))},
		{"duplicate link", tabDraft(t, "Start", link), tabDraft(t, "Release", link)},
		{"eight tabs", tabDraft(t, "Start", tabs("Report", 8)), incoming},
		{"depth", tabDraft(t, "Start", deep), incoming},
		{"components", tabDraft(t, "Start", full...), incoming},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			if d.Push(tc.before) != nil || d.Push(draftForm("Future")) != nil || !d.Undo() {
				t.Fatal("invalid history")
			}
			if err := d.AddSavedTab(tc.source); err == nil {
				t.Fatal("accepted invalid tab")
			}
			if got, _ := d.Current(); !reflect.DeepEqual(got, tc.before) || d.Revision() != 3 || !d.Redo() {
				t.Fatal("lost original or redo")
			}
		})
	}
	var d mod.Draft
	if d.AddSavedTab(incoming) == nil || d.Push(initial) != nil {
		t.Fatal("missing draft guard")
	}
	for _, err := range []error{d.AddDashboardTab("unknown private"), d.AddPackTab(mod.DashboardSections{}, "unknown private")} {
		if err == nil || strings.Contains(err.Error(), "private") || d.Revision() != 1 {
			t.Fatal("invalid title lookup", err)
		}
	}
}
