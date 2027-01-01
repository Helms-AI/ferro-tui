package mod_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestAvailabilitySnapshot(t *testing.T) {
	e := mod.Entry{Manifest: sample("private"), CLI: true, Source: "private instructions", Path: "/private", ChatEnabled: true,
		Bindings: []mod.Binding{{Provider: "healthy"}, {Provider: "private-provider", Problem: "private problem", Path: "/private"}}}
	e.Fields[0].Default = "private"
	for _, tc := range []struct {
		provider string
		state    mod.AvailabilityState
	}{
		{"", mod.AvailabilityReady}, {"offline", mod.AvailabilityReady}, {"healthy", mod.AvailabilityReady}, {"missing", mod.AvailabilityUnbound}, {"private-provider", mod.AvailabilityBindingError},
	} {
		got := e.Availability(tc.provider)
		if got.State != tc.state || !got.ChatEnabled || e.Supports(tc.provider) != (got.State == mod.AvailabilityReady) {
			t.Fatal("inconsistent route", got)
		}
	}
	raw, err := json.Marshal(e.Availability("private-provider"))
	if err != nil || string(raw) != `{"state":"binding_error","chat_enabled":true}` {
		t.Fatal("expected only state and grant", err)
	}
	e.ChatEnabled = false
	if got := e.Availability("healthy"); got.State != mod.AvailabilityReady || got.ChatEnabled {
		t.Fatal("route granted Chat access")
	}
	e.Problem = "private"
	if e.Availability("offline").State != mod.AvailabilityBroken || e.Availability("healthy").State != mod.AvailabilityBroken {
		t.Fatal("ignored source problem")
	}
	e.Disabled = true
	if e.Availability("offline").State != mod.AvailabilityDisabled {
		t.Fatal("disabled should take priority")
	}
	if (mod.Entry{}).Availability("").State != mod.AvailabilityBroken {
		t.Fatal("missing identity")
	}
}

func TestAvailabilityBindingScan(t *testing.T) {
	c, e := exportSource(t, sample("brief"))
	if err := c.SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	e = one(t, c)
	if err := os.WriteFile(e.Bindings[0].Path, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if e.Availability("codex").State != mod.AvailabilityReady {
		t.Fatal("snapshot consulted disk")
	}
	next := one(t, c)
	if got := next.Availability("codex"); got.State != mod.AvailabilityBindingError || !got.ChatEnabled {
		t.Fatal("changed binding should retain source grant", got)
	}
	if next.Availability("claude").State != mod.AvailabilityReady || next.Availability("offline").State != mod.AvailabilityReady {
		t.Fatal("binding problem spread across providers")
	}
	if err := c.SetEnabled(e.Path, false); err != nil {
		t.Fatal(err)
	}
	if got := one(t, c).Availability("codex"); got.State != mod.AvailabilityDisabled || got.ChatEnabled {
		t.Fatal("disabled registration should clear grant")
	}
}
