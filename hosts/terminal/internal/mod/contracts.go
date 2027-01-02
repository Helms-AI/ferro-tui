// Package mod discovers declarative extensions and binds them to Ferro's
// host-controlled provider routes. Discovery never launches a program.
package mod

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

// OpenKey requests one digit in the host Mods menu. It can only open a pane.
type OpenKey string

func (k OpenKey) Valid() bool { return len(k) == 1 && k[0] >= '1' && k[0] <= '9' }

// Manifest is the versioned, provider-independent contract in mod.json.
type Manifest struct {
	SchemaVersion  int         `json:"schema_version"`
	ID             string      `json:"id"`
	Name           string      `json:"name"`
	Menu           string      `json:"menu"`
	OpenKey        OpenKey     `json:"open_key,omitempty"`
	Before         string      `json:"before,omitempty"`
	After          string      `json:"after,omitempty"`
	Title          string      `json:"title,omitempty"`
	Submit         string      `json:"submit,omitempty"`
	Template       string      `json:"template,omitempty"`
	ReviewQuestion string      `json:"review_question,omitempty"`
	Fields         []Field     `json:"fields,omitempty"`
	View           []Component `json:"view,omitempty"`
	Commands       []Command   `json:"commands"`
}

type Field struct {
	ID      string   `json:"id"`
	Label   string   `json:"label"`
	Kind    string   `json:"kind"`
	Default string   `json:"default,omitempty"`
	Options []string `json:"options,omitempty"`
}

type Command struct {
	ID      string   `json:"id"`
	Label   string   `json:"label"`
	Action  string   `json:"action"`
	Program string   `json:"program,omitempty"`
	Args    []string `json:"args,omitempty"`
	SHA256  string   `json:"sha256,omitempty"`
}

type Entry struct {
	designs         designList
	stable, restore string
	checked         []checkedProgram
	Manifest
	Path, Problem, Digest, Source          string
	CLI, Disabled, CanRestore, ChatEnabled bool
	Bindings                               []Binding
	owner                                  *Catalog
}
type Binding struct {
	Provider, Route, Path, Digest string
	Problem, ObservedDigest       string
	Commands                      []string
}
type Progress struct {
	Writing                 bool
	Step, Total             int
	Path, Provider, Message string
}
type Invocation struct {
	Action, Template string
	Command          runner.Command
}
