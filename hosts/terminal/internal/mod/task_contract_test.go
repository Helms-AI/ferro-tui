package mod_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestTaskCapabilities(t *testing.T) {
	expected := mod.TaskContract{Version: 1, DashboardSchema: 2, Table: "Tasks", Columns: []string{"Task", "Status"}, MaxRows: 32, Views: []mod.TaskView{
		{Destination: "tasks.local", Label: "Project tasks", Statuses: []string{"To do", "In progress", "Done"}},
		{Destination: "tasks.open", Label: "Open tasks", Statuses: []string{"To do", "In progress"}},
		{Destination: "tasks.active", Label: "Active tasks", Statuses: []string{"In progress"}},
		{Destination: "tasks.pending", Label: "Pending tasks", Statuses: []string{"To do"}},
		{Destination: "tasks.completed", Label: "Completed tasks", Statuses: []string{"Done"}},
	}}
	c := mod.TaskCapabilities()
	if !reflect.DeepEqual(c, expected) {
		t.Fatalf("unexpected contract %+v", c)
	}
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		Version int      `json:"version"`
		Schema  int      `json:"dashboard_schema"`
		Table   string   `json:"table"`
		Columns []string `json:"columns"`
		Limit   int      `json:"max_rows"`
		Views   []struct {
			ID       string   `json:"destination"`
			Label    string   `json:"label"`
			Statuses []string `json:"statuses"`
		} `json:"views"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil || wire.Version != 1 || wire.Schema != 2 || wire.Table != c.Table || !slices.Equal(wire.Columns, c.Columns) || wire.Limit != c.MaxRows || len(wire.Views) != len(c.Views) {
		t.Fatal("unexpected JSON", string(raw), err)
	}
	for i, v := range c.Views {
		if w := wire.Views[i]; w.ID != string(v.Destination) || w.Label != v.Label || !slices.Equal(w.Statuses, v.Statuses) {
			t.Fatal("unexpected view", w)
		}
		c.Views[i].Statuses[0] = "Changed"
		c.Views[i].Label = "Changed"
	}
	c.Columns[0] = "Changed"
	if !reflect.DeepEqual(mod.TaskCapabilities(), expected) {
		t.Fatal("contract snapshots share mutable data")
	}
}

func TestTaskContractMatchesBoard(t *testing.T) {
	c := mod.TaskCapabilities()
	if len(c.Views) == 0 || c.MaxRows < 1 {
		t.Fatal("missing views or row limit")
	}
	rows := make([][]string, c.MaxRows+1)
	for i := range rows {
		rows[i] = []string{fmt.Sprintf("Task %d", i), c.Views[0].Statuses[i%3]}
	}
	table := mod.Component{Kind: "table", Label: c.Table, Columns: c.Columns, Rows: rows[:c.MaxRows]}
	board := tabDraft(t, "Board", table)
	table.Rows = rows
	if _, err := mod.Dashboard("Board", []mod.Component{table}); err == nil {
		t.Fatal("accepted extra row")
	}
	for _, view := range c.Views {
		scope, ok := mod.TaskDestination(view.Destination)
		if !ok {
			t.Fatal("unrecognized destination", view.Destination)
		}
		var want []mod.TaskSnapshot
		for _, row := range rows[:c.MaxRows] {
			if slices.Contains(view.Statuses, row[1]) {
				want = append(want, mod.TaskSnapshot{Title: row[0], Status: row[1]})
			}
		}
		got, err := board.QueryTasks(mod.TaskQuery{Scope: scope})
		if err != nil || !slices.Equal(got, want) {
			t.Fatal("view disagrees with query", view.Destination, err)
		}
	}
}
