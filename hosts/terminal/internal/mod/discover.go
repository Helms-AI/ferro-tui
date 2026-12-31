package mod

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Each PATH directory contributes only its opt-in sidecars. A watched Mod
// collection can also hold mod.json or a direct child folder per Mod.
type discovery struct {
	entries []Entry
	seen    map[string]bool
}

func (d *discovery) add(path, problem string) {
	if d.seen[path] {
		return
	}
	d.seen[path] = true
	d.entries = append(d.entries, Entry{Path: path, Problem: problem, CLI: companion(path) != ""})
}
func (d *discovery) directory(ctx context.Context, path string, collection bool) {
	dir, err := folder(path)
	if err != nil || collection && dir != path {
		if collection {
			d.add(path, "Mod folder is unavailable · "+filepath.Base(path))
		}
		return
	}
	children, err := os.ReadDir(dir)
	if err != nil {
		if collection {
			d.add(path, "Cannot read folder · "+filepath.Base(dir))
		}
		return
	}
	for _, item := range children {
		if ctx.Err() != nil {
			return
		}
		name := item.Name()
		if strings.HasPrefix(name, ".") || !safe(name, 256) {
			continue
		}
		candidate := filepath.Join(dir, name)
		switch {
		case companion(name) != "":
			if !collection && !available(companion(candidate)) {
				continue
			}
			d.add(candidate, "")
		case collection && name == manifestName:
			d.add(candidate, "")
		case collection && item.IsDir():
			child := filepath.Join(candidate, manifestName)
			if _, err := os.Lstat(child); err == nil {
				d.add(child, "")
			}
		}
	}
}

func (r registry) discover(ctx context.Context) []Entry {
	d := discovery{seen: make(map[string]bool)}
	for _, skip := range r.Excluded {
		d.seen[skip] = true
	}
	for _, file := range r.Paths {
		d.add(file, "")
	}
	for _, root := range r.Roots {
		d.directory(ctx, root, true)
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if ctx.Err() != nil {
			break
		}
		if filepath.IsAbs(dir) {
			d.directory(ctx, dir, false)
		}
	}
	for i := range d.entries {
		d.entries[i].Disabled = slices.Contains(r.Disabled, d.entries[i].Path)
	}
	return d.entries
}

func available(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0
}

func (e *Entry) inspect(prior Entry) error {
	if e.Problem != "" {
		return errors.New(e.Problem)
	}
	data, err := read(e.Path, sourceLimit)
	if err != nil {
		return fmt.Errorf("%s · %w", filepath.Base(e.Path), err)
	}
	e.Source, e.Digest = string(data), digest(data)
	m, err := e.parse(e.Source)
	if err != nil {
		return err
	}
	e.Manifest = m
	if e.CLI && !available(companion(e.Path)) {
		return errors.New("CLI executable unavailable")
	}
	for _, cmd := range m.Commands {
		if cmd.Action == "exec" {
			program, err := e.program(cmd, prior.checked)
			if err != nil {
				return err
			}
			e.checked = append(e.checked, program)
		}
	}
	return nil
}

func clone(e Entry) Entry {
	e.Fields = slices.Clone(e.Fields)
	for i := range e.Fields {
		e.Fields[i].Options = slices.Clone(e.Fields[i].Options)
	}
	e.Commands = slices.Clone(e.Commands)
	for i := range e.Commands {
		e.Commands[i].Args = slices.Clone(e.Commands[i].Args)
	}
	e.Bindings = slices.Clone(e.Bindings)
	for i := range e.Bindings {
		e.Bindings[i].Commands = slices.Clone(e.Bindings[i].Commands)
	}
	return e
}

// Scan reconciles the current registry and provider list. Only publish a
// snapshot after all sources have been considered. A failed file keeps the
// previous UI, with execution disabled, until that file is fixed.
func (c *Catalog) Scan(ctx context.Context, providers []string, report func(Progress)) ([]Entry, error) {
	c.scan.Lock()
	defer c.scan.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var r registry
	var original string
	dir, err := c.config(false)
	if err == nil {
		r, original, err = readRegistry(dir)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	entries := r.discover(ctx)
	claimed := map[string]string{}
	next := make(map[string]Entry, len(entries))
	for i := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		e := &entries[i]
		prior := c.previous[e.Path]
		err = e.inspect(prior)
		// A failed edit or a disable must not let a second entry inherit
		// this Mod's commands, pane or current form values.
		id := e.ID
		if err != nil && prior.ID != "" {
			id = prior.ID
		}
		if owner := claimed[id]; owner != "" {
			if err == nil {
				err = fmt.Errorf("duplicate ID %s · already registered at %s", id, owner)
			}
		} else if id != "" {
			claimed[id] = e.Path
		}
		if err == nil && !e.Disabled {
			if dir == "" {
				dir, err = c.config(true)
			}
			if err == nil {
				err = e.connect(ctx, dir, providers, prior, report)
			}
		}
		if err != nil {
			if prior.ID != "" {
				e.Manifest = clone(prior).Manifest
			}
			e.Problem = err.Error()
			e.Bindings = nil
			if report != nil && (prior.Problem != e.Problem || prior.Digest != e.Digest) {
				report(Progress{Step: 2, Total: 5, Message: e.Problem, Path: e.Path})
			}
		}
		e.revisions(prior)
		next[e.Path] = clone(*e)
		e.owner = c
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if dir != "" {
		_, current, err := readRegistry(dir)
		if err != nil {
			return nil, err
		}
		if current != original {
			return nil, errors.New("Mod locations changed · scan again")
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.previous = next
	return entries, nil
}

// Keep at most one prior revision. Invalid intermediate writes and repeated
// scans must not erase the last valid source.
func (e *Entry) revisions(prior Entry) {
	if e.CLI {
		return
	}
	e.stable, e.restore = prior.stable, prior.restore
	if e.Source != prior.stable {
		e.restore = prior.stable
		if e.Problem == "" {
			e.stable = e.Source
		}
	}
	e.CanRestore = e.restore != "" && e.restore != e.Source && e.Digest != ""
}
