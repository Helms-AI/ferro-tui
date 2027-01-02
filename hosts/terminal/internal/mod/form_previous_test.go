package mod_test

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestPreviousForm(t *testing.T) {
	c, cfg := catalog(t)
	old := sample("brief")
	old.Fields[0].Default = "private previous"
	old.Fields = append(old.Fields, mod.Field{ID: "team", Label: "Team", Kind: "select", Options: []string{"A", "B"}, Default: "B"})
	old.Template = "Hello {name} in {team}"
	if err := c.Create(t.TempDir(), old); err != nil {
		t.Fatal(err)
	}
	first := one(t, c)
	if _, err := first.PreviousForm(); err == nil {
		t.Error("unexpected first revision")
	}
	if err := c.SetChatEnabled(first.Path, first.Digest, true); err != nil {
		t.Fatal(err)
	}
	next := sample(old.ID)
	next.Title, next.Submit, next.Commands[0].ID = "New", "Display", "display"
	next.Fields[0].Default = "private current"
	write(t, first.Path, next)
	one(t, c)
	current := one(t, c)
	// Only the current catalog's values are authoritative.
	current.Submit = "tampered"
	current.Commands[0].ID = "tampered"
	got, err := current.PreviousForm()
	want := old
	want.ID, want.Name, want.Menu, want.After = "preview", "Preview", "Mods", ""
	want.Submit, want.Commands[0].ID = next.Submit, next.Commands[0].ID
	for i := range want.Fields {
		want.Fields[i].Default = ""
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal("expected normalized prior design without private defaults", err)
	}
	var d mod.Draft
	if err := d.Push(got); err != nil {
		t.Fatal(err)
	}
	got.Commands[0].Action = "exec"
	got.Fields[1].Options[0] = "changed"
	again, err := current.PreviousForm()
	if err != nil || !reflect.DeepEqual(again, want) {
		t.Fatal("shared mutable preview", err)
	}
	if latest := one(t, c); latest.ChatEnabled || latest.Digest != current.Digest || !latest.CanRestore || latest.Fields[0].Default != "private current" {
		t.Fatal("changed grants, history or current defaults")
	}
	if _, err := one(t, mod.Open(cfg)).PreviousForm(); err == nil {
		t.Fatal("history escaped session")
	}
}

func TestPreviousFormGuards(t *testing.T) {
	for _, kind := range []string{"defaults", "metadata", "ID", "old dashboard", "new dashboard", "old exec", "new exec", "extra action", "no fields", "disabled", "CLI", "unregistered", "stale", "repeated digest", "missing"} {
		t.Run(kind, func(t *testing.T) {
			c, _ := catalog(t)
			dir := t.TempDir()
			old, next := sample("pulse"), sample("pulse")
			next.Title = "New"
			const script = "#!/bin/sh\necho ran > marker\n"
			exec := mod.Command{ID: "exec", Label: "Run", Action: "exec", Program: "private", SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(script)))}
			switch kind {
			case "defaults":
				next.Title = old.Title
				next.Fields[0].Default = "changed"
			case "metadata":
				next.Title = old.Title
				next.Name, next.Menu, next.After, next.Submit, next.Commands[0].ID = "Another", "Tools", "", "Render", "render"
			case "ID":
				next.ID = "other"
			case "old dashboard":
				old = previousDesign(t)
			case "new dashboard":
				next = previousDesign(t)
			case "old exec", "new exec":
				if err := os.WriteFile(filepath.Join(dir, "private"), []byte(script), 0700); err != nil {
					t.Fatal(err)
				}
				if kind == "old exec" {
					old.Commands[0] = exec
				} else {
					next.Commands[0] = exec
				}
			case "extra action":
				old.Commands = append(old.Commands, mod.Command{ID: "build", Label: "Build", Action: "build"})
			case "no fields":
				old.Fields = nil
				old.Template = "Hello"
			}
			if err := c.Create(dir, old); err != nil {
				t.Fatal(err)
			}
			first := one(t, c)
			if first.Problem != "" {
				t.Fatal(first.Problem)
			}
			write(t, first.Path, next)
			current := one(t, c)
			if !current.CanRestore || current.Problem != "" {
				t.Fatal("missing source history", current.Problem)
			}
			var err error
			switch kind {
			case "disabled":
				err = c.SetEnabled(current.Path, false)
			case "CLI":
				current.CLI = true
			case "unregistered":
				err = c.Unregister(current.Path)
			case "stale":
				write(t, current.Path, old)
			case "repeated digest":
				other := sample("pulse")
				other.Title = "Intermediate"
				write(t, current.Path, other)
				one(t, c)
				write(t, current.Path, next)
				if one(t, c).Digest != current.Digest {
					t.Fatal("fixture did not repeat digest")
				}
			case "missing":
				err = os.Remove(current.Path)
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := current.PreviousForm()
			if err == nil || !reflect.DeepEqual(got, mod.Manifest{}) || strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), first.Path) {
				t.Fatal("unsafe or missing refusal", err)
			}
			if _, err := os.Stat(filepath.Join(dir, "marker")); !os.IsNotExist(err) {
				t.Fatal("program ran")
			}
		})
	}
}
