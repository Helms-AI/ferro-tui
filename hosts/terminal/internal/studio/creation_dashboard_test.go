package studio

import (
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardReviewDetails(t *testing.T) {
	m, err := mod.Dashboard("Private title", []mod.Component{{Kind: "tabs", Children: []mod.Component{
		{Kind: "group", Label: "First private tab", Children: []mod.Component{
			{Kind: "metric", Binding: "run.test", Label: "Private metric"},
			{Kind: "navigate", Value: "agents.status"},
			{Kind: "button", Action: "test", Label: "Private button"},
			{Kind: "text", Value: "Private body"},
		}},
		{Kind: "group", Label: "Second private tab", Children: []mod.Component{
			{Kind: "metric", Binding: "run.build"},
			{Kind: "metric", Binding: "run.test"},
			{Kind: "navigate", Value: "workflow:brief"},
			{Kind: "button", Action: "build"},
			{Kind: "button", Action: "test"},
			{Kind: "button", Action: "check"},
		}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Runs on selection · Check project", "Approval required · Run tests", "Approval required · Build project", "Tabs · 2", "Metrics · Last test, Last build", "Opens · Agent activity", "Opens · Workflow · brief"}
	if got := (dependencyReview{}).dashboardReviewDetails(m); !slices.Equal(got, want) {
		t.Fatalf("review %q, want %q", got, want)
	}
}

func TestDashboardReviewDetailsStatic(t *testing.T) {
	m, err := mod.Dashboard("Private title", []mod.Component{
		{Kind: "text", Value: "Private body", Label: "Private label"},
		{Kind: "table", Columns: []string{"Private column"}, Rows: [][]string{{"Private value"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := (dependencyReview{}).dashboardReviewDetails(m); !slices.Equal(got, []string{"Dashboard content · Text, Table"}) {
		t.Fatalf("static review %q", got)
	}
	if got := (dependencyReview{}).dashboardReviewDetails(mod.Manifest{SchemaVersion: 1}); len(got) != 0 {
		t.Fatalf("unexpected form summary %q", got)
	}
}

func TestTaskStorageReview(t *testing.T) {
	m, err := mod.Dashboard("Board", []mod.Component{{Kind: "metric", Binding: "run.test"}, {Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Private", "Done"}}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := (dependencyReview{}).dashboardReviewDetails(m); !slices.Contains(got, "Tasks saved in manifest · 1") {
		t.Fatal(got)
	}
}

func TestDashboardReviewSharedMetrics(t *testing.T) {
	m := mod.Manifest{SchemaVersion: 2, View: []mod.Component{
		{Kind: "group", Children: []mod.Component{{Kind: "metrics", Value: "dashboard:release"}}},
		{Kind: "metrics", Value: "dashboard:quality"},
	}}
	want := []string{"Shared metrics · release, quality", "First 3 distinct host metrics per dashboard in layout order", "Direct sources only · preview does not load them"}
	if got := (dependencyReview{}).dashboardReviewDetails(m); !slices.Equal(got, want) {
		t.Fatalf("review %q, want %q", got, want)
	}
}
