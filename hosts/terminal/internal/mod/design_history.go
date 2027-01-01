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
	path    string
	key     *designKey
	content designContent
}

// Session history stores review questions separately from portable form designs.
type designContent struct {
	view           []Component
	form           *formDesign
	reviewQuestion string
}

func captureDesign(m Manifest) designContent {
	if m.SchemaVersion == dashboardVersion {
		return designContent{view: m.View}
	}
	form := portableForm(m)
	return designContent{form: &form, reviewQuestion: m.ReviewQuestion}
}

// DesignVersion identifies one choice within an exact, session-local history.
type DesignVersion struct {
	Title  string
	digest string
	list   designList
	index  int
}

func historyEligible(e Entry) bool {
	return !e.Disabled && !e.CLI && (e.SchemaVersion == dashboardVersion || renderOnlyForm(e.Manifest))
}

func sameDesignSource(a, b Entry) bool {
	return a.ID == b.ID && a.SchemaVersion == b.SchemaVersion && historyEligible(a) && historyEligible(b)
}

// recordDesigns runs under the catalog lock only after a scan is accepted.
// A broken edit retains its last valid Manifest, never the failed design.
func (c *Catalog) recordDesigns(entries []Entry, next map[string]Entry) {
	c.designs = slices.DeleteFunc(c.designs, func(d savedDesign) bool {
		return !sameDesignSource(c.previous[d.path], next[d.path])
	})
	for i := range entries {
		e := &entries[i]
		prior := c.previous[e.Path]
		if e.Problem != "" || prior.stable == "" || prior.stable == e.Source || !sameDesignSource(prior, *e) {
			continue
		}
		before, after := captureDesign(prior.Manifest), captureDesign(e.Manifest)
		if prior.Title == e.Title && reflect.DeepEqual(before, after) {
			continue
		}
		kept := 0
		c.designs = slices.DeleteFunc(c.designs, func(d savedDesign) bool {
			if d.path != e.Path {
				return false
			}
			if d.key.title == e.Title && reflect.DeepEqual(d.content, after) {
				return true
			}
			kept++
			return kept >= len(e.designs)
		})
		// prior comes from the immutable catalog snapshot, never the caller's entry.
		c.designs = slices.Insert(c.designs, 0, savedDesign{prior.Path, &designKey{prior.Title}, before})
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

var errDesignChanged = errors.New("Design history changed · reopen it")

func (e Entry) checkedDesigns() ([]savedDesign, Manifest, error) {
	if e.owner == nil || e.Problem != "" || !historyEligible(e) {
		return nil, Manifest{}, errDesignChanged
	}
	c := e.owner
	c.mu.Lock()
	defer c.mu.Unlock()
	current, err := c.current(e.Path, e.Digest, false)
	if err != nil || current.Problem != "" || !sameDesignSource(current, e) || current.designs != e.designs {
		return nil, Manifest{}, errDesignChanged
	}
	data, err := read(current.Path, sourceLimit)
	if err != nil || digest(data) != current.Digest {
		return nil, Manifest{}, errDesignChanged
	}
	var matches []savedDesign
	for _, d := range c.designs {
		if d.path == e.Path {
			matches = append(matches, d)
		}
	}
	return matches, current.Manifest, nil
}

// DesignCount reports only the scan snapshot, without checking files.
func (e Entry) DesignCount() int {
	if !historyEligible(e) || e.Problem != "" {
		return 0
	}
	for i, key := range e.designs {
		if key == nil {
			return i
		}
	}
	return len(e.designs)
}

// DesignHistory lists earlier distinct designs, newest first.
func (e Entry) DesignHistory() ([]DesignVersion, error) {
	designs, _, err := e.checkedDesigns()
	if err != nil {
		return nil, err
	}
	versions := make([]DesignVersion, len(designs))
	for i, d := range designs {
		versions[i] = DesignVersion{Title: d.key.title, digest: e.Digest, list: e.designs, index: i}
	}
	return versions, nil
}

// DesignAt rebuilds an independent preview without restoring registration or grants.
func (e Entry) DesignAt(version DesignVersion) (Manifest, error) {
	designs, current, err := e.checkedDesigns()
	if err != nil || version.digest != e.Digest || version.list != e.designs || version.index >= len(designs) {
		return Manifest{}, errDesignChanged
	}
	d := designs[version.index]
	if d.key.title != version.Title {
		return Manifest{}, errDesignChanged
	}
	if d.content.form != nil {
		preview := formDesignPreview(d.content.form.manifest(), current)
		preview.ReviewQuestion = d.content.reviewQuestion
		var draft Draft
		if err := draft.Push(preview); err != nil {
			return Manifest{}, errors.New("Previous form cannot fit in a preview")
		}
		return preview, nil
	}
	return Dashboard(d.key.title, d.content.view)
}
