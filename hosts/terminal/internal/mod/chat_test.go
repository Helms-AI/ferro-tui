package mod_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestChatOptInFollowsOnlyApprovedSource(t *testing.T) {
	c, cfg := catalog(t)
	if err := c.Create(t.TempDir(), sample("hello")); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	if _, err := e.InvokeChat("codex", "greet", nil); err == nil || e.ChatEnabled {
		t.Fatal("chat enabled by default")
	}
	if err := c.SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	other := mod.Open(cfg)
	approved := one(t, other)
	if !approved.ChatEnabled {
		t.Fatal("lost opt-in")
	}
	if output, err := approved.InvokeChat("claude", "greet", map[string]string{"name": "Ada"}); err != nil || output.Template != "Hello Ada" {
		t.Fatalf("%+v %v", output, err)
	}
	if err := c.SetChatEnabled(e.Path, e.Digest, false); err != nil {
		t.Fatal(err)
	}
	if _, err := approved.InvokeChat("codex", "greet", nil); err == nil {
		t.Error("accepted revoked permission between scans")
	}
	if err := c.SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	if err := c.Save(e.Path, e.Digest, strings.Replace(e.Source, "Hello", "Hi", 1)); err != nil {
		t.Fatal(err)
	}
	if err := c.SetChatEnabled(e.Path, e.Digest, true); err == nil {
		t.Error("opted in to changed source")
	}
	replaced := one(t, c)
	if _, err := replaced.InvokeChat("codex", "greet", nil); err == nil || replaced.ChatEnabled {
		t.Fatal("replacement inherited opt-in")
	}
}

func TestChatOptInClearedWhenRegistrationEnds(t *testing.T) {
	for _, action := range []string{"disable", "unregister", "remove folder"} {
		t.Run(action, func(t *testing.T) {
			c, _ := catalog(t)
			dir := t.TempDir()
			if action == "remove folder" {
				write(t, filepath.Join(dir, "mod.json"), sample("greet"))
				if err := c.AddRoot(dir); err != nil {
					t.Fatal(err)
				}
				roots, err := c.Roots()
				if err != nil {
					t.Fatal(err)
				}
				dir = roots[0]
			} else if err := c.Create(dir, sample("greet")); err != nil {
				t.Fatal(err)
			}
			e := one(t, c)
			if err := c.SetChatEnabled(e.Path, e.Digest, true); err != nil {
				t.Fatal(err)
			}
			switch action {
			case "disable":
				if err := c.SetEnabled(e.Path, false); err != nil {
					t.Fatal(err)
				}
				if err := c.SetEnabled(e.Path, true); err != nil {
					t.Fatal(err)
				}
			case "unregister":
				if err := c.Unregister(e.Path); err != nil {
					t.Fatal(err)
				}
				if err := c.Register(e.Path); err != nil {
					t.Fatal(err)
				}
			case "remove folder":
				if err := c.RemoveRoot(dir); err != nil {
					t.Fatal(err)
				}
				if err := c.AddRoot(dir); err != nil {
					t.Fatal(err)
				}
			}
			if one(t, c).ChatEnabled {
				t.Fatal("permission survived removal")
			}
		})
	}
}

func TestChatSpecSharesOnlyCommandAndInputDescriptions(t *testing.T) {
	e := mod.Entry{Path: "private", Manifest: sample("greet")}
	e.Fields = []mod.Field{{ID: "tone", Label: "Tone", Kind: "select", Default: "private", Options: []string{"soft", "loud"}}}
	e.Commands[0].Program = "private"
	e.Commands[0].Args = []string{"private"}
	spec := e.ChatSpec()
	data, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	const expected = `{"id":"greet","name":"Greeting","commands":[{"id":"greet","label":"Welcome"}],"fields":[{"id":"tone","label":"Tone","kind":"select","options":["soft","loud"]}]}`
	if string(data) != expected {
		t.Errorf("unexpected metadata %s", data)
	}
	spec.Fields[0].Options[0] = "changed"
	if e.Fields[0].Options[0] != "soft" {
		t.Error("shared mutable field state")
	}
}

