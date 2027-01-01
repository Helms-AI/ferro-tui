package mod

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"golang.org/x/sys/unix"
)

const (
	maxRegistry  = 256 << 10
	manifestName = "mod.json"
	cliSuffix    = ".ferro-mod.json"
	pluginSuffix = ".plugin.json"
)

type chatGrant struct {
	Path   string `json:"path"`
	ID     string `json:"id"`
	Digest string `json:"source_sha256"`
}

type registry struct {
	Chat     []chatGrant `json:"chat,omitempty"`
	Paths    []string    `json:"paths,omitempty"`
	Roots    []string    `json:"roots,omitempty"`
	Disabled []string    `json:"disabled,omitempty"`
	Excluded []string    `json:"excluded,omitempty"`
}

// Catalog tracks registered locations and keeps the last valid UI for an
// invalid edit. Entries returned by Scan are independent snapshots.
type Catalog struct {
	designs  []savedDesign
	scan     sync.Mutex
	dir      string
	mu       sync.Mutex
	previous map[string]Entry
}

func Open(configDir string) *Catalog {
	return &Catalog{dir: configDir, previous: make(map[string]Entry)}
}

func (c *Catalog) config(create bool) (string, error) {
	if c.dir == "" {
		return "", errors.New("no configuration directory")
	}
	if create {
		if err := os.MkdirAll(c.dir, 0700); err != nil {
			return "", err
		}
	}
	return folder(c.dir)
}

func readRegistry(dir string) (registry, string, error) {
	var r registry
	b, err := read(filepath.Join(dir, "mods.json"), maxRegistry)
	if errors.Is(err, os.ErrNotExist) {
		return r, "", nil
	}
	if err != nil {
		return r, "", err
	}
	if err = decode(b, &r); err != nil {
		return r, "", fmt.Errorf("mods.json · %w", err)
	}
	for _, paths := range [][]string{r.Paths, r.Roots, r.Disabled, r.Excluded} {
		for _, p := range paths {
			if !filepath.IsAbs(p) || filepath.Clean(p) != p || !safe(p, 4096) {
				return r, "", errors.New("invalid registered location")
			}
		}
	}
	for _, grant := range r.Chat {
		if !filepath.IsAbs(grant.Path) || filepath.Clean(grant.Path) != grant.Path || !safe(grant.Path, 4096) || !validID.MatchString(grant.ID) || !validDigest.MatchString(grant.Digest) {
			return r, "", errors.New("invalid Mod chat permission")
		}
	}
	for _, path := range r.Paths {
		name := filepath.Base(path)
		if name != manifestName && companion(name) == "" {
			return r, "", errors.New("registered path must name a Mod manifest")
		}
	}
	return r, digest(b), nil
}

func add(list []string, path string) []string {
	if slices.Contains(list, path) {
		return list
	}
	return append(list, path)
}
func remove(list []string, path string) []string {
	return slices.DeleteFunc(list, func(s string) bool { return s == path })
}

func (c *Catalog) change(update func(*registry) error) error {
	return c.update(update, nil)
}

// Mount registration and manifest edits on the same directory lock. Two
// running workspaces must not both claim an ID during a save or restore.
func (c *Catalog) locked(fn func(string, registry, string) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	dir, err := c.config(true)
	if err != nil {
		return err
	}
	// Serialize registration across running workspaces without lock files.
	lock, err := unix.Open(dir, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer unix.Close(lock)
	if err = unix.Flock(lock, unix.LOCK_EX); err != nil {
		return err
	}
	r, prior, err := readRegistry(dir)
	if err != nil {
		return err
	}
	return fn(dir, r, prior)
}

// Publish the registration under a directory lock before the new source.
// A failed create restores the earlier registration and never removes a
// user's file, even if another process won the race to write mod.json.
func (c *Catalog) update(update func(*registry) error, create func() error) error {
	return c.locked(func(dir string, r registry, prior string) error {
		var err error
		var before []byte
		if create != nil {
			before, err = json.MarshalIndent(r, "", "  ")
			if err != nil {
				return err
			}
		}
		if err = update(&r); err != nil {
			return err
		}
		data, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			return err
		}
		if len(data) > maxRegistry {
			return errors.New("Mod registry full")
		}
		name := filepath.Join(dir, "mods.json")
		changed := digest(data) != prior
		if changed {
			if err = publish(name, data, prior); err != nil {
				return err
			}
		}
		if create != nil {
			if err = create(); err != nil && changed {
				return errors.Join(err, publish(name, before, digest(data)))
			}
		}
		return err
	})
}

