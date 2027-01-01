package mod_test

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestWorkflowDesignHistory(t *testing.T) {
	m := sample("brief")
	m.Fields[0].Default = "private"
	m.Fields = append(m.Fields, mod.Field{ID: "team", Kind: "select", Label: "Team", Options: []string{"A", "B"}, Default: "B"})
	c, e := exportSource(t, m)
	m.Fields[0].Default = "secret"
	m.Submit, m.Commands[0].ID, m.Menu = "Private", "private", "Private"
	write(t, e.Path, m)
	if v, err := one(t, c).DesignHistory(); err != nil || len(v) != 0 {
		t.Fatal("saved registration or defaults as a design", err)
	}
	for _, title := range []string{"B", "C", "D"} {
		next := sample("brief")
		next.Title, next.Submit, next.Commands[0].ID = title, "Display", "display"
		write(t, e.Path, next)
		e = one(t, c)
	}
	if err := c.SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	e = one(t, c)
	versions, err := e.DesignHistory()
	if err != nil || len(versions) != 3 || e.DesignCount() != 3 || versions[0].Title != "C" || versions[1].Title != "B" || versions[2].Title != m.Title {
		t.Fatal("expected three earlier workflows", err)
	}
	if _, err := e.DashboardHistory(); err == nil {
		t.Fatal("dashboard API accepted workflow")
	}
	if _, err := e.DashboardAt(versions[2]); err == nil {
		t.Fatal("dashboard preview accepted workflow")
	}
	e.Submit, e.Commands[0].ID = "caller", "caller"
	want := m
	want.ID, want.Name, want.Menu, want.After = "preview", "Preview", "Mods", ""
	want.Fields[0].Default, want.Fields[1].Default = "", ""
	want.Submit, want.Commands[0].ID = "Display", "display"
	for range 2 {
		got, err := e.DesignAt(versions[2])
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatal("expected independent preview with current settings and no defaults", err)
		}
		got.Fields[1].Options[0] = "changed"
		got.Commands[0].Label = "changed"
	}
	if latest := one(t, c); latest.Digest != e.Digest || !latest.ChatEnabled {
		t.Fatal("changed grant or registration")
	}
}

func TestWorkflowDesignGuards(t *testing.T) {
	for _, kind := range []string{"disabled", "unregistered", "stale", "ABA", "cli", "exec", "command", "dashboard", "ID"} {
		t.Run(kind, func(t *testing.T) {
			m := sample("pulse")
			c, e := exportSource(t, m)
			m.Template = "Next {name}"
			write(t, e.Path, m)
			e = one(t, c)
			versions, err := e.DesignHistory()
			if err != nil || len(versions) != 1 {
				t.Fatal("missing template change", err)
			}
			switch kind {
			case "disabled":
				err = c.SetEnabled(e.Path, false)
			case "unregistered":
				err = c.Unregister(e.Path)
			case "stale":
				write(t, e.Path, sample(m.ID))
				if e.DesignCount() != 1 {
					t.Fatal("count read live state")
				}
			case "ABA":
				for _, template := range []string{"Extra", "Hello {name}", "Next {name}"} {
					m.Template = template
					write(t, e.Path, m)
					e = one(t, c)
				}
			case "cli":
				e.CLI = true
			case "exec":
				e.Commands[0].Action = "exec"
			case "command", "dashboard", "ID":
				other := sample(m.ID)
				switch kind {
				case "command":
					other.Commands[0].Action = "build"
				case "dashboard":
					other = previousDesign(t)
				case "ID":
					other.ID = "another"
				}
				write(t, e.Path, other)
				next := one(t, c)
				if next.DesignCount() != 0 {
					t.Fatal("history crossed eligibility boundary")
				}
				if kind == "command" {
					if _, err := next.DesignHistory(); err == nil {
						t.Fatal("accepted non-render-only source")
					}
				}
				write(t, e.Path, m)
				e = one(t, c)
				if e.DesignCount() != 0 {
					t.Fatal("restored discarded designs")
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := e.DesignAt(versions[0]); err == nil {
				t.Fatal("accepted stale version")
			}
		})
	}
}

func TestMixedDesignHistoryLimit(t *testing.T) {
	c, _ := catalog(t)
	root := t.TempDir()
	if err := c.AddRoot(root); err != nil {
		t.Fatal(err)
	}
	for i := range 65 {
		m := sample("brief")
		if i%2 == 1 {
			m = previousDesign(t)
		}
		m.ID = fmt.Sprintf("design-%02d", i)
		dir := filepath.Join(root, m.ID)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(dir, "mod.json"), m)
	}
	entries, err := c.Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 65 {
		t.Fatal("missing entries", err)
	}
	for _, e := range entries {
		m := e.Manifest
		m.Title = "Changed"
		write(t, e.Path, m)
	}
	entries, err = c.Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 65 || entries[0].DesignCount() != 0 {
		t.Fatal("oldest workflow should be evicted", err)
	}
	for _, e := range entries[1:] {
		versions, err := e.DesignHistory()
		if err != nil || len(versions) != 1 || e.DesignCount() != 1 {
			t.Fatal("missing design", err)
		}
		if got, err := e.DesignAt(versions[0]); err != nil || got.SchemaVersion != e.SchemaVersion {
			t.Fatal("expected matching preview", err)
		}
	}
}
