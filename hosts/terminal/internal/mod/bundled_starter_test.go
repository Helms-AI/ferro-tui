package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestBundledDraft(t *testing.T) {
	check := func(id string, want mod.Manifest) {
		t.Helper()
		t.Run(id, func(t *testing.T) {
			req := mod.StarterRequest{SchemaVersion: want.SchemaVersion, Template: id}
			first, err := mod.BundledDraft(req)
			if err != nil || !reflect.DeepEqual(first, want) {
				t.Fatal("wrong built-in draft", id, err)
			}
			if len(first.Fields) > 0 {
				first.Fields[0].Label = "changed"
			} else {
				first.View[0].Kind = "changed"
			}
			first.Commands[0].Action = "changed"
			req.Template = strings.ToUpper(want.Title)
			next, err := mod.BundledDraft(req)
			if err != nil || !reflect.DeepEqual(next, want) {
				t.Fatal("full title did not return an independent draft", err)
			}
			req.Title = "Team desk"
			renamed, err := mod.BundledDraft(req)
			if err != nil || renamed.Title != req.Title || renamed.ID != "preview" || mod.Validate(renamed) != nil {
				t.Fatal("invalid renamed draft", err)
			}
			if id == "greeting" && !strings.Contains(renamed.Template, "**Team desk**") {
				t.Error("greeting still uses the old title")
			}
			req.SchemaVersion = 3 - want.SchemaVersion
			req.Template = id
			if _, err := mod.BundledDraft(req); err == nil {
				t.Error("accepted ID from wrong schema")
			}
		})
	}
	for _, s := range mod.WorkflowStarters().Starters {
		want, err := mod.StarterDraft(s.Title, s.Title)
		if err != nil {
			t.Fatal(err)
		}
		check(s.ID, want)
	}
	templates, err := mod.DashboardTemplates()
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := mod.DashboardStarters()
	if err != nil || len(templates) != len(catalog.Starters) {
		t.Fatal("invalid dashboard starters", err)
	}
	for i, s := range catalog.Starters {
		check(s.ID, templates[i])
	}
}

func TestBundledDraftGuards(t *testing.T) {
	for _, req := range []mod.StarterRequest{
		{SchemaVersion: 0, Template: "greeting"},
		{SchemaVersion: 3, Template: "project-pulse"},
		{SchemaVersion: 1, Template: "Mission"},
		{SchemaVersion: 2, Template: "Git"},
		{SchemaVersion: 2, Template: "GIT-DASHBOARD"},
		{SchemaVersion: 1, Template: "STATUS-REPORT"},
		{SchemaVersion: 2, Template: ""},
		{SchemaVersion: 1, Template: "greeting", Title: "  "},
		{SchemaVersion: 2, Template: "Project Pulse", Title: "not\nvalid"},
		{SchemaVersion: 1, Template: "Greeting", Title: "{unknown}"},
		{SchemaVersion: 2, Template: "project-board", Title: strings.Repeat("a", 81)},
	} {
		got, err := mod.BundledDraft(req)
		if err == nil || !reflect.DeepEqual(got, mod.Manifest{}) {
			t.Errorf("expected no draft for %+v", req)
		}
	}
}
