package mod

import (
	"errors"
	"reflect"
	"slices"
)

const sessionDesignLimit = 64

// Keep the views in the catalog only. A stale menu holds small identity tokens,
// so evicted designs can be collected even when a confirmation is still open.
type designKey struct{ title string }
type designList [3]*designKey

type savedDesign struct {
	path string
	key  *designKey
	view []Component
}

// DesignVersion identifies one choice within an exact, session-local history.
type DesignVersion struct {
	Title  string
	digest string
	list   designList
	index  int
}

func sameDashboard(a, b Entry) bool {
	return !a.Disabled && !a.CLI && a.SchemaVersion == dashboardVersion &&
		!b.Disabled && !b.CLI && b.SchemaVersion == dashboardVersion && a.ID == b.ID
}

// recordDesigns runs under the catalog lock only after a scan is accepted.
// A broken edit retains its last valid Manifest, never the failed design.
func (c *Catalog) recordDesigns(entries []Entry, next map[string]Entry) {
	c.designs = slices.DeleteFunc(c.designs, func(d savedDesign) bool {
		return !sameDashboard(c.previous[d.path], next[d.path])
	})
	for i := range entries {
		e := &entries[i]
		prior := c.previous[e.Path]
		if e.Problem != "" || prior.stable == "" || prior.stable == e.Source || !sameDashboard(prior, *e) {
			continue
		}
		if prior.Title == e.Title && reflect.DeepEqual(prior.View, e.View) {
			continue
		}
		kept := 0
		c.designs = slices.DeleteFunc(c.designs, func(d savedDesign) bool {
			if d.path != e.Path {
				return false
			}
			if d.key.title == e.Title && reflect.DeepEqual(d.view, e.View) {
				return true
			}
			kept++
			return kept >= len(e.designs)
		})
		// prior comes from the immutable catalog snapshot, never the caller's entry.
		c.designs = slices.Insert(c.designs, 0, savedDesign{prior.Path, &designKey{prior.Title}, prior.View})
		if len(c.designs) > sessionDesignLimit {
			c.designs = slices.Delete(c.designs, sessionDesignLimit, len(c.designs))
		}
	}
	for _, d := range c.designs {
		e := next[d.path]
		for i, key := range e.designs {
			if key == nil {
				e.designs[i] = d.key
				break
			}
		}
		next[d.path] = e
	}
	for i := range entries {
		entries[i].designs = next[entries[i].Path].designs
	}
}

var errDesignChanged = errors.New("Dashboard history changed · reopen it")

func (e Entry) checkedDesigns() ([]savedDesign, error) {
	if e.owner == nil || e.Problem != "" || e.CLI || e.Disabled || e.SchemaVersion != dashboardVersion {
		return nil, errDesignChanged
	}
	c := e.owner
	c.mu.Lock()
	defer c.mu.Unlock()
	current, err := c.current(e.Path, e.Digest, false)
	if err != nil || current.Problem != "" || !sameDashboard(current, e) || current.designs != e.designs {
		return nil, errDesignChanged
	}
	data, err := read(current.Path, sourceLimit)
	if err != nil || digest(data) != current.Digest {
		return nil, errDesignChanged
	}
	var matches []savedDesign
	for _, d := range c.designs {
		if d.path == e.Path {
			matches = append(matches, d)
		}
	}
	return matches, nil
}

// DashboardHistory lists earlier distinct designs, newest first.
func (e Entry) DashboardHistory() ([]DesignVersion, error) {
	designs, err := e.checkedDesigns()
	if err != nil {
		return nil, err
	}
	versions := make([]DesignVersion, len(designs))
	for i, d := range designs {
		versions[i] = DesignVersion{Title: d.key.title, digest: e.Digest, list: e.designs, index: i}
	}
	return versions, nil
}

// DashboardAt rebuilds an independent preview without restoring registration or grants.
func (e Entry) DashboardAt(version DesignVersion) (Manifest, error) {
	designs, err := e.checkedDesigns()
	if err != nil || version.digest != e.Digest || version.list != e.designs || version.index >= len(designs) {
		return Manifest{}, errDesignChanged
	}
	d := designs[version.index]
	if d.key.title != version.Title {
		return Manifest{}, errDesignChanged
	}
	return Dashboard(d.key.title, d.view)
}
