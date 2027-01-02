package mod_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestWorkflowDashboard(t *testing.T) {
	testLauncher(t, mod.WorkflowDashboard, "Workflow dashboard", "workflow:")
}

func TestDashboardLauncher(t *testing.T) {
	testLauncher(t, mod.DashboardLauncher, "Dashboard launcher", "dashboard:")
}

func testLauncher(t *testing.T, build func([]string) (mod.Manifest, error), title, prefix string) {
	t.Helper()
	maxIDs := make([]string, mod.DashboardCapabilities().MaxComponents)
	for i := range maxIDs {
		maxIDs[i] = fmt.Sprintf("w%047d", i)
	}
	for _, ids := range [][]string{{"a"}, {"z-review", "a_2", "release"}, maxIDs} {
		original := slices.Clone(ids)
		got, err := build(ids)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(ids, original) {
			t.Fatal("changed input")
		}
		want := mod.Manifest{SchemaVersion: 2, ID: "preview", Name: "Preview", Menu: "Mods", Title: title, Template: "Dashboard", Commands: []mod.Command{{ID: "show", Label: "Show", Action: "render"}}}
		for _, id := range original {
			want.View = append(want.View, mod.Component{Kind: "navigate", Value: prefix + id})
		}
		var draft mod.Draft
		if !reflect.DeepEqual(got, want) || draft.Push(got) != nil {
			t.Fatal("expected ordered navigation only")
		}
		got.View[0].Value = "changed"
		again, err := build(ids)
		if err != nil || !reflect.DeepEqual(again, want) {
			t.Fatal("preview was shared", err)
		}
	}
}

func TestWorkflowDashboardRejectsBadSelection(t *testing.T) {
	testBadLauncherSelection(t, mod.WorkflowDashboard)
}

func TestDashboardLauncherRejectsBadSelection(t *testing.T) {
	testBadLauncherSelection(t, mod.DashboardLauncher)
}

func testBadLauncherSelection(t *testing.T, build func([]string) (mod.Manifest, error)) {
	t.Helper()
	tooMany := make([]string, mod.DashboardCapabilities().MaxComponents+1)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("private%d", i)
	}
	for i, ids := range [][]string{nil, {}, tooMany, {"private", "other", "private"}, {"valid", ""}, {"Private"}, {"private/path"}, {" private"}, {"private "}, {"workflow:private"}, {"dashboard:private"}, {"private\x1b"}, {"9private"}, {strings.Repeat("p", 49)}} {
		got, err := build(ids)
		if err == nil || !reflect.DeepEqual(got, mod.Manifest{}) || strings.Contains(strings.ToLower(err.Error()), "private") || len(err.Error()) > 96 {
			t.Errorf("case %d: expected safe failure without partial dashboard, got %v", i, err)
		}
	}
}
