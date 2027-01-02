package mod_test

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func dashboardView() []mod.Component {
	return []mod.Component{
		{Kind: "tabs", Children: []mod.Component{
			{Kind: "group", Label: "Status", Value: "horizontal", Children: []mod.Component{
				{Kind: "metric", Binding: "workspace.files"},
				{Kind: "text", Value: "Ready"},
				{Kind: "button", Action: "test"},
			}},
			{Kind: "group", Label: "Report", Children: []mod.Component{
				{Kind: "list", Rows: [][]string{{"one"}}},
				{Kind: "table", Columns: []string{"A", "B"}, Rows: [][]string{{"one", "two"}}},
				{Kind: "button", Action: "check"},
				{Kind: "button", Action: "test"},
			}},
		}},
		{Kind: "button", Action: "build"},
	}
}

func TestDashboardHistory(t *testing.T) {
	view := dashboardView()
	m, err := mod.Dashboard("Quality", view)
	if err != nil {
		t.Fatal(err)
	}
	expected := []mod.Command{
		{ID: "test", Label: "Run tests", Action: "test"},
		{ID: "check", Label: "Check project", Action: "check"},
		{ID: "build", Label: "Build project", Action: "build"},
	}
	if m.SchemaVersion != 2 || !reflect.DeepEqual(m.Commands, expected) || m.Template != "" {
		t.Fatal("unexpected command projection", m)
	}
	view[0].Children[1].Children[1].Columns[0] = "caller"
	var d mod.Draft
	if err := d.Push(m); err != nil {
		t.Fatal(err)
	}
	m.View[0].Children[1].Children[1].Rows[0][0] = "input"
	s, ok := d.Current()
	if !ok {
		t.Fatal("missing dashboard")
	}
	s.View[0].Children[1].Children[1].Rows[0][1] = "output"
	s.Commands[0].Action = "exec"
	got, _ := d.Current()
	if !reflect.DeepEqual(got.View, dashboardView()) || !reflect.DeepEqual(got.Commands, expected) {
		t.Fatal("mutation escaped dashboard boundary")
	}
	if err := d.Push(draftForm("Greeting")); err != nil || !d.Undo() {
		t.Fatal("failed to return to dashboard", err)
	}
	if prev, ok := d.Current(); !ok || !reflect.DeepEqual(prev, got) {
		t.Fatal("lost dashboard on undo")
	}
}

func TestDashboardRejectsInvalidStructure(t *testing.T) {
	cycle := []mod.Component{{Kind: "group"}}
	cycle[0].Children = cycle
	deep := []mod.Component{{Kind: "text", Value: "Hi"}}
	for range 6 {
		deep = []mod.Component{{Kind: "group", Children: deep}}
	}
	many := make([]mod.Component, 65)
	for i := range many {
		many[i] = mod.Component{Kind: "text", Value: "Hello"}
	}
	for name, view := range map[string][]mod.Component{
		"cycle": cycle, "deep": deep, "many": many, "empty": nil,
		"unknown":    {{Kind: "shell"}},
		"private":    {{Kind: "metric", Binding: "private.logs"}},
		"tool":       {{Kind: "button", Action: "exec"}},
		"mixed":      {{Kind: "metric", Binding: "run.build", Action: "check"}},
		"children":   {{Kind: "text", Value: "Hi", Children: dashboardView()}},
		"misleading": {{Kind: "text", Value: "\x1bclear"}},
		"missing":    {{Kind: "group"}},
		"direction":  {{Kind: "group", Value: "diagonal", Children: dashboardView()}},
		"tabs":       {{Kind: "tabs", Children: []mod.Component{{Kind: "text", Value: "Hello"}}}},
		"list":       {{Kind: "list", Rows: [][]string{{"two", "cells"}}}},
		"table":      {{Kind: "table", Columns: []string{"a", "b"}, Rows: [][]string{{"short"}}}},
		"large":      {{Kind: "text", Value: strings.Repeat("x", 513)}},
		"columns":    {{Kind: "table", Columns: []string{""}, Rows: [][]string{{"ready"}}}},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := mod.Dashboard("Status", view); err == nil {
				t.Fatal("accepted invalid dashboard")
			}
		})
	}
	for i := range many[:20] {
		many[i].Value = strings.Repeat("<", 256)
	}
	if _, err := mod.Dashboard("Status", many[:20]); err == nil {
		t.Fatal("oversized encoded dashboard")
	}
}

func TestDashboardCorrespondence(t *testing.T) {
	for name, edit := range map[string]func(*mod.Manifest){
		"version": func(m *mod.Manifest) { m.SchemaVersion = 1 },
		"missing": func(m *mod.Manifest) { m.Commands = m.Commands[:1] },
		"extra": func(m *mod.Manifest) {
			m.Commands = append(m.Commands, mod.Command{ID: "run", Label: "Run", Action: "check"})
		},
		"order":    func(m *mod.Manifest) { m.Commands[0], m.Commands[1] = m.Commands[1], m.Commands[0] },
		"action":   func(m *mod.Manifest) { m.Commands[0].Action = "build" },
		"label":    func(m *mod.Manifest) { m.Commands[0].Label = "Check project" },
		"program":  func(m *mod.Manifest) { m.Commands[0].Program = "tool" },
		"field":    func(m *mod.Manifest) { m.Fields = draftForm("a").Fields },
		"template": func(m *mod.Manifest) { m.Template = "Dashboard" },
		"submit":   func(m *mod.Manifest) { m.Submit = "Submit" },
	} {
		t.Run(name, func(t *testing.T) {
			m, err := mod.Dashboard("Status", dashboardView())
			if err != nil {
				t.Fatal(err)
			}
			edit(&m)
			if mod.Validate(m) == nil {
				t.Fatal("accepted tampered manifest")
			}
		})
	}
}

func TestDashboardCatalog(t *testing.T) {
	c, cfg := catalog(t)
	m, err := mod.Dashboard("Health", []mod.Component{{Kind: "metric", Binding: "run.check"}})
	if err != nil {
		t.Fatal(err)
	}
	if m.Template != "Dashboard" || len(m.Commands) != 1 || m.Commands[0].Action != "render" {
		t.Fatal("missing inert fallback")
	}
	m.ID, m.Name = "health", "Health"
	if err := c.Create(filepath.Join(t.TempDir(), "health"), m); err != nil {
		t.Fatal(err)
	}
	c = mod.Open(cfg)
	e := one(t, c)
	if e.Problem != "" || !reflect.DeepEqual(e.Manifest, m) {
		t.Fatal("creation failed", e.Problem)
	}
	m.Template = "unexpected"
	if mod.Validate(m) == nil {
		t.Fatal("mutable fallback")
	}
	m, err = mod.Dashboard("Quality", dashboardView())
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = e.ID, e.Name
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Save(e.Path, e.Digest, string(data)); err != nil {
		t.Fatal(err)
	}
	next := one(t, c)
	if next.Problem != "" || next.Digest == e.Digest || !reflect.DeepEqual(next.Manifest, m) {
		t.Fatal("reload failed", next.Problem)
	}
	next.View[0].Children[1].Children[1].Rows[0][0] = "mutated"
	m.Commands[0].Label = "Wrong"
	write(t, next.Path, m)
	failed := one(t, c)
	if failed.Problem == "" || !reflect.DeepEqual(failed.View, dashboardView()) {
		t.Fatal("lost last valid dashboard")
	}
}
