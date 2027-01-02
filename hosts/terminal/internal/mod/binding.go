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
	"strings"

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
func (b *Binding) load() (profile, error) {
	var p profile
	data, err := read(b.Path, maxRegistry)
	if err != nil {
		return p, err
	}
	if observed := digest(data); observed != b.Digest {
		b.ObservedDigest = observed
		return p, errors.New("Provider binding modified")
	}
	if err = decode(data, &p); err != nil {
		return p, err
	}
	return p, nil
}

type routeProgress func(step int, writing bool, path, provider, text string)

func (e Entry) prepare(ctx context.Context, dir, provider string, tell routeProgress) (Binding, error) {
	b := Binding{Provider: provider}
	if !validID.MatchString(provider) {
		return b, errors.New("invalid provider ID")
	}
	p := e.profile(provider)
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return b, err
	}
	b.Path = filepath.Join(dir, "mod-bindings", e.ID, e.Digest, provider+".json")
	b.Digest, b.Route = digest(data), p.Route
	if _, err = os.Lstat(b.Path); errors.Is(err, os.ErrNotExist) {
		tell(3, true, b.Path, provider, "Writing provider binding")
		if err = ctx.Err(); err != nil {
			return b, err
		}
		if err = bindingFolder(dir, e.ID, e.Digest); err != nil {
			return b, err
		}
		if err = publish(b.Path, data, ""); err != nil && !errors.Is(err, os.ErrExist) {
			return b, err
		}
	} else {
		tell(3, false, b.Path, provider, "Checking provider binding")
	}
	tell(4, false, b.Path, provider, "Validating command mappings")
	loaded, err := b.load()
	if err != nil {
		return b, err
	}
	for _, op := range loaded.Commands {
		b.Commands = append(b.Commands, op.ID)
	}
	return b, nil
}

