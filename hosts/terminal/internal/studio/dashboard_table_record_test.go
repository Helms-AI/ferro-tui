package studio

import (
	"slices"
	"strings"
	"testing"
)

func TestDashboardRecordLines(t *testing.T) {
	columns := []string{"Task", "State"}
	row := []string{"Review API", "Done"}
	want := []string{"Task · Review API", "State · Done"}
	for _, cols := range []int{17, 1 << 30} {
		if got := dashboardRecordLines(columns, row, cols); !slices.Equal(got, want) {
			t.Errorf("width %d got %q, want %q", cols, got, want)
		}
	}
	if got := dashboardRecordLines(columns[:1], row, 17); !slices.Equal(got, want[:1]) {
		t.Errorf("extra value got %q", got)
	}
	if got := dashboardRecordLines(columns, row[:1], 17); !slices.Equal(got, want[:1]) {
		t.Errorf("extra column got %q", got)
	}
	if got := dashboardRecordLines(nil, nil, 2); len(got) != 0 {
		t.Errorf("empty record got %q", got)
	}
}

func TestDashboardRecordLinesNarrow(t *testing.T) {
	columns := []string{"任務", "State", "Review"}
	row := []string{"A👩‍💻e\u0301 東京", strings.Repeat("x", 160), "OK"}
	for _, cols := range []int{2, 3, 8, 12, 16} {
		var want []string
		for i, label := range columns {
			want = append(want, wrap(label+" · "+row[i], cols)...)
		}
		got := dashboardRecordLines(columns, row, cols)
		if !slices.Equal(got, want) {
			t.Errorf("width %d did not wrap each field independently", cols)
		}
		if strings.Join(got, "") != "任務 · "+row[0]+"State · "+row[1]+"Review · OK" {
			t.Errorf("width %d lost field content", cols)
		}
		for _, line := range got {
			if width(line) > cols || line == "" {
				t.Errorf("width %d invalid line %q", cols, line)
			}
		}
	}
}

func TestDashboardRecordLinesOversizeCluster(t *testing.T) {
	for _, cols := range []int{2, 3} {
		got := dashboardRecordLines([]string{"ID"}, []string{"A⸻B"}, cols)
		if strings.Join(got, "") != "ID · A…B" {
			t.Errorf("width %d lost surrounding text in %q", cols, got)
		}
	}
}
