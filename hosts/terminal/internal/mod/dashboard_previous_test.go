package mod_test

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func previousDesign(t *testing.T) mod.Manifest {
	t.Helper()
	m, err := mod.Dashboard("Quality", dashboardView())
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name, m.Menu, m.After = "pulse", "Pulse", "Team", "Check"
	return m
}

func TestPreviousDashboard(t *testing.T) {
	c, cfg := catalog(t)
	old := previousDesign(t)
	if err := c.Create(t.TempDir(), old); err != nil {
		t.Fatal(err)
	}
	first := one(t, c)
	if _, err := first.PreviousDashboard(); err == nil {
		t.Fatal("unexpected initial history")
	}
	if err := c.SetChatEnabled(first.Path, first.Digest, true); err != nil {
		t.Fatal(err)
	}
	next, err := mod.Dashboard("Monitoring", []mod.Component{{Kind: "metric", Binding: "run.build"}})
	if err != nil {
		t.Fatal(err)
	}
	next.ID, next.Name, next.Menu = old.ID, "Monitoring", "Tools"
	write(t, first.Path, next)
	one(t, c)
	current := one(t, c)
	want, err := mod.Dashboard(old.Title, old.View)
	if err != nil {
		t.Fatal(err)
	}
	got, err := current.PreviousDashboard()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal("expected prior design with preview identity", err, got)
	}
	var d mod.Draft
	if err := d.Push(got); err != nil {
		t.Fatal(err)
	}
	got.View[0].Children[1].Children[1].Rows[0][0] = "mutated"
	got.Commands[0].Action = "exec"
	again, err := current.PreviousDashboard()
	if err != nil || !reflect.DeepEqual(again, want) {
		t.Fatal("preview shares mutable data", err)
	}
	data, err := os.ReadFile(current.Path)
	if err != nil || string(data) != current.Source {
		t.Fatal("preview changed saved file", err)
	}
	if latest := one(t, c); latest.ChatEnabled || latest.Digest != current.Digest || !latest.CanRestore {
		t.Fatal("preview changed grants or history")
	}
	if _, err := one(t, mod.Open(cfg)).PreviousDashboard(); err == nil {
		t.Fatal("history escaped the session")
	}
}

func TestPreviousDashboardGuards(t *testing.T) {
	for _, kind := range []string{"old form", "current form", "changed ID", "metadata only", "disabled", "invalid", "unscanned", "missing", "repeated digest", "title only", "view only"} {
		t.Run(kind, func(t *testing.T) {
			c, _ := catalog(t)
			old := previousDesign(t)
			if kind == "old form" {
				old = sample("pulse")
			}
			if err := c.Create(t.TempDir(), old); err != nil {
				t.Fatal(err)
			}
			first := one(t, c)
			next := previousDesign(t)
			next.Title = "New"
			switch kind {
			case "current form":
				next = sample(old.ID)
			case "changed ID":
				next.ID = "different"
			case "metadata only":
				next.Title = old.Title
				next.Menu = "Other"
			case "view only":
				next.Title = old.Title
				next.View[0].Children[0].Children[0].Binding = "run.test"
			}
			write(t, first.Path, next)
			current := one(t, c)
			if !current.CanRestore {
				t.Fatal("expected history", current.Problem)
			}
			switch kind {
			case "disabled":
				if err := c.SetEnabled(first.Path, false); err != nil {
					t.Fatal(err)
				}
			case "invalid":
				if err := os.WriteFile(first.Path, []byte("{"), 0600); err != nil {
					t.Fatal(err)
				}
				current = one(t, c)
			case "unscanned":
				write(t, first.Path, old)
			case "missing":
				if err := os.Remove(first.Path); err != nil {
					t.Fatal(err)
				}
			case "repeated digest":
				other := previousDesign(t)
				other.Title = "Intermediate"
				write(t, first.Path, other)
				one(t, c)
				write(t, first.Path, next)
				if one(t, c).Digest != current.Digest {
					t.Fatal("expected repeated digest")
				}
			}
			got, err := current.PreviousDashboard()
			if kind == "title only" || kind == "view only" {
				if err != nil || got.Title != old.Title || !reflect.DeepEqual(got.View, old.View) {
					t.Fatal("lost prior design", err)
				}
				return
			}
			if err == nil || !reflect.DeepEqual(got, mod.Manifest{}) || strings.Contains(err.Error(), first.Path) {
				t.Fatal("expected safe rejection", err)
			}
		})
	}
}
