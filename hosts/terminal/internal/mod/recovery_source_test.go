package mod_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRecoverySource(t *testing.T) {
	c, cfg := catalog(t)
	if err := c.Create(t.TempDir(), sample("greet")); err != nil {
		t.Fatal(err)
	}
	good := one(t, c)
	if err := c.SetChatEnabled(good.Path, good.Digest, true); err != nil {
		t.Fatal(err)
	}
	const broken = "{\n\"name\":"
	if err := os.WriteFile(good.Path, []byte(broken), 0600); err != nil {
		t.Fatal(err)
	}
	paused := one(t, c)
	if !paused.CanRestore || paused.JSONLocation() == nil {
		t.Fatal("missing paused revision")
	}
	registry := filepath.Join(cfg, "mods.json")
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	before := read(registry)
	for range 2 {
		src, err := paused.RecoverySource()
		if err != nil || src != good.Source {
			t.Fatal("expected exact last valid source", err)
		}
		if read(paused.Path) != broken || read(registry) != before {
			t.Fatal("recovery preview wrote to disk")
		}
		paused = one(t, c)
		if !paused.CanRestore || paused.ChatEnabled || paused.Supports("codex") {
			t.Fatal("changed paused registration")
		}
	}
	if src, err := one(t, mod.Open(cfg)).RecoverySource(); err == nil || src != "" {
		t.Fatal("history escaped session")
	}
}

func TestRecoverySourceRefusals(t *testing.T) {
	for _, kind := range []string{"healthy", "schema", "disabled", "unregistered", "CLI", "identity", "source", "missing", "external edit", "predecessor ABA", "no owner"} {
		t.Run(kind, func(t *testing.T) {
			c, _ := catalog(t)
			if err := c.Create(t.TempDir(), sample("greet")); err != nil {
				t.Fatal(err)
			}
			good := one(t, c)
			replace := func(src string) {
				t.Helper()
				if err := os.WriteFile(good.Path, []byte(src), 0600); err != nil {
					t.Fatal(err)
				}
			}
			const broken = `{"private":`
			replace(broken)
			paused := one(t, c)
			var err error
			switch kind {
			case "healthy", "schema":
				if kind == "healthy" {
					replace(strings.Replace(good.Source, "Welcome", "Updated", 1))
				} else {
					replace("{}")
				}
				paused = one(t, c)
				if !paused.CanRestore {
					t.Fatal("missing prior version")
				}
			case "disabled":
				err = c.SetEnabled(good.Path, false)
			case "unregistered":
				err = c.Unregister(good.Path)
			case "CLI":
				paused.CLI = true
			case "identity":
				paused.ID = "other"
			case "source":
				paused.Source = "{"
			case "missing":
				err = os.Remove(good.Path)
			case "external edit":
				replace("!")
			case "predecessor ABA":
				replace(strings.Replace(good.Source, "Welcome", "Updated", 1))
				one(t, c)
				replace(broken)
				newer := one(t, c)
				if newer.Digest != paused.Digest || !newer.CanRestore {
					t.Fatal("missing ABA revision")
				}
			case "no owner":
				paused = mod.Entry{Manifest: paused.Manifest, Digest: paused.Digest, Source: broken, CanRestore: true, Problem: "invalid"}
			}
			if err != nil {
				t.Fatal(err)
			}
			src, err := paused.RecoverySource()
			if err == nil || src != "" || strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), good.Path) {
				t.Fatal("unsafe or missing refusal", err)
			}
		})
	}
}
