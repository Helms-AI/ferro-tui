package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"strings"
	"testing"
)

func TestTaskTableWrapAndHitTargets(t *testing.T) {
	title := "Confirm checkout retries return original receipt"
	e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{title, "In progress"}, {"Ship", "Done"}}}, {Kind: "navigate", Value: "agents.status"}}}}
	for _, cols := range []int{18, 24, 38, 90} {
		var d dashboardView
		shown := dashboardScreen(t, &d, &workspace{}, e, cols, 25, false)
		for _, word := range []string{"Confirm", "checkout", "original", "receipt", "Ship", "Done"} {
			if !strings.Contains(shown, word) {
				t.Fatalf("width %d missing %s in %s", cols, word, shown)
			}
		}
		if cols >= 24 && !strings.Contains(shown, "In progress") {
			t.Fatal(shown)
		}
		last := d.total - 1
		if d.click(2, last) != "agents.status" || d.click(2, last-1) != "" {
			t.Fatal("incorrect link position", cols, last)
		}
	}
}
func TestUpdatedTaskStaysVisibleWhenRowsWrap(t *testing.T) {
	e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{strings.Repeat("Before ", 10), "To do"}, {"Updated", "Done"}, {strings.Repeat("After ", 10), "To do"}}}}}}
	d := dashboardView{taskTitle: "Updated"}
	for range 2 {
		shown := dashboardScreen(t, &d, &workspace{}, e, 24, 3, false)
		if !strings.Contains(shown, "Updated") || !strings.Contains(shown, "Done") {
			t.Fatal(shown)
		}
	}
}
