package studio

import (
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestTableFacetMatches(t *testing.T) {
	var all *tableFacet
	if !all.matches(0, nil) {
		t.Fatal("no filter should accept every row")
	}
	f := &tableFacet{table: 1, column: 1, value: "Ready"}
	if !f.matches(1, []string{"Other", "Ready"}) {
		t.Fatal("exact match missed")
	}
	for _, row := range [][]string{nil, {"Ready"}, {"Ready", "Other"}, {"Other", "ready"}, {"Other", " Ready"}, {"Other", "Ready "}, {"Other", "Ready now"}} {
		if f.matches(1, row) {
			t.Errorf("unexpected match %q", row)
		}
	}
	row := []string{"Ready", "Ready"}
	if f.matches(0, row) || f.matches(-1, row) {
		t.Fatal("matched a different table")
	}
	if (&tableFacet{table: -1, value: "Ready"}).matches(-1, row) || (&tableFacet{column: -1}).matches(0, row) {
		t.Fatal("invalid index accepted")
	}
	empty := &tableFacet{}
	if !empty.matches(0, []string{""}) || empty.matches(0, nil) || empty.matches(0, []string{" "}) {
		t.Fatal("empty value differs from missing or blank")
	}
}

func TestTableValues(t *testing.T) {
	table := mod.TableSnapshot{Columns: []string{"State", "State"}, Rows: [][]string{
		{"Other", "Ready"}, nil, {"Other", "ready"}, {"Other", "Ready"}, {"Short"}, {"Other", ""}, {"Other", " Ready"}, {"Other", "世界"}, {"Other", "世界"},
	}}
	want := []string{"Ready", "ready", "", " Ready", "世界"}
	got := tableValues(table, 1)
	if !slices.Equal(got, want) {
		t.Fatalf("values %q want %q", got, want)
	}
	got[0] = "Edited"
	if !slices.Equal(tableValues(table, 1), want) {
		t.Fatal("values aliased input")
	}
	for _, column := range []int{-1, 2, 100} {
		if len(tableValues(table, column)) != 0 {
			t.Fatalf("accepted invalid column %d", column)
		}
	}
	if len(tableValues(mod.TableSnapshot{Rows: [][]string{{"value"}}}, 0)) != 0 {
		t.Fatal("accepted undeclared column")
	}
}
