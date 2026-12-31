// Package addon manages opt-in tool manifests outside the public bundle.
package addon

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"unicode"
	"unicode/utf8"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

const (
	manifestLimit = 64 << 10
	binaryLimit   = 64 << 20
)

var (
	validID        = regexp.MustCompile(`^[a-z][a-z0-9-]{0,47}$`)
	validDigest    = regexp.MustCompile(`^[0-9a-f]{64}$`)
	invalid        = errors.New("invalid private tool manifest")
	unsafeLocation = errors.New("private tools require user-owned directories and files with restricted permissions")
)

type definition struct {
	Schema int      `json:"schema_version"`
	ID     string   `json:"id"`
	Label  string   `json:"label"`
	Detail string   `json:"detail"`
	Args   []string `json:"args"`
}

type installed struct {
	definition
	Program string `json:"program"`
	SHA256  string `json:"sha256"`
}

func validText(v string, limit int) bool {
	return utf8.ValidString(v) && len(v) <= limit && strings.IndexFunc(v, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)
	}) < 0
}

func parse[T installed | release](data []byte, v *T) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if len(data) > manifestLimit || !utf8.Valid(data) || !json.Valid(data) || decoder.Decode(v) != nil {
		return invalid
	}
	return nil
}

func (d definition) valid(id string) bool {
	if d.Schema != 1 || d.ID != id || !validID.MatchString(id) || !validText(d.Label, 80) ||
		strings.TrimSpace(d.Label) == "" || !validText(d.Detail, 256) || len(d.Args) > 64 {
		return false
	}
	for _, arg := range d.Args {
		if !validText(arg, 2048) {
			return false
		}
	}
	return true
}

func owner(info os.FileInfo) bool {
	metadata, ok := info.Sys().(*syscall.Stat_t)
	return ok && metadata.Uid == uint32(os.Getuid())
}

func checkDir(dir string, mask os.FileMode) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !owner(info) || !info.IsDir() || info.Mode().Perm()&mask != 0 {
		return unsafeLocation
	}
	return nil
}

func openOwned(path string, limit int64) (*os.File, error) {
	info, err := os.Lstat(path)
	if err != nil || !owner(info) || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > limit {
		return nil, unsafeLocation
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) {
		f.Close()
		return nil, unsafeLocation
	}
	return f, nil
}

func loadFile(dir, name string) (runner.Command, error) {
	f, err := openOwned(filepath.Join(dir, name), manifestLimit)
	if err != nil {
		return runner.Command{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, manifestLimit+1))
	var m installed
	if err != nil || parse(data, &m) != nil || !m.valid(strings.TrimSuffix(name, ".json")) || !validDigest.MatchString(m.SHA256) ||
		m.Program != filepath.Join(dir, "bin", m.ID) {
		return runner.Command{}, invalid
	}
	binary, err := openOwned(m.Program, binaryLimit)
	if err != nil {
		return runner.Command{}, err
	}
	defer binary.Close()
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(binary, binaryLimit+1))
	if err != nil || n == 0 || n > binaryLimit || fmt.Sprintf("%x", h.Sum(nil)) != m.SHA256 || runner.Resolve("", m.Program) == "" {
		return runner.Command{}, errors.New("private tool is not executable or its SHA-256 digest changed")
	}
	return runner.Command{ID: "private." + m.ID, Label: m.Label, Detail: m.Detail, Program: m.Program, Args: m.Args, Risk: "private", ExpectedSHA256: m.SHA256}, nil
}

// Load isolates malformed entries and returns only independently verified commands.
func Load(configDir string) ([]runner.Command, error) {
	if configDir == "" {
		return nil, unsafeLocation
	}
	base, err := filepath.Abs(configDir)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(base, "addons")
	if err = checkDir(dir, 0077); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err = checkDir(base, 0022); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var commands []runner.Command
	var rejected []error
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		if len(commands) == 0 {
			if err = checkDir(filepath.Join(dir, "bin"), 0077); err != nil {
				return nil, err
			}
		}
		cmd, err := loadFile(dir, entry.Name())
		if err != nil {
			rejected = append(rejected, fmt.Errorf("%s: %w", entry.Name(), err))
			continue
		}
		commands = append(commands, cmd)
	}
	return commands, errors.Join(rejected...)
}
