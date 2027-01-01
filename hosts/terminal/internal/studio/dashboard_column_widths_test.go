package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardColumnWidths(t *testing.T) {
	title := strings.Repeat("Review changes ", 6)
	table := mod.Component{Columns: []string{"Task", "Status"}, Rows: [][]string{{"Test", "Done"}, {title, "In progress"}}}
	for _, tc := range []struct {
		cols int
		want []int
	}{
		{19, nil}, {20, []int{8, 12}}, {40, []int{28, 12}}, {61, []int{49, 12}},
	} {
		if got := dashboardColumnWidths(table, tc.cols); !slices.Equal(got, tc.want) {
			t.Errorf("%d columns: got %v want %v", tc.cols, got, tc.want)
		}
	}
	if table.Rows[1][0] != title || table.Rows[1][1] != "In progress" || table.Columns[0] != "Task" {
		t.Fatal("changed source")
	}
}

func TestDashboardColumnWidthsCells(t *testing.T) {
	table := mod.Component{Columns: []string{"Heading", "Details", "担当者名"}, Rows: [][]string{{"世界世界世界", strings.Repeat("x", 140), "A"}}}
	if got := dashboardColumnWidths(table, 40); !slices.Equal(got, []int{13, 18, 9}) {
		t.Fatalf("expected cell widths including gutter, got %v", got)
	}
	if got := dashboardColumnWidths(mod.Component{}, 40); got != nil {
		t.Fatalf("empty table: %v", got)
	}
	for n := 1; n <= 8; n++ {
		wide := mod.Component{Columns: make([]string, n)}
		for i := range wide.Columns {
			wide.Columns[i] = strings.Repeat("界", 25)
		}
		if dashboardColumnWidths(wide, 10*n-1) != nil {
			t.Fatal("expected stacked view")
		}
		for _, cols := range []int{10 * n, 10*n + 1, 10*n + 5, 500, 1 << 30} {
			widths := dashboardColumnWidths(wide, cols)
			sum := 0
			for _, v := range widths {
				if v < 10 {
					t.Fatalf("long column starved: %v", widths)
				}
				sum += v
			}
			if len(widths) != n || sum != cols {
				t.Fatalf("expected %d cells for %d columns, got %v", cols, n, widths)
			}
		}
	}
}

func TestDashboardColumnWidthsAllocation(t *testing.T) {
	table := mod.Component{Columns: make([]string, 8), Rows: make([][]string, 32)}
	for i := range table.Rows {
		table.Rows[i] = make([]string, 8)
		for j := range table.Rows[i] {
			table.Rows[i][j] = "Long task with 世界"
		}
	}
	if got := testing.AllocsPerRun(25, func() { _ = dashboardColumnWidths(table, 120) }); got > 1 {
		t.Fatalf("allocated %.0f times per table", got)
	}
}
