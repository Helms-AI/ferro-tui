package mod_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestSetReviewedChatEnabled(t *testing.T) {
	c, e := exportSource(t, sample("hello"))
	for _, enabled := range []bool{true, false} {
		if err := c.SetReviewedChatEnabled(e, enabled); err != nil {
			t.Fatal(err)
		}
		if err := c.SetReviewedChatEnabled(e, enabled); err == nil {
			t.Fatal("accepted stale review")
		}
		current := one(t, c)
		if current.Disabled || current.Source != e.Source || current.ChatEnabled != enabled || current.CanShare("codex") != enabled {
			t.Fatal("unexpected consent change")
		}
		e = current
	}
}

func TestReviewedChatGuards(t *testing.T) {
	for _, kind := range []string{"owner", "name", "command", "field", "option", "source", "duplicate", "disabled", "broken", "removed", "disk", "revoke changed source", "granted elsewhere", "revoked elsewhere", "no change"} {
		t.Run(kind, func(t *testing.T) {
			c, cfg := catalog(t)
			m := sample("private")
			m.Fields = append(m.Fields, mod.Field{ID: "team", Kind: "select", Label: "Team", Options: []string{"A", "B"}})
			if err := c.Create(t.TempDir(), m); err != nil {
				t.Fatal(err)
			}
			e := one(t, c)
			other := mod.Open(cfg)
			one(t, other)
			grant := true
			var err error
			switch kind {
			case "owner":
				e = one(t, other)
			case "name":
				e.Name = "private"
			case "command":
				e.Commands[0].Label = "private"
			case "field":
				e.Fields[0].Label = "private"
			case "option":
				e.Fields[1].Options[1] = "private"
			case "source":
				e.Source += " "
			case "duplicate":
				dir := t.TempDir()
				write(t, filepath.Join(dir, "mod.json"), m)
				err = other.Register(dir)
			case "disabled":
				err = other.SetEnabled(e.Path, false)
			case "removed":
				err = other.Unregister(e.Path)
			case "broken":
				if err := os.WriteFile(e.Path, []byte("{"), 0600); err != nil {
					t.Fatal(err)
				}
				e = one(t, c)
			case "disk":
				err = os.WriteFile(e.Path, []byte(e.Source+" "), 0600)
			case "granted elsewhere":
				err = other.SetChatEnabled(e.Path, e.Digest, true)
			case "revoked elsewhere", "revoke changed source":
				if err := c.SetChatEnabled(e.Path, e.Digest, true); err != nil {
					t.Fatal(err)
				}
				e = one(t, c)
				grant = false
				if kind == "revoked elsewhere" {
					err = other.SetChatEnabled(e.Path, e.Digest, false)
				} else {
					err = os.WriteFile(e.Path, []byte(e.Source+" "), 0600)
				}
			case "no change":
				grant = false
			}
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(cfg, "mods.json")
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := c.SetReviewedChatEnabled(e, grant); err == nil || strings.Contains(strings.ToLower(err.Error()), "private") || strings.Contains(err.Error(), e.Path) {
				t.Fatal("expected safe review failure", err)
			}
			if after, err := os.ReadFile(path); err != nil || string(after) != string(before) {
				t.Fatal("failed review changed registry", err)
			}
		})
	}
}