func (r *registry) register(path string) {
	r.Paths = add(r.Paths, path)
	r.Excluded = remove(r.Excluded, path)
	r.Disabled = remove(r.Disabled, path)
}

func (c *Catalog) checkID(r registry, id, editingPath string) error {
	return c.checkIDIn(r.discover(context.Background()), id, editingPath)
}

func (c *Catalog) checkIDIn(entries []Entry, id, editingPath string) error {
	for _, candidate := range entries {
		if candidate.Path == editingPath {
			continue
		}
		found := c.previous[candidate.Path].Manifest
		if data, err := read(candidate.Path, sourceLimit); err == nil {
			if m, err := candidate.parse(string(data)); err == nil {
				found = m
			}
		}
		if found.ID == id {
			return fmt.Errorf("Mod ID %s already registered at %s", id, candidate.Path)
		}
	}
	return nil
}

// Create scaffolds exactly one file in a user-selected folder. A preexisting
// mod.json is never replaced, even by a second concurrent wizard.
func (c *Catalog) Create(path string, m Manifest) error {
	if err := Validate(m); err != nil {
		return err
	}
	source, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	source = append(source, '\n')
	if len(source) > sourceLimit {
		return errors.New("manifest exceeds 16 KiB")
	}
	if !safe(path, 4096) || path == "" {
		return errors.New("choose a folder")
	}
	var target string
	return c.update(func(r *registry) error {
		if err := c.checkID(*r, m.ID, ""); err != nil {
			return err
		}
		if err := os.MkdirAll(path, 0700); err != nil {
			return err
		}
		dir, err := folder(path)
		if err != nil {
			return err
		}
		target = filepath.Join(dir, manifestName)
		if _, err := os.Lstat(target); err == nil {
			return errors.New("mod.json already exists · load this Mod or choose another folder")
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		r.register(target)
		return nil
	}, func() error { return publish(target, source, "") })
}

func selectedPath(path string) (string, error) {
	if i, err := os.Stat(path); err == nil && i.IsDir() {
		path = filepath.Join(path, manifestName)
	}
	name := filepath.Base(path)
	if name != manifestName && companion(name) == "" {
		return "", errors.New("choose a folder containing mod.json")
	}
	dir, err := folder(filepath.Dir(path))
	if err != nil {
		return "", err
	}
	target := filepath.Join(dir, name)
	if _, err = read(target, sourceLimit); err != nil {
		return "", fmt.Errorf("%s · %w", name, err)
	}
	return target, nil
}

func (c *Catalog) Register(path string) error {
	target, err := selectedPath(path)
	if err != nil {
		return err
	}
	return c.change(func(r *registry) error { r.register(target); return nil })
}
func (c *Catalog) AddRoot(path string) error {
	dir, err := folder(path)
	if err != nil {
		return err
	}
	return c.change(func(r *registry) error { r.Roots = add(r.Roots, dir); return nil })
}
func (c *Catalog) SetEnabled(path string, enabled bool) error {
	if !filepath.IsAbs(path) || !safe(path, 4096) {
		return errors.New("invalid Mod path")
	}
	return c.change(func(r *registry) error {
		r.setEnabled(path, enabled)
		return nil
	})
}

func (r *registry) setEnabled(path string, enabled bool) {
	if enabled {
		r.Disabled = remove(r.Disabled, path)
	} else {
		r.Disabled = add(r.Disabled, path)
		r.forgetChat(path)
	}
}

// Unregister leaves the user's files untouched. Remember exclusions so a
// directory watch or PATH scan cannot re-enable a removed entry.
func (c *Catalog) Unregister(path string) error {
	if !filepath.IsAbs(path) || !safe(path, 4096) {
		return errors.New("invalid Mod path")
	}
	return c.change(func(r *registry) error {
		if slices.Contains(r.Roots, path) {
			r.removeRoot(path)
			return nil
		}
		r.Paths = remove(r.Paths, path)
		r.Disabled = remove(r.Disabled, path)
		r.Excluded = add(r.Excluded, path)
		r.forgetChat(path)
		return nil
	})
}

func (c *Catalog) current(path, expectedDigest string, editing bool) (Entry, error) {
	e, ok := c.previous[path]
	if !ok || !validDigest.MatchString(expectedDigest) || e.Digest != expectedDigest {
		return Entry{}, errors.New("Mod changed · reload before continuing")
	}
	dir, err := c.config(false)
	if err != nil {
		return Entry{}, err
	}
	r, _, err := readRegistry(dir)
	if err != nil {
		return Entry{}, err
	}
	parent := filepath.Dir(path)
	fromRoot := slices.Contains(r.Roots, parent) || !e.CLI && slices.Contains(r.Roots, filepath.Dir(parent))
	registered := slices.Contains(r.Paths, path) || fromRoot
	if e.CLI && !registered {
		for _, location := range filepath.SplitList(os.Getenv("PATH")) {
			if !filepath.IsAbs(location) {
				continue
			}
			if dir, err := folder(location); err == nil && dir == parent {
				registered = true
				break
			}
		}
	}
	if e.CLI && !available(companion(path)) {
		return Entry{}, errors.New("CLI executable unavailable")
	}
	if slices.Contains(r.Excluded, path) || !registered {
		return Entry{}, errors.New("Mod no longer registered")
	}
	if !editing && slices.Contains(r.Disabled, path) {
		return Entry{}, errors.New("Mod disabled")
	}
	if editing && e.CLI {
		return Entry{}, errors.New("CLI manifests are read-only")
	}
	e.ChatEnabled = r.chatEnabled(e)
	return e, nil
}

// Save updates an editor snapshot only if it still matches on disk.
func (c *Catalog) Save(path, expectedDigest, source string) error {
	return c.edit(path, expectedDigest, source, false, nil)
}

// Restore replaces the current file with its most recent valid predecessor
// from this session. Refuse a stale or externally changed editor snapshot.
func (c *Catalog) Restore(path, expectedDigest string) error {
	return c.edit(path, expectedDigest, "", true, nil)
}

// RestoreReviewed restores only the predecessor offered by this catalog when
// the user opened the confirmation. A digest can recur after another edit.
func (c *Catalog) RestoreReviewed(snapshot Entry) error {
	return c.edit(snapshot.Path, snapshot.Digest, "", true, &snapshot)
}

func (c *Catalog) edit(path, expectedDigest, source string, restore bool, reviewed *Entry) error {
	return c.update(func(r *registry) error {
		e, err := c.current(path, expectedDigest, true)
		if err != nil {
			return err
		}
		if restore {
			if reviewed != nil && (reviewed.owner != c || reviewed.CLI || reviewed.Disabled || !reviewed.CanRestore ||
				reviewed.Path != e.Path || reviewed.ID != e.ID || reviewed.Source != e.Source || reviewed.restore != e.restore ||
				e.Disabled || slices.Contains(r.Disabled, path)) {
				return errors.New("Mod changed · review the previous version again")
			}
			if !e.CanRestore {
				return errors.New("no previous version available")
			}
			source = e.restore
		}
		m, err := parseManifest(source)
		if err != nil {
			return err
		}
		if err = c.checkID(*r, m.ID, path); err != nil {
			return err
		}
		if digest([]byte(source)) != expectedDigest {
			r.forgetChat(path)
		}
		return nil
	}, func() error {
		return publish(path, []byte(source), expectedDigest)
	})
}

func (c *Catalog) Roots() ([]string, error) {
	dir, err := c.config(false)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r, _, err := readRegistry(dir)
	if err != nil {
		return nil, err
	}
	return r.Roots, nil
}

// RemoveRoot accepts a saved path even if the volume is offline.
func (c *Catalog) RemoveRoot(path string) error {
	return c.change(func(r *registry) error {
		if !slices.Contains(r.Roots, path) {
			return errors.New("folder is no longer watched")
		}
		r.removeRoot(path)
		return nil
	})
}

func (r *registry) removeRoot(path string) {
	r.Roots = remove(r.Roots, path)
	r.Chat = slices.DeleteFunc(r.Chat, func(g chatGrant) bool {
		parent := filepath.Dir(g.Path)
		return parent == path || filepath.Dir(parent) == path
	})
}
