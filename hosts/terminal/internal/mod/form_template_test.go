package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestFormTemplate(t *testing.T) {
	c, _ := catalog(t)
	source := sample("brief")
	source.Fields[0].Default = "private"
	source.Fields = append(source.Fields, mod.Field{ID: "team", Label: "Team", Kind: "select", Options: []string{"A", "B"}, Default: "B"})
	source.Template = "Hello {name} in {team}"
	if err := c.Create(t.TempDir(), source); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	if err := c.SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	e = one(t, c)
	e.Template = "tampered"
	e.Fields[1].Options[0] = "tampered"
	want := source
	want.ID, want.Name, want.Menu, want.After, want.Title = "preview", "Preview", "Mods", "", "New brief"
	want.Fields[0].Default, want.Fields[1].Default = "", ""
	for range 2 {
		got, err := e.FormTemplate("New brief")
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatal("expected independent design without defaults", err)
		}
		var draft mod.Draft
		if err := draft.Push(got); err != nil {
			t.Fatal(err)
		}
		got.Fields[1].Options[0] = "changed"
		got.Commands[0].Action = "exec"
	}
	if current := one(t, c); !current.ChatEnabled || current.Digest != e.Digest || current.Fields[0].Default != "private" || current.Fields[1].Options[0] != "A" {
		t.Fatal("source or grants changed")
	}
}

func TestFormTemplateGuards(t *testing.T) {
	for _, kind := range []string{"blank", "oversize", "control", "dashboard", "command", "no fields", "exec", "CLI", "disabled", "problem", "stale", "removed", "identity", "unregistered"} {
		t.Run(kind, func(t *testing.T) {
			c, _ := catalog(t)
			m := sample("brief")
			title := "New brief"
			switch kind {
			case "blank":
				title = "  "
			case "oversize":
				title = strings.Repeat("a", 81)
			case "control":
				title = "private\n"
			case "dashboard":
				m = previousDesign(t)
			case "command":
				m.Commands[0].Action = "build"
			case "no fields":
				m.Fields = nil
				m.Template = "Hello"
			}
			if err := c.Create(t.TempDir(), m); err != nil {
				t.Fatal(err)
			}
			e := one(t, c)
			if e.Problem != "" {
				t.Fatal(e.Problem)
			}
			var err error
			switch kind {
			case "exec":
				e.Commands[0].Action = "exec"
			case "CLI":
				e.CLI = true
			case "disabled":
				err = c.SetEnabled(e.Path, false)
			case "problem":
				e.Problem = "private"
			case "stale":
				m.Title = "Changed"
				write(t, e.Path, m)
			case "removed":
				err = c.Unregister(e.Path)
			case "identity":
				e.ID = "other"
			case "unregistered":
				e = mod.Entry{Manifest: m}
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := e.FormTemplate(title)
			if err == nil || !reflect.DeepEqual(got, mod.Manifest{}) || strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), e.Path) && e.Path != "" {
				t.Fatal("unsafe or missing refusal", err)
			}
		})
	}
}
