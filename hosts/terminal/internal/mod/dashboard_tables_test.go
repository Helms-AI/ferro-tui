package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardTables(t *testing.T) {
	first := mod.Component{Kind: "table", Label: "Checks", Columns: []string{"Name", "Result"}, Rows: [][]string{{"Unit", "Ready"}, {"日本語", ""}}}
	second := mod.Component{Kind: "table", Columns: []string{"Owner"}, Rows: [][]string{{"Team"}}}
	last := mod.Component{Kind: "table", Label: "Checks", Columns: []string{"Review"}, Rows: [][]string{{"Pending"}}}
	tabs := orderedTabs()
	tabs.Children[0].Children = append(tabs.Children[0].Children, mod.Component{Kind: "list", Rows: [][]string{{"private"}}})
	tabs.Children[2].Children = append(tabs.Children[2].Children, mod.Component{Kind: "group", Children: []mod.Component{second}})
	board := tabDraft(t, "Review", first, tabs, last)
	want := []mod.TableSnapshot{
		{Label: first.Label, Columns: first.Columns, Rows: first.Rows},
		{Label: second.Label, Columns: second.Columns, Rows: second.Rows},
		{Label: last.Label, Columns: last.Columns, Rows: last.Rows},
	}
	got, err := board.DashboardTables()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("wrong table order or content: %v %v", got, err)
	}
	got[0].Columns[0] = "Changed"
	got[0].Rows[0][1] = "Changed"
	got[0].Rows[1] = nil
	got[1].Rows[0][0] = "Changed"
	again, err := board.DashboardTables()
	if err != nil || !reflect.DeepEqual(again, want) {
		t.Fatal("table snapshots retained shared data", err)
	}
}

func TestDashboardTablesEmptyAndInvalid(t *testing.T) {
	if rows, err := tabDraft(t, "No tables", orderedTabs()).DashboardTables(); err != nil || len(rows) != 0 {
		t.Fatal("dashboard without tables rejected", err)
	}
	table := taskTable([]string{"private", "Done"})
	malformed := tabDraft(t, "Review", table, table)
	malformed.View[1].Rows[0] = []string{"private"}
	wrongCommands := tabDraft(t, "Review", table)
	wrongCommands.Commands[0].Action = "private"
	for _, m := range []mod.Manifest{draftForm("private"), malformed, wrongCommands} {
		if got, err := m.DashboardTables(); got != nil || err == nil || strings.Contains(err.Error(), "private") {
			t.Fatalf("unsafe or partial result: %v %v", got, err)
		}
	}
}
