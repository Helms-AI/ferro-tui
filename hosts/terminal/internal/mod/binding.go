package mod

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"golang.org/x/sys/unix"
)

// A profile is a declarative provider route, not an executable. The host is
// the only invoker on current read-only Codex/Claude and text Ollama routes.
type profile struct {
	Version  int         `json:"adapter_version"`
	Provider string      `json:"provider"`
	Route    string      `json:"route"`
	ID       string      `json:"mod_id"`
	Source   string      `json:"source_sha256"`
	Inputs   []inputSpec `json:"inputs,omitempty"`
	Commands []operation `json:"commands"`
}
type inputSpec struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"`
	Options []string `json:"options,omitempty"`
}
type operation struct {
	ID     string `json:"id"`
	Action string `json:"action"`
	Output string `json:"output"`
}

func (e Entry) profile(provider string) profile {
	p := profile{Version: 1, Provider: provider, Route: "Ferro", ID: e.ID, Source: e.Digest}
	for _, f := range e.Fields {
		p.Inputs = append(p.Inputs, inputSpec{f.ID, f.Kind, f.Options})
	}
	for _, cmd := range e.Commands {
		result := "transcript"
		if cmd.Action == "render" {
			result = "markdown"
		}
		p.Commands = append(p.Commands, operation{cmd.ID, cmd.Action, result})
	}
	return p
}

// Re-read the generated file. The source fingerprint and the exact schema
// must match. Never silently replace a modified adapter.
func (b Binding) load() (profile, error) {
	var p profile
	data, err := read(b.Path, maxRegistry)
	if err != nil {
		return p, err
	}
	if digest(data) != b.Digest {
		return p, errors.New("adapter changed · review or restore " + b.Path)
	}
	if err = decode(data, &p); err != nil {
		return p, err
	}
	return p, nil
}
func (e *Entry) connect(ctx context.Context, dir string, providers []string, prior Entry, report func(Progress)) error {
	var ids []string
	for _, id := range providers {
		if id == "" || id == "offline" {
			continue
		}
		if !validID.MatchString(id) {
			return errors.New("invalid provider ID")
		}
		ids = add(ids, id)
	}
	changed := prior.Digest != e.Digest || prior.Problem != "" || prior.Disabled || len(prior.Bindings) != len(ids)
	if !changed {
		for i, id := range ids {
			if prior.Bindings[i].Provider != id {
				changed = true
				break
			}
		}
	}
	tell := func(step int, writing bool, path, provider, text string) {
		if report != nil && changed {
			report(Progress{Step: step, Total: 5, Message: text, Provider: provider, Path: path, Writing: writing})
		}
	}
	tell(1, false, e.Path, "", "Found "+e.Name)
	tell(2, false, e.Path, "", fmt.Sprintf("Read %d commands and %d fields", len(e.Commands), len(e.Fields)))
	for _, provider := range ids {
		if err := ctx.Err(); err != nil {
			return err
		}
		p := e.profile(provider)
		data, err := json.MarshalIndent(p, "", "  ")
		if err != nil {
			return err
		}
		path := filepath.Join(dir, "mod-bindings", e.ID, e.Digest, provider+".json")
		b := Binding{Provider: provider, Route: p.Route, Path: path, Digest: digest(data)}
		if _, err = os.Lstat(path); errors.Is(err, os.ErrNotExist) {
			changed = true
			tell(3, true, path, provider, "Writing provider binding")
			if err = ctx.Err(); err != nil {
				return err
			}
			if err = bindingFolder(dir, e.ID, e.Digest); err != nil {
				return err
			}
			if err = publish(path, data, ""); err != nil && !errors.Is(err, os.ErrExist) {
				return err
			}
		} else {
			tell(3, false, path, provider, "Checking provider binding")
		}
		tell(4, false, path, provider, "Validating command mappings")
		loaded, err := b.load()
		if err != nil {
			return err
		}
		for _, op := range loaded.Commands {
			b.Commands = append(b.Commands, op.ID)
		}
		e.Bindings = append(e.Bindings, b)
	}
	tell(5, false, e.Path, "", "Registered "+e.Name)
	return ctx.Err()
}

// Supports reports which already-loaded agents have a validated host route.
// The same UI and actions remain available in offline mode.
func (e Entry) Supports(providerID string) bool {
	if e.Disabled || e.Problem != "" || e.ID == "" {
		return false
	}
	return providerID == "" || providerID == "offline" || slices.ContainsFunc(e.Bindings, func(b Binding) bool { return b.Provider == providerID })
}

// The watcher may reuse a digest only for the same open file and change
// time. Invoke never consults this cache.
type checkedProgram struct {
	path, sha256  string
	device, inode uint64
	changed       unix.Timespec
	size          int64
}

