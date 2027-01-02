package mod_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func packSelectionSource(t *testing.T, title string, view []mod.Component) mod.Entry {
	t.Helper()
	m, err := mod.Dashboard(title, view)
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name, m.Menu = "private-id", "Private name", "Private menu"
	_, e := exportSource(t, m)
	return e
}

func TestDashboardSelectionRoundTrip(t *testing.T) {
	view := []mod.Component{{Kind: "text", Value: "Embedded task title"}, {Kind: "navigate", Value: "workflow:review"}}
	first := packSelectionSource(t, "Zebra", view)
	c, second := exportSource(t, previousDesign(t))
	if err := c.SetChatEnabled(second.Path, second.Digest, true); err != nil {
		t.Fatal(err)
	}
	second = one(t, c)
	first.Title = "Private caller"
	first.View[0].Value = "Private replacement"
	second.Commands[0].Action = "exec"
	selection := mod.DashboardSelection{first, second}
	path := filepath.Join(t.TempDir(), "bundle.json")
	if err := selection.ExportDashboardPack(path); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || !bytes.HasPrefix(raw, []byte(packHeader)) || !bytes.HasSuffix(raw, []byte("\n")) {
		t.Fatal("expected versioned pack", err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("expected private permissions", err)
	}
	for _, secret := range []string{"Private", "private-id", first.Path, second.Path, first.Digest, second.Digest, `"commands"`, `"menu"`, `"id"`, `"after"`, `"chat_enabled"`, "exec"} {
		if strings.Contains(string(raw), secret) {
			t.Fatal("disclosed registration, permission or caller data")
		}
	}
	want, err := mod.Dashboard("Zebra", view)
	if err != nil {
		t.Fatal(err)
	}
	got, err := mod.LoadDashboardTemplates(path)
	if err != nil || !reflect.DeepEqual(got, []mod.Manifest{want, removalPreview(t, dashboardView())}) {
		t.Fatal("expected ordered original designs including static content and references", err)
	}
	if !first.Current() || !second.Current() || !one(t, c).ChatEnabled {
		t.Fatal("export changed registration or permissions")
	}
	if err := selection.ExportDashboardPack(path); err == nil {
		t.Fatal("overwrote existing pack")
	}
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, raw) {
		t.Fatal("changed existing file", err)
	}
	if files, err := os.ReadDir(filepath.Dir(path)); err != nil || len(files) != 1 {
		t.Fatal("left temporary files", err)
	}
}

func TestDashboardSelectionLimits(t *testing.T) {
	var selection mod.DashboardSelection
	for i := range 65 {
		selection = append(selection, packSelectionSource(t, fmt.Sprintf("Board %d", i), []mod.Component{{Kind: "text", Value: "Hello"}}))
	}
	for _, n := range []int{1, 64} {
		path := filepath.Join(t.TempDir(), "pack.json")
		if err := selection[:n].ExportDashboardPack(path); err != nil {
			t.Fatal(n, err)
		}
		if report, err := mod.CheckDashboardPack(path); err != nil || report.Templates != n {
			t.Fatal(report, err)
		}
	}
	rejectSelection(t, nil)
	rejectSelection(t, selection)
}

func rejectSelection(t *testing.T, selection mod.DashboardSelection) {
	t.Helper()
	dir := t.TempDir()
	err := selection.ExportDashboardPack(filepath.Join(dir, "Private.json"))
	if err == nil || strings.Contains(strings.ToLower(err.Error()), "private") || strings.ContainsAny(err.Error(), "/\n\x1b") {
		t.Fatalf("expected safe rejection, got %v", err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatal("left partial output", files, err)
	}
}

func TestDashboardSelectionGuards(t *testing.T) {
	view := []mod.Component{{Kind: "text", Value: "Private content"}}
	a := packSelectionSource(t, "Private board", view)
	b := packSelectionSource(t, "PRIVATE BOARD", view)
	b.Title = "Different"
	rejectSelection(t, mod.DashboardSelection{a, b})
	_, form := exportSource(t, sample("form"))
	rejectSelection(t, mod.DashboardSelection{a, form})
	stale := packSelectionSource(t, "Other", view)
	if err := os.WriteFile(stale.Path, []byte(stale.Source+" "), 0600); err != nil {
		t.Fatal(err)
	}
	rejectSelection(t, mod.DashboardSelection{a, stale})
	large := make([]mod.Component, 18)
	for i := range large {
		large[i] = mod.Component{Kind: "text", Value: strings.Repeat("x", 500)}
	}
	rejectSelection(t, mod.DashboardSelection{packSelectionSource(t, "First", large), packSelectionSource(t, "Second", large)})
}
