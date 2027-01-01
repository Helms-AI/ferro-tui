package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func releaseTable() mod.TableSnapshot {
	return mod.TableSnapshot{Label: "Releases", Columns: []string{"Branch", "Owner"}, Rows: [][]string{{"main", "Team"}, {"run tests", ""}}}
}

func TestSearchableTable(t *testing.T) {
	source := releaseTable()
	got, err := mod.SearchableTable(source)
	if err != nil {
		t.Fatal(err)
	}
	source.Columns[0] = "Changed"
	source.Rows[0][0] = "Changed"
	source.Rows[1] = nil
	want := tabDraft(t, "Releases", mod.Component{Kind: "navigate", Value: "tables.local"}, mod.Component{Kind: "table", Label: "Releases", Columns: []string{"Branch", "Owner"}, Rows: [][]string{{"main", "Team"}, {"run tests", ""}}})
	if !reflect.DeepEqual(got, want) || len(got.Commands) != 1 || got.Commands[0].Action != "render" {
		t.Fatal("expected independent render-only search dashboard", got)
	}
}

func TestAddSearchableTable(t *testing.T) {
	link := mod.Component{Kind: "navigate", Value: "tables.local"}
	for _, reuse := range []bool{false, true} {
		root := orderedTabs()
		if reuse {
			root.Children[2].Children = append(root.Children[2].Children, link)
		}
		before := tabDraft(t, "Release", root)
		var d mod.Draft
		if err := d.Push(before); err != nil {
			t.Fatal(err)
		}
		source := releaseTable()
		if err := d.AddSearchableTable(source); err != nil {
			t.Fatal(err)
		}
		first := &root.Children[0]
		if !reuse {
			first.Children = append(first.Children, link)
		}
		first.Children = append(first.Children, mod.Component{Kind: "table", Label: source.Label, Columns: source.Columns, Rows: source.Rows})
		want := tabDraft(t, "Release", root)
		source.Rows[0][0] = "Changed"
		source.Columns[0] = "Changed"
		if got, _ := d.Current(); d.Revision() != 2 || !reflect.DeepEqual(got, want) {
			t.Fatal("lost commands, tabs or link reuse", got)
		}
		if !d.Undo() {
			t.Fatal("missing undo")
		}
		if got, _ := d.Current(); !reflect.DeepEqual(got, before) || !d.Redo() {
			t.Fatal("lost prior layout or redo")
		}
		if got, _ := d.Current(); !reflect.DeepEqual(got, want) {
			t.Fatal("redo changed table")
		}
	}
}

func TestSearchableTableGuards(t *testing.T) {
	var d mod.Draft
	if d.AddSearchableTable(releaseTable()) == nil {
		t.Error("missing preview accepted")
	}
	before := tabDraft(t, "Review", mod.Component{Kind: "group", Children: []mod.Component{{Kind: "table", Label: " RELEASES ", Columns: []string{"Name"}, Rows: [][]string{{"Other"}}}}})
	if d.Push(before) != nil || d.Push(draftForm("Later")) != nil || !d.Undo() {
		t.Fatal("invalid history")
	}
	if d.AddSearchableTable(releaseTable()) == nil {
		t.Error("nested duplicate accepted")
	}
	for _, change := range []func(*mod.TableSnapshot){
		func(s *mod.TableSnapshot) { s.Label = "" },
		func(s *mod.TableSnapshot) { s.Label = "private\n" },
		func(s *mod.TableSnapshot) { s.Rows = nil },
		func(s *mod.TableSnapshot) { s.Rows[1] = []string{"private"} },
		func(s *mod.TableSnapshot) { s.Columns[1] = " " },
		func(s *mod.TableSnapshot) { s.Rows[0][0] = strings.Repeat("x", 161) },
	} {
		source := releaseTable()
		source.Label = "New"
		change(&source)
		if got, err := mod.SearchableTable(source); err == nil || strings.Contains(err.Error(), "private") || !reflect.DeepEqual(got, mod.Manifest{}) {
			t.Error("invalid table returned data", err)
		}
		if err := d.AddSearchableTable(source); err == nil || strings.Contains(err.Error(), "private") {
			t.Error("invalid edit accepted", err)
		}
	}
	if got, _ := d.Current(); d.Revision() != 3 || !reflect.DeepEqual(got, before) || !d.Redo() {
		t.Fatal("failed edits changed history")
	}
	if d.AddSearchableTable(releaseTable()) == nil {
		t.Error("form accepted")
	}
}

func TestAddSearchableTableRoot(t *testing.T) {
	var d mod.Draft
	note := mod.Component{Kind: "text", Value: "Release"}
	if err := d.Push(tabDraft(t, "Review", note)); err != nil {
		t.Fatal(err)
	}
	if err := d.AddSearchableTable(releaseTable()); err != nil {
		t.Fatal(err)
	}
	got, _ := d.Current()
	if len(got.View) != 3 || got.View[0].Value != "Release" || got.View[1].Value != "tables.local" || got.View[2].Label != "Releases" {
		t.Fatal("search and table must follow existing view")
	}
	nodes := make([]mod.Component, mod.DashboardCapabilities().MaxComponents-1)
	for i := range nodes {
		nodes[i] = note
	}
	full := tabDraft(t, "Review", nodes...)
	if err := d.Push(full); err != nil {
		t.Fatal(err)
	}
	if d.AddSearchableTable(releaseTable()) == nil {
		t.Fatal("component limit exceeded")
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, full) {
		t.Fatal("partial link left after failed append")
	}
}
