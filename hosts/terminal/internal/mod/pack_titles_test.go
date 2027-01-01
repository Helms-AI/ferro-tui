package mod_test

import (
	"os"
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardSectionsTitles(t *testing.T) {
	path := packFile(t, packHeader+`[{"title":"Zulu","view":[{"kind":"text","value":"Private content"}]},{"title":"Alpha","view":[{"kind":"navigate","value":"dashboard:private"}]}]}`)
	loaded, err := mod.LoadDashboardTemplates(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	loaded = append(loaded, savedSectionSource(t))
	sections, err := mod.NewDashboardSections(loaded)
	if err != nil {
		t.Fatal(err)
	}
	loaded[0].Title = "Changed"
	want := []string{"Zulu", "Alpha", "Health"}
	got := sections.Titles()
	if !slices.Equal(got, want) {
		t.Fatalf("expected only original titles in pack order, got %q", got)
	}
	got[0] = "Edited"
	if !slices.Equal(sections.Titles(), want) {
		t.Fatal("caller changed the pack snapshot")
	}
	var empty mod.DashboardSections
	if empty.Titles() != nil {
		t.Fatal("expected nil titles for the zero value")
	}
}
