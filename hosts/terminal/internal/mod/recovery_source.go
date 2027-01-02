package mod

import "errors"

// RecoverySource returns the last valid source for a local editor draft.
// A paused Mod cannot use the normal invocation route. Verify its registration,
// captured error and disk contents without enabling any commands.
func (e Entry) RecoverySource() (string, error) {
	if e.owner == nil || e.CLI || e.Disabled || !e.CanRestore || e.Problem == "" {
		return "", errors.New("No previous source available")
	}
	e.owner.mu.Lock()
	defer e.owner.mu.Unlock()
	current, err := e.owner.current(e.Path, e.Digest, false)
	// An identical broken revision can recur after a different valid edit.
	if err != nil || current.Disabled || current.ID != e.ID || current.Source != e.Source || !current.CanRestore || current.restore != e.restore || current.JSONLocation() == nil {
		return "", errors.New("Mod changed · reopen it before recovery")
	}
	prior, err := parseManifest(current.restore)
	if err != nil || prior.ID != current.ID {
		return "", errors.New("Previous source is not the same Mod")
	}
	data, err := read(current.Path, sourceLimit)
	if err != nil || string(data) != current.Source {
		return "", errors.New("Mod changed · reopen it before recovery")
	}
	return current.restore, nil
}