func (e *Entry) connect(ctx context.Context, dir string, providers []string, prior Entry, report func(Progress)) error {
	var ids []string
	for _, id := range providers {
		if id == "" || id == "offline" {
			continue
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
		if report != nil && (changed || writing) {
			report(Progress{Step: step, Total: 5, Message: text, Provider: provider, Path: path, Writing: writing})
		}
	}
	tell(1, false, e.Path, "", "Found "+e.Name)
	tell(2, false, e.Path, "", fmt.Sprintf("Read %d commands and %d fields", len(e.Commands), len(e.Fields)))
	for _, provider := range ids {
		if err := ctx.Err(); err != nil {
			return err
		}
		b, err := e.prepare(ctx, dir, provider, tell)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			b.Problem = err.Error()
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
	return providerID == "" || providerID == "offline" || slices.ContainsFunc(e.Bindings, func(b Binding) bool { return b.Provider == providerID && b.Problem == "" })
}

// Discovery and readiness checks reuse a digest only for the same open file
// and change time. Executing a command always requires a fresh digest.
type checkedProgram struct {
	path, sha256  string
	device, inode uint64
	changed       unix.Timespec
	size          int64
}

func (e Entry) checkedPrograms(cache []checkedProgram) ([]checkedProgram, error) {
	var programs []checkedProgram
	for _, cmd := range e.Commands {
		if cmd.Action == "exec" {
			verified, err := e.program(cmd, cache)
			if err != nil {
				return nil, err
			}
			programs = append(programs, verified)
		}
	}
	return programs, nil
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

// InputError marks a correctable form value. Approval and source errors
// remain separate so an invalidated request can never be retried as a draft.
type InputError struct {
	FieldID string
	Hint    string
	message string
}

func (e *InputError) Error() string { return e.message }

func (m Manifest) validatedFields(values map[string]string) (map[string]string, error) {
	fields := make(map[string]string, len(m.Fields))
	for _, f := range m.Fields {
		v, ok := values[f.ID]
		if !ok || v == "" && f.Kind != "text" {
			v = f.Initial()
		}
		if !f.allows(v) {
			hint := "Choose a listed value"
			if f.Kind == "text" {
				hint = "Remove control characters"
				if len(v) > 2048 {
					hint = "Use at most 2048 bytes"
				}
			}
			return nil, &InputError{FieldID: f.ID, Hint: hint, message: fmt.Sprintf("invalid value for %s", f.Label)}
		}
		fields[f.ID] = v
	}
	for key := range values {
		if _, ok := fields[key]; !ok {
			return nil, fmt.Errorf("unknown Mod input %q", key)
		}
	}
	return fields, nil
}

func (m Manifest) substitute(values map[string]string) (func(string) string, error) {
	fields, err := m.validatedFields(values)
	if err != nil {
		return nil, err
	}
	return func(input string) string {
		return slot.ReplaceAllStringFunc(input, func(s string) string { return fields[s[1:len(s)-1]] })
	}, nil
}

// Invoke validates one request against the current, provider-specific
// mapping. The caller must route an exec result through normal approval.
func (e Entry) Invoke(providerID, commandID string, values map[string]string) (Invocation, error) {
	return e.invoke(providerID, commandID, values, false)
}

// InvokeChat also requires live opt-in for the current source. The caller
// must obtain approval even if the action needs no external process.
func (e Entry) InvokeChat(providerID, commandID string, values map[string]string) (Invocation, error) {
	return e.invoke(providerID, commandID, values, true)
}

func (e Entry) checkedRoute(providerID string, chat bool) (Entry, profile, error) {
	if e.owner == nil {
		return Entry{}, profile{}, errors.New("open a registered Mod before running")
	}
	owner := e.owner
	owner.mu.Lock()
	current, err := owner.current(e.Path, e.Digest, false)
	owner.mu.Unlock()
	if err != nil {
		return Entry{}, profile{}, err
	}
	e = current
	if chat && (!e.ChatEnabled || providerID == "" || providerID == "offline") {
		return Entry{}, profile{}, errors.New("Mod not enabled in Chat")
	}
	if !e.Supports(providerID) {
		return Entry{}, profile{}, errors.New("Mod unavailable · check provider bindings")
	}
	raw, err := read(e.Path, sourceLimit)
	if err != nil || digest(raw) != e.Digest {
		return Entry{}, profile{}, errors.New("Mod changed · reload before running")
	}
	if _, err = e.checkedPrograms(e.checked); err != nil {
		return Entry{}, profile{}, err
	}
	route := e.profile(providerID)
	if providerID != "" && providerID != "offline" {
		i := slices.IndexFunc(e.Bindings, func(b Binding) bool { return b.Provider == providerID })
		binding := e.Bindings[i]
		route, err = binding.load()
		if err != nil {
			return Entry{}, profile{}, err
		}
	}
	return e, route, nil
}

func (e Entry) invoke(providerID, commandID string, values map[string]string, chat bool) (Invocation, error) {
	var result Invocation
	e, route, err := e.checkedRoute(providerID, chat)
	if err != nil {
		return result, err
	}
	m := e.Manifest
	i := slices.IndexFunc(route.Commands, func(cmd operation) bool { return cmd.ID == commandID })
	if route.Source != e.Digest || route.Provider != providerID || i < 0 || i >= len(m.Commands) || m.Commands[i].ID != commandID || m.Commands[i].Action != route.Commands[i].Action {
		return result, errors.New("unknown Mod command")
	}
	cmd := m.Commands[i]
	if cmd.Action == "render" {
		return m.PreviewTemplate(values)
	}
	replace, err := m.substitute(values)
	if err != nil {
		return result, err
	}
	result.Action = cmd.Action
	if cmd.Action == "exec" {
		verified, err := e.program(cmd, nil)
		if err != nil {
			return Invocation{}, err
		}
		args := make([]string, len(cmd.Args))
		for i, arg := range cmd.Args {
			args[i] = replace(arg)
			if len(args[i]) > 8192 {
				return Invocation{}, &InputError{Hint: "Shorten inputs · argument limit", message: "Mod argument too large"}
			}
		}
		result.Command = runner.Command{ID: "mod." + e.ID + "." + cmd.ID, Label: cmd.Label, Program: verified.path, Risk: "private", Args: args, ExpectedSHA256: cmd.SHA256}
	}
	return result, nil
}

// PreviewTemplate updates a previously approved local template in memory.
// It validates field values without resolving an executable or a provider.
func (m Manifest) PreviewTemplate(values map[string]string) (Invocation, error) {
	fields, err := m.validatedFields(values)
	if err != nil {
		return Invocation{}, err
	}
	const limit = 128 << 10
	// Keep slices of the validated inputs until the entire result fits.
	// The ordinary one- or two-field case needs no heap storage for parts.
	parts := make([]string, 0, 8)
	size := 0
	rest := m.Template
	var match string
	for {
		// Adjacent repeats reuse the validated token without another regexp scan.
		if match == "" || !strings.HasPrefix(rest, match) {
			match = slot.FindString(rest)
		}
		literal, value := rest, ""
		if match != "" {
			literal, rest, _ = strings.Cut(rest, match)
			value = fields[match[1:len(match)-1]]
		}
		if len(literal) > limit-size-len(value) {
			return Invocation{}, &InputError{Hint: "Shorten inputs · 128 KiB limit", message: "Mod output exceeds 128 KiB"}
		}
		size += len(literal) + len(value)
		if literal != "" {
			parts = append(parts, literal)
		}
		if match == "" {
			break
		}
		if value != "" {
			parts = append(parts, value)
		}
	}
	return Invocation{Action: "render", Template: strings.Join(parts, "")}, nil
}

// Current reports whether the same enabled source remains registered.
func (e Entry) Current() bool {
	_, _, err := e.checkedRoute("offline", false)
	return err == nil
}
