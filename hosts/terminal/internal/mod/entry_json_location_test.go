package mod_test

import (
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestEntryJSONLocation(t *testing.T) {
	c, cfg := catalog(t)
	if err := c.Create(t.TempDir(), sample("greet")); err != nil {
		t.Fatal(err)
	}
	good := one(t, c)
	if good.JSONLocation() != nil {
		t.Fatal("valid source has a diagnostic")
	}
	change := func(src string) mod.Entry {
		t.Helper()
		if err := os.WriteFile(good.Path, []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
		e := one(t, c)
		if e.Problem == "" || e.ID != good.ID || e.Source != src || e.Digest == good.Digest || !e.CanRestore {
			t.Fatal("expected current damaged source and previous design")
		}
		return e
	}
	const prefix = "{\r\n  \"title\": \"Café\",\r\n  \"menu\": "
	broken := change(prefix + "!}")
	unknown := change(`{"private":true}`)
	loc := broken.JSONLocation()
	if loc == nil || !loc.Exact() || loc.Line != 3 || loc.Offset != len(prefix) || loc.Hint() != "Check JSON" {
		t.Fatal("expected precise error for the captured source", loc)
	}
	loc.Line = 99
	if again := broken.JSONLocation(); again == nil || again.Line != 3 {
		t.Fatal("shared mutable diagnostic")
	}
	if loc := unknown.JSONLocation(); loc == nil || loc.Exact() || loc.Hint() != "Unknown field" {
		t.Fatal("incorrect unknown key diagnostic", loc)
	}
	if loc := change("{}").JSONLocation(); loc != nil {
		t.Fatal("schema error treated as syntax", loc)
	}
	empty := change("")
	if loc := empty.JSONLocation(); loc == nil || loc.Hint() != "Missing value" || loc.Exact() {
		t.Fatal("empty source needs a safe hint", loc)
	}
	first := one(t, mod.Open(cfg))
	if loc := first.JSONLocation(); loc == nil || first.CanRestore || first.ID != "" {
		t.Fatal("diagnostic depends on previous valid source")
	}
	if err := c.Restore(empty.Path, empty.Digest); err != nil {
		t.Fatal(err)
	}
	if restored := one(t, c); restored.Source != good.Source || restored.JSONLocation() != nil {
		t.Fatal("diagnostic survived repair")
	}
}

func TestEntryJSONLocationUnavailable(t *testing.T) {
	for _, e := range []mod.Entry{
		{Problem: "read failed"},
		{Problem: "bad companion", CLI: true, Source: "{", Digest: "read"},
		{Problem: "unrelated", Source: "{}", Digest: "read"},
	} {
		if e.JSONLocation() != nil {
			t.Fatal("unexpected manifest diagnostic")
		}
	}
}
