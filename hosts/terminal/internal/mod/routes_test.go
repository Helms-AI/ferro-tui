package mod_test

import (
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func damageBinding(t *testing.T, c *mod.Catalog) mod.Entry {
	t.Helper()
	if err := c.Create(t.TempDir(), sample("hello")); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	if err := os.WriteFile(e.Bindings[1].Path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	return one(t, c)
}

func TestDamagedProviderDoesNotBlockOtherRoutes(t *testing.T) {
	c, _ := catalog(t)
	e := damageBinding(t, c)
	if e.Problem != "" || len(e.Bindings) != 3 {
		t.Fatalf("provider error blocked all routes %s", e.Problem)
	}
	if !e.Supports("codex") || !e.Supports("offline") || !e.Supports("ollama") || e.Supports("claude") {
		t.Fatalf("wrong routes %+v", e.Bindings)
	}
	for _, provider := range []string{"offline", "codex", "ollama"} {
		if _, err := e.Invoke(provider, "greet", nil); err != nil {
			t.Errorf("%s %v", provider, err)
		}
	}
	if _, err := e.Invoke("claude", "greet", nil); err == nil {
		t.Fatal("ran damaged route")
	}
	data, err := os.ReadFile(e.Bindings[1].Path)
	if err != nil || string(data) != "{}" {
		t.Fatalf("replaced without confirmation %q %v", data, err)
	}
}

func TestRepairRequiresObservedFailureAndPreservesPeers(t *testing.T) {
	c, _ := catalog(t)
	damaged := damageBinding(t, c)
	if damaged.Bindings[1].Problem == "" || damaged.Bindings[1].ObservedDigest == "" {
		t.Fatalf("no repair target %+v", damaged.Bindings)
	}
	if err := damaged.RepairBinding("codex"); err == nil {
		t.Error("rewrote healthy binding")
	}
	if err := damaged.RetryBinding("claude"); err == nil {
		t.Fatal("retry overwrote modified bytes")
	}
	claude := damaged.Bindings[1].Path
	if err := os.WriteFile(claude, []byte("another edit"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := damaged.RepairBinding("claude"); err == nil {
		t.Fatal("overwrote intervening edit")
	}
	current := one(t, c)
	if err := damaged.RepairBinding("claude"); err == nil {
		t.Fatal("accepted stale repair after scan")
	}
	codex := current.Bindings[0].Path
	before, err := os.Stat(codex)
	if err != nil {
		t.Fatal(err)
	}
	if err := current.RepairBinding("claude"); err != nil {
		t.Fatal(err)
	}
	if err := current.RepairBinding("claude"); err == nil {
		t.Fatal("replayed repair")
	}
	if _, err := one(t, c).Invoke("claude", "greet", nil); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(codex)
	if err != nil || !os.SameFile(before, after) || before.ModTime() != after.ModTime() {
		t.Error("modified healthy binding")
	}
}

func TestRetryLinkedBindingRefusesReplacement(t *testing.T) {
	c, _ := catalog(t)
	damaged := damageBinding(t, c)
	claude := damaged.Bindings[1].Path
	if err := os.Remove(claude); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(damaged.Bindings[0].Path, claude); err != nil {
		t.Fatal(err)
	}
	if err := damaged.RepairBinding("claude"); err == nil {
		t.Fatal("replaced symlink")
	}
	blocked := one(t, c)
	if blocked.Supports("claude") || !blocked.Supports("codex") || blocked.Bindings[1].ObservedDigest != "" {
		t.Fatal("unsafe route state")
	}
	if err := blocked.RetryBinding("claude"); err == nil {
		t.Fatal("followed symlink")
	}
	if err := os.Remove(claude); err != nil {
		t.Fatal(err)
	}
	if err := blocked.RetryBinding("claude"); err != nil {
		t.Fatal(err)
	}
	if !one(t, c).Supports("claude") {
		t.Fatal("retry failed")
	}
}
