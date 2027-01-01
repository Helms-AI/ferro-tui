package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestOfflineModContributions(t *testing.T) {
	app, out := testCLI(t)
	t.Chdir(t.TempDir())
	if err := app.run([]string{"mod", "contributions", "--json"}); err != nil {
		t.Fatal("missing offline contribution contract", err)
	}
	type shortcut struct {
		Digits          []string `json:"digits"`
		Menu            string   `json:"menu"`
		Modifier        string   `json:"modifier"`
		FormSchema      int      `json:"form_schema"`
		DashboardSchema int      `json:"dashboard_schema"`
		RenderOnlyForms bool     `json:"render_only_forms"`
	}
	type contract struct {
		Version     int      `json:"version"`
		Menus       []string `json:"menus"`
		CustomMenus bool     `json:"custom_menus"`
		Placement   []string `json:"placement"`
		OpenKey     shortcut `json:"open_key"`
	}
	want := contract{
		Version:     1,
		Menus:       []string{"Mods", "Tools", "Settings", "Commands", "Agents", "Layout", "Choose pane"},
		CustomMenus: true,
		Placement:   []string{"before", "after"},
		OpenKey: shortcut{
			Digits: []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"},
			Menu:   "Mods", Modifier: "Alt", FormSchema: 1, DashboardSchema: 2, RenderOnlyForms: true,
		},
	}
	var got contract
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal("unexpected contribution contract", err, out)
	}
	out.Reset()
	if err := app.run([]string{"mod", "contributions"}); err != nil || !strings.Contains(out.String(), "F9") || !strings.Contains(out.String(), "Alt+1") {
		t.Error("missing shortcut instructions", err, out)
	}
	for _, dir := range []string{".", os.Getenv("HOME")} {
		if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
			t.Fatal("unexpected write", files, err)
		}
	}
}

func TestModContributionsUsage(t *testing.T) {
	app, out := testCLI(t)
	if err := app.run([]string{"--help"}); err != nil || !strings.Contains(out.String(), "ferro-tui mod contributions [--json]") {
		t.Error("missing contribution help", err)
	}
	for _, args := range [][]string{{"mod", "contributions", "file.json"}, {"mod", "contributions", "--verbose"}, {"mod", "contributions", "--json", "--json"}, {"mod", "contributions", "file.json", "--json"}} {
		out.Reset()
		if err := app.run(args); err == nil || !strings.Contains(err.Error(), "mod contributions") || out.Len() != 0 {
			t.Errorf("missing usage error for %q", args)
		}
	}
	app.out = closedModOutput{}
	for _, args := range [][]string{{"mod", "contributions"}, {"mod", "contributions", "--json"}} {
		if err := app.run(args); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("lost output error for %q: %v", args, err)
		}
	}
}