func (e Entry) program(cmd Command, cache []checkedProgram) (checkedProgram, error) {
	path := filepath.Join(filepath.Dir(e.Path), cmd.Program)
	if e.CLI && companion(e.Path) != path {
		return checkedProgram{}, errors.New("CLI sidecar may only run its companion program")
	}
	fd, err := parentOf(path)
	if err != nil {
		return checkedProgram{}, err
	}
	defer unix.Close(fd)
	file, err := unix.Openat(fd, filepath.Base(path), unix.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return checkedProgram{}, err
	}
	f := os.NewFile(uintptr(file), path)
	defer f.Close()
	var info unix.Stat_t
	err = unix.Fstat(file, &info)
	const limit = 64 << 20
	if err != nil || info.Mode&unix.S_IFMT != unix.S_IFREG || info.Mode&0111 == 0 || info.Size == 0 || info.Size > limit {
		return checkedProgram{}, errors.New("expected a local executable up to 64 MiB")
	}
	verified := checkedProgram{path, cmd.SHA256, uint64(info.Dev), uint64(info.Ino), info.Ctim, info.Size}
	if slices.Contains(cache, verified) {
		return verified, nil
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, limit+1))
	if err != nil || n != info.Size || fmt.Sprintf("%x", h.Sum(nil)) != cmd.SHA256 {
		return checkedProgram{}, errors.New("executable changed · verify the SHA-256 digest")
	}
	return verified, nil
}

func (m Manifest) substitute(values map[string]string) (func(string) string, error) {
	fields := make(map[string]string, len(m.Fields))
	for _, f := range m.Fields {
		v, ok := values[f.ID]
		if !ok || v == "" && f.Kind != "text" {
			v = f.initial()
		}
		if !f.allows(v) {
			return nil, fmt.Errorf("invalid value for %s", f.Label)
		}
		fields[f.ID] = v
	}
	for key := range values {
		if _, ok := fields[key]; !ok {
			return nil, fmt.Errorf("unknown Mod input %q", key)
		}
	}
	return func(input string) string {
		return slot.ReplaceAllStringFunc(input, func(s string) string { return fields[s[1:len(s)-1]] })
	}, nil
}

// Invoke validates one request against the current, provider-specific
// mapping. The caller must route an exec result through normal approval.
func (e Entry) Invoke(providerID, commandID string, values map[string]string) (Invocation, error) {
	var result Invocation
	if e.owner == nil {
		return result, errors.New("open a registered Mod before running")
	}
	owner := e.owner
	owner.mu.Lock()
	current, err := owner.current(e.Path, e.Digest, false)
	owner.mu.Unlock()
	if err != nil {
		return result, err
	}
	e = current
	if !e.Supports(providerID) {
		return result, errors.New("Mod unavailable · check provider bindings")
	}
	raw, err := read(e.Path, sourceLimit)
	if err != nil || digest(raw) != e.Digest {
		return result, errors.New("Mod changed · reload before running")
	}
	m := e.Manifest
	route := e.profile(providerID)
	if providerID != "" && providerID != "offline" {
		i := slices.IndexFunc(e.Bindings, func(b Binding) bool { return b.Provider == providerID })
		route, err = e.Bindings[i].load()
		if err != nil {
			return result, err
		}
	}
	i := slices.IndexFunc(route.Commands, func(cmd operation) bool { return cmd.ID == commandID })
	if route.Source != e.Digest || route.Provider != providerID || i < 0 || i >= len(m.Commands) || m.Commands[i].ID != commandID || m.Commands[i].Action != route.Commands[i].Action {
		return result, errors.New("unknown Mod command")
	}
	replace, err := m.substitute(values)
	if err != nil {
		return result, err
	}
	cmd := m.Commands[i]
	result.Action = route.Commands[i].Action
	switch result.Action {
	case "render":
		result.Template = replace(m.Template)
		if len(result.Template) > 128<<10 {
			return Invocation{}, errors.New("Mod output exceeds 128 KiB")
		}
	case "exec":
		verified, err := e.program(cmd, nil)
		if err != nil {
			return Invocation{}, err
		}
		args := make([]string, len(cmd.Args))
		for i, arg := range cmd.Args {
			args[i] = replace(arg)
			if len(args[i]) > 8192 {
				return Invocation{}, errors.New("Mod argument too large")
			}
		}
		result.Command = runner.Command{ID: "mod." + e.ID + "." + cmd.ID, Label: cmd.Label, Program: verified.path, Risk: "private", Args: args, ExpectedSHA256: cmd.SHA256}
	}
	return result, nil
}
