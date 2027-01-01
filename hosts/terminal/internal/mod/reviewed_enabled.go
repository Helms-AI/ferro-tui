package mod

import (
	"context"
	"errors"
	"slices"
)

// SetReviewedEnabled applies one reviewed activation change. It never grants
// permission to share the Mod with a provider.
func (c *Catalog) SetReviewedEnabled(snapshot Entry, enabled bool) error {
	return c.change(func(r *registry) error {
		changed := errors.New("Mod changed · review it again")
		e, ok := c.previous[snapshot.Path]
		if !ok || snapshot.owner != c || snapshot.ID == "" || snapshot.ID != e.ID || snapshot.CLI != e.CLI ||
			snapshot.Digest != e.Digest || !validDigest.MatchString(e.Digest) || snapshot.Source != e.Source ||
			snapshot.Disabled != e.Disabled || e.Disabled != enabled || snapshot.Problem != e.Problem {
			return changed
		}

		entries := r.discover(context.Background())
		i := slices.IndexFunc(entries, func(candidate Entry) bool { return candidate.Path == e.Path })
		if i < 0 || entries[i].Disabled != e.Disabled || entries[i].CLI != e.CLI || c.checkIDIn(entries, e.ID, e.Path) != nil {
			return changed
		}
		if enabled {
			// Recheck executable companions too. Disabling a broken Mod only needs
			// the reviewed source to still be present.
			live := entries[i]
			if e.Problem != "" || live.inspect(e) != nil || live.Digest != e.Digest || live.ID != e.ID {
				return changed
			}
			r.forgetChat(e.Path)
		} else {
			raw, err := read(e.Path, sourceLimit)
			if err != nil || digest(raw) != e.Digest {
				return changed
			}
		}
		r.setEnabled(e.Path, enabled)
		return nil
	})
}
