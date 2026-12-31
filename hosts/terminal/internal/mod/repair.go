package mod

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
)

// RetryBinding rechecks one failed route. As in discovery, only a missing
// binding may be created. Refresh the catalog to activate the result.
func (e Entry) RetryBinding(providerID string) error {
	return e.recoverBinding(providerID, false)
}

// RepairBinding replaces only the exact modified bytes observed at scan.
// The caller must confirm the replacement first, then refresh the catalog.
func (e Entry) RepairBinding(providerID string) error {
	return e.recoverBinding(providerID, true)
}

func (e Entry) recoverBinding(providerID string, replace bool) error {
	find := func(b Binding) bool { return b.Provider == providerID }
	i := slices.IndexFunc(e.Bindings, find)
	if e.owner == nil || i < 0 || e.Bindings[i].Problem == "" {
		return errors.New("Select a failed provider binding")
	}
	reviewed := e.Bindings[i]
	return e.owner.locked(func(dir string, _ registry, _ string) error {
		current, err := e.owner.current(e.Path, e.Digest, false)
		if err != nil {
			return err
		}
		raw, err := read(current.Path, sourceLimit)
		if err != nil || digest(raw) != current.Digest || current.Problem != "" || current.Disabled {
			return errors.New("Mod changed · rescan before repair")
		}
		i := slices.IndexFunc(current.Bindings, find)
		if i < 0 {
			return errors.New("Provider no longer loaded")
		}
		b := current.Bindings[i]
		if b.Problem == "" || b.ObservedDigest != reviewed.ObservedDigest || b.Path != reviewed.Path {
			return errors.New("Provider binding changed · rescan before repair")
		}
		if replace {
			if b.ObservedDigest == "" {
				return errors.New("No modified binding available for repair")
			}
			data, err := json.MarshalIndent(current.profile(providerID), "", "  ")
			if err != nil {
				return err
			}
			if err = publish(b.Path, data, b.ObservedDigest); err != nil {
				return err
			}
		}
		_, err = current.prepare(context.Background(), dir, providerID, func(int, bool, string, string, string) {})
		return err
	})
}
