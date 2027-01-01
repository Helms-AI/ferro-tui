package mod

import (
	"context"
	"errors"
	"slices"
)

var errReviewChanged = errors.New("Mod changed · review it again")

// reviewedEntry runs inside a locked registry change. A reviewed path must
// still be registered, unambiguous and backed by the exact same file.
func (c *Catalog) reviewedEntry(r *registry, snapshot Entry, requireHealthy bool) (Entry, error) {
	e, ok := c.previous[snapshot.Path]
	if !ok || snapshot.owner != c || snapshot.ID == "" || snapshot.ID != e.ID || snapshot.CLI != e.CLI ||
		snapshot.Digest != e.Digest || !validDigest.MatchString(e.Digest) || snapshot.Source != e.Source ||
		snapshot.Disabled != e.Disabled || snapshot.Problem != e.Problem {
		return Entry{}, errReviewChanged
	}

	entries := r.discover(context.Background())
	i := slices.IndexFunc(entries, func(candidate Entry) bool { return candidate.Path == e.Path })
	if i < 0 || entries[i].Disabled != e.Disabled || entries[i].CLI != e.CLI || c.checkIDIn(entries, e.ID, e.Path) != nil {
		return Entry{}, errReviewChanged
	}
	if requireHealthy {
		// Recheck executable companions too. Disabling a broken Mod only needs
		// the reviewed source to still be present.
		live := entries[i]
		if e.Problem != "" || live.inspect(e) != nil || live.Digest != e.Digest || live.ID != e.ID {
			return Entry{}, errReviewChanged
		}
	} else {
		raw, err := read(e.Path, sourceLimit)
		if err != nil || digest(raw) != e.Digest {
			return Entry{}, errReviewChanged
		}
	}
	return e, nil
}

// SetReviewedEnabled applies one reviewed activation change. It never grants
// permission to share the Mod with a provider.
func (c *Catalog) SetReviewedEnabled(snapshot Entry, enabled bool) error {
	return c.change(func(r *registry) error {
		e, err := c.reviewedEntry(r, snapshot, enabled)
		if err != nil || e.Disabled != enabled {
			return errReviewChanged
		}
		if enabled {
			r.forgetChat(e.Path)
		}
		r.setEnabled(e.Path, enabled)
		return nil
	})
}
