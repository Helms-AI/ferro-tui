package mod_test

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRestoreReviewed(t *testing.T) {
	for _, kind := range []string{"valid", "broken", "predecessor changed", "foreign owner", "disabled", "unregistered", "external edit", "wrong ID", "wrong path", "no history"} {
		t.Run(kind, func(t *testing.T) {
			c, cfg := catalog(t)
			if err := c.Create(t.TempDir(), sample("review")); err != nil {
				t.Fatal(err)
			}
			a := one(t, c)
			current := strings.Replace(a.Source, "Hello", "Current", 1)
			if kind == "broken" {
				current = "{"
			}
			var other *mod.Catalog
			if kind == "foreign owner" {
				other = mod.Open(cfg)
				one(t, other)
			}
			put := func(source string) {
				t.Helper()
				if err := os.WriteFile(a.Path, []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
			}
			put(current)
			b := one(t, c)
			if !b.CanRestore {
				t.Fatal("missing predecessor")
			}
			review := b
			var err error
			switch kind {
			case "valid", "broken":
				one(t, c) // Unchanged scans should leave the confirmation valid.
				if err := c.RestoreReviewed(b); err != nil {
					t.Fatal(err)
				}
				if got := one(t, c); got.Source != a.Source || got.Problem != "" {
					t.Fatal("expected original source")
				}
				return
			case "predecessor changed":
				put(strings.Replace(a.Source, "Hello", "Intermediate", 1))
				one(t, c)
				put(current)
				fresh := one(t, c)
				if fresh.Digest != b.Digest || !fresh.CanRestore {
					t.Fatal("expected recurring digest")
				}
			case "foreign owner":
				review = one(t, other)
				if !review.CanRestore || review.Digest != b.Digest {
					t.Fatal("expected identical history in second catalog")
				}
			case "disabled":
				err = c.SetEnabled(b.Path, false)
			case "unregistered":
				err = c.Unregister(b.Path)
			case "external edit":
				current += " "
				put(current)
			case "wrong ID":
				review.ID = "different"
			case "wrong path":
				review.Path = review.Path + ".missing"
			case "no history":
				review = a
				review.Digest = b.Digest
				review.Source = b.Source
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := c.RestoreReviewed(review); err == nil {
				t.Fatal("restored an unreviewed source")
			}
			if got, err := os.ReadFile(a.Path); err != nil || string(got) != current {
				t.Fatal("rejection modified current file", err)
			}
		})
	}
}