func TestInitialValuesForChatAndForms(t *testing.T) {
	for _, sample := range []struct {
		field mod.Field
		want  string
	}{
		{mod.Field{Kind: "toggle"}, "false"},
		{mod.Field{Kind: "select", Options: []string{"A", "B"}}, "A"},
		{mod.Field{Kind: "select", Options: []string{"A", "B"}, Default: "B"}, "B"},
		{mod.Field{Kind: "text", Default: "Approved"}, "Approved"},
	} {
		if got := sample.field.Initial(); got != sample.want {
			t.Errorf("%s got %s, want %s", sample.field.Kind, got, sample.want)
		}
	}
}

func TestChatSharingUsesLiveConsentAndProviderIdentity(t *testing.T) {
	c, cfg := catalog(t)
	if err := c.Create(t.TempDir(), sample("greeting")); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	if e.CanShare("codex") {
		t.Error("shared without opt-in")
	}
	if err := c.SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	approved := one(t, c)
	if !approved.CanShare("codex") || !approved.CanShare("claude") || !approved.CanShare("ollama") {
		t.Fatal("cannot share approved spec")
	}
	if approved.CanShare("other") || approved.CanShare("offline") || approved.CanShare("") {
		t.Fatal("shared without a loaded provider")
	}
	if err := os.WriteFile(approved.Bindings[0].Path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if approved.CanShare("codex") || !approved.CanShare("claude") {
		t.Error("ignored changed binding")
	}
	other := mod.Open(cfg)
	one(t, other)
	if err := other.SetChatEnabled(e.Path, e.Digest, false); err != nil {
		t.Fatal(err)
	}
	if approved.CanShare("claude") {
		t.Fatal("shared after revocation")
	}
	if err := other.SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
		t.Fatal(err)
	}
	if approved.CanShare("claude") {
		t.Fatal("shared changed source")
	}
}

func TestChatRefusesUnavailableProvider(t *testing.T) {
	c, _ := catalog(t)
	if err := c.Create(t.TempDir(), sample("greeting")); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	if err := c.SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	e = one(t, c)
	for _, id := range []string{"", "offline", "other"} {
		if _, err := e.InvokeChat(id, "greet", nil); err == nil {
			t.Errorf("chat accepted %q", id)
		}
	}
}

func TestChatCannotAdvertiseChangedCommands(t *testing.T) {
	c, _ := catalog(t)
	folder := t.TempDir()
	program := filepath.Join(folder, "report")
	content := []byte("verified")
	if err := os.WriteFile(program, content, 0700); err != nil {
		t.Fatal(err)
	}
	m := sample("hello")
	m.Commands = append(m.Commands, mod.Command{ID: "show", Label: "Show", Action: "exec", Program: "report", SHA256: fmt.Sprintf("%x", sha256.Sum256(content))})
	if err := c.Create(folder, m); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	if err := c.SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	approved := one(t, c)
	approved.Commands[0].Label = "Unreviewed label"
	if approved.CanShare("codex") {
		t.Error("advertised modified names")
	}
	approved = one(t, c)
	if err := os.WriteFile(program, []byte("changed"), 0700); err != nil {
		t.Fatal(err)
	}
	if approved.CanShare("claude") {
		t.Error("offered Mod with changed executable")
	}
	if _, err := approved.InvokeChat("codex", "greet", nil); err == nil {
		t.Error("accepted stale Mod")
	}
}

func TestRestoreDoesNotReviveChatGrant(t *testing.T) {
	c, cfg := catalog(t)
	if err := c.Create(t.TempDir(), sample("hello")); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	if err := c.SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	if err := c.Save(e.Path, e.Digest, strings.Replace(e.Source, "Hello", "Hi", 1)); err != nil {
		t.Fatal(err)
	}
	changed := one(t, c)
	if err := c.Restore(changed.Path, changed.Digest); err != nil {
		t.Fatal(err)
	}
	if one(t, mod.Open(cfg)).ChatEnabled {
		t.Fatal("restore revived a prior chat permission")
	}
}
