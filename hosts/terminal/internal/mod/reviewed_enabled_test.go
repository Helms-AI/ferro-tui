package mod_test

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestSetReviewedEnabled(t *testing.T) {
	c, e := exportSource(t, sample("brief"))
	if err := c.SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	e = one(t, c)
	if !e.ChatEnabled {
		t.Fatal("missing initial grant")
	}
	if err := c.SetReviewedEnabled(e, false); err != nil {
		t.Fatal(err)
	}
	off := one(t, c)
	if !off.Disabled || off.ChatEnabled {
		t.Fatal("deactivation failed")
	}
	if err := c.SetReviewedEnabled(off, true); err != nil {
		t.Fatal(err)
	}
	on := one(t, c)
	if on.Disabled || on.ChatEnabled || on.Source != e.Source || !on.Supports("codex") {
		t.Fatal("activation restored a grant or changed source")
	}
}

func TestSetReviewedEnabledGuards(t *testing.T) {
	for _, kind := range []string{"foreign", "owner", "id", "stale", "disk", "duplicate", "disabled elsewhere", "unregistered", "unchanged", "broken", "enable after edit", "enabled elsewhere"} {
		t.Run(kind, func(t *testing.T) {
			c, cfg := catalog(t)
			m := sample("private")
			if err := c.Create(t.TempDir(), m); err != nil {
				t.Fatal(err)
			}
			e := one(t, c)
			other := mod.Open(cfg)
			enable := false
			var err error
			switch kind {
			case "foreign":
				e = one(t, other)
			case "owner":
				e = mod.Entry{Manifest: m, Path: e.Path, Digest: e.Digest, Source: e.Source}
			case "id":
				e.ID = "other"
			case "stale", "disk":
				err = os.WriteFile(e.Path, []byte(e.Source+" "), 0600)
				if kind == "stale" {
					one(t, c)
				}
			case "duplicate":
				dir := t.TempDir()
				write(t, filepath.Join(dir, "mod.json"), m)
				err = other.Register(dir)
			case "disabled elsewhere":
				err = other.SetEnabled(e.Path, false)
			case "unregistered":
				err = other.Unregister(e.Path)
			case "unchanged":
				enable = true
			case "broken", "enable after edit", "enabled elsewhere":
				enable = true
				if err := c.SetEnabled(e.Path, false); err != nil {
					t.Fatal(err)
				}
				e = one(t, c)
				switch kind {
				case "broken":
					if err := os.WriteFile(e.Path, []byte("{"), 0600); err != nil {
						t.Fatal(err)
					}
					e = one(t, c)
					if e.Problem == "" {
						t.Fatal("missing problem")
					}
				case "enable after edit":
					err = os.WriteFile(e.Path, []byte(e.Source+" "), 0600)
				case "enabled elsewhere":
					err = other.SetEnabled(e.Path, true)
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(cfg, "mods.json")
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := c.SetReviewedEnabled(e, enable); err == nil || strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), e.Path) {
				t.Fatal("expected safe rejection", err)
			}
			if after, err := os.ReadFile(path); err != nil || string(before) != string(after) {
				t.Fatal("modified registry")
			}
		})
	}
}

func TestSetReviewedEnabledCLI(t *testing.T) {
	c, _ := catalog(t)
	bin := filepath.Join(os.Getenv("PATH"), "demo")
	script := []byte("#!/bin/sh\nexit 0\n")
	if err := os.WriteFile(bin, script, 0700); err != nil {
		t.Fatal(err)
	}
	plugin := fmt.Sprintf(`{"schema_version":1,"id":"demo","label":"Demo","program":"demo","sha256":"%x"}`, sha256.Sum256(script))
	if err := os.WriteFile(bin+".plugin.json", []byte(plugin), 0600); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	if !e.CLI || e.Problem != "" {
		t.Fatal("missing CLI")
	}
	if err := c.SetReviewedEnabled(e, false); err != nil {
		t.Fatal(err)
	}
	off := one(t, c)
	if err := c.SetReviewedEnabled(off, true); err != nil {
		t.Fatal(err)
	}
	if err := c.SetReviewedEnabled(one(t, c), false); err != nil {
		t.Fatal(err)
	}
	off = one(t, c)
	if err := os.WriteFile(bin, []byte("changed"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := c.SetReviewedEnabled(off, true); err == nil || !one(t, c).Disabled {
		t.Fatal("enabled changed CLI")
	}
}
