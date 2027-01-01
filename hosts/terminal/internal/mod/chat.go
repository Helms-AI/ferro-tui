package mod

import (
	"errors"
	"slices"
)

// ChatSpec is the complete information that can be advertised to an agent.
// Keep this contract independent of Manifest, even when field names overlap.
type ChatSpec struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Commands []ChatCommand `json:"commands"`
	Fields   []ChatField   `json:"fields"`
}
type ChatCommand struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}
type ChatField struct {
	ID      string   `json:"id"`
	Label   string   `json:"label"`
	Kind    string   `json:"kind"`
	Options []string `json:"options,omitempty"`
}

// ChatSpec is available for local review before enabling a Mod. The caller
// must check CanShare immediately before sharing with a provider.
func (e Entry) ChatSpec() ChatSpec {
	spec := ChatSpec{ID: e.ID, Name: e.Name, Commands: make([]ChatCommand, len(e.Commands)), Fields: make([]ChatField, len(e.Fields))}
	for i, c := range e.Commands {
		spec.Commands[i] = ChatCommand{c.ID, c.Label}
	}
	for i, f := range e.Fields {
		spec.Fields[i] = ChatField{f.ID, f.Label, f.Kind, slices.Clone(f.Options)}
	}
	return spec
}
func (r *registry) forgetChat(path string) {
	r.Chat = slices.DeleteFunc(r.Chat, func(g chatGrant) bool { return g.Path == path })
}

func (r registry) chatEnabled(e Entry) bool {
	return e.Problem == "" && !e.Disabled && slices.Contains(r.Chat, chatGrant{e.Path, e.ID, e.Digest})
}

// SetChatEnabled records consent for one reviewed source at one registered
// location. New or changed Mods do not inherit another version's consent.
func (c *Catalog) SetChatEnabled(path, expectedDigest string, enabled bool) error {
	return c.change(func(r *registry) error {
		e, err := c.current(path, expectedDigest, false)
		if err != nil {
			return err
		}
		if enabled {
			if e.Problem != "" || e.Disabled {
				return errors.New("Mod unavailable")
			}
			raw, err := read(path, sourceLimit)
			if err != nil || digest(raw) != expectedDigest {
				return errors.New("Mod changed · review before enabling in Chat")
			}
		}
		r.setChat(e, enabled)
		return nil
	})
}

func (r *registry) setChat(e Entry, enabled bool) {
	r.forgetChat(e.Path)
	if enabled {
		r.Chat = append(r.Chat, chatGrant{e.Path, e.ID, e.Digest})
	}
}

// SetReviewedChatEnabled changes consent only for the exact offer and grant
// state the user reviewed. Provider-specific checks still run at share time.
func (c *Catalog) SetReviewedChatEnabled(snapshot Entry, enabled bool) error {
	return c.change(func(r *registry) error {
		e, err := c.reviewedEntry(r, snapshot, true)
		if err != nil || e.Disabled || e.ChatEnabled != snapshot.ChatEnabled || e.ChatEnabled == enabled ||
			r.chatEnabled(e) != snapshot.ChatEnabled || !e.ChatSpec().equal(snapshot.ChatSpec()) {
			return errReviewChanged
		}
		r.setChat(e, enabled)
		return nil
	})
}

// CanShare rechecks the registry, source, and exact provider binding before
// advertising the Mod. A stale scan cannot authorize a new prompt.
func (e Entry) CanShare(providerID string) bool {
	if !e.ChatEnabled || !e.Supports(providerID) {
		return false
	}
	active, _, err := e.checkedRoute(providerID, true)
	return err == nil && active.ChatSpec().equal(e.ChatSpec())
}

func (s ChatSpec) equal(other ChatSpec) bool {
	return s.ID == other.ID && s.Name == other.Name && slices.Equal(s.Commands, other.Commands) &&
		slices.EqualFunc(s.Fields, other.Fields, func(a, b ChatField) bool {
			return a.ID == b.ID && a.Label == b.Label && a.Kind == b.Kind && slices.Equal(a.Options, b.Options)
		})
}
