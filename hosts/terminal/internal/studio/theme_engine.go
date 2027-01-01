package studio

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

type systemAppearance struct {
	Dark, HighContrast, ReducedMotion bool
}

type snapshotInput struct {
	Appearance      appearance
	System          systemAppearance
	Source          []byte
	ContentRevision uint64
}

type themeEngine struct {
	cache   map[appearance]themeResult
	system  systemAppearance
	resolve func(snapshotInput) (palette, bool)
}

type themeSnapshot struct {
	Schema          int            `json:"schema_version"`
	Contract        string         `json:"contract_id"`
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	Revision        uint64         `json:"revision"`
	ContentRevision uint64         `json:"content_revision"`
	Tokens          terminalTokens `json:"tokens"`
}

type terminalTokens struct {
	Canvas   string `json:"terminal_bg"`
	Rail     string `json:"bg_rail"`
	Surface  string `json:"bg_surface"`
	Edge     string `json:"border_strong"`
	Text     string `json:"terminal_fg"`
	Muted    string `json:"text_secondary"`
	Quiet    string `json:"terminal_ansi_muted"`
	Accent   string `json:"accent"`
	Focus    string `json:"focus_ring"`
	Selected string `json:"accent_soft"`
	Good     string `json:"success"`
	Warning  string `json:"warning"`
	Danger   string `json:"danger"`
}

type themeResult struct {
	system  systemAppearance
	digest  [sha256.Size]byte
	palette palette
	valid   bool
}

const packageLimit = 262144

func installedSource(id string) ([]byte, bool) {
	path := appearancePath()
	if path == "" || !validInstalledThemeID(id) {
		return nil, false
	}
	const flags = unix.O_RDONLY | unix.O_CLOEXEC | unix.O_NONBLOCK | unix.O_NOFOLLOW
	dir, err := unix.Open(filepath.Join(filepath.Dir(path), "themes"), flags|unix.O_DIRECTORY, 0)
	if err != nil {
		return nil, false
	}
	defer unix.Close(dir)
	name := id + ".ferro-theme.json"
	fd, err := unix.Openat(dir, name, flags, 0)
	if err != nil {
		return nil, false
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > packageLimit {
		return nil, false
	}
	raw, err := io.ReadAll(io.LimitReader(f, packageLimit+1))
	return raw, err == nil && len(raw) > 0 && len(raw) <= packageLimit && utf8.Valid(raw)
}

// Cache only resolved values. Reopening and hashing the original bytes catches
// atomic replacements even when ID, preferences, file size and timestamps match.
func (e *themeEngine) project(a appearance) (palette, bool) {
	input := snapshotInput{Appearance: a, System: e.system}
	var digest [sha256.Size]byte
	if _, builtin := catalogPalette(a.Theme); !builtin {
		source, ok := installedSource(a.Theme)
		if !ok {
			return palette{}, false
		}
		input.Source = source
		digest = sha256.Sum256(source)
		input.ContentRevision = binary.LittleEndian.Uint64(digest[:8])
	}
	if prev, ok := e.cache[a]; ok && prev.system == e.system && prev.digest == digest {
		return prev.palette, prev.valid
	}
	p, ok := e.resolve(input)
	if e.cache == nil || len(e.cache) >= 128 {
		e.cache = make(map[appearance]themeResult)
	}
	e.cache[a] = themeResult{e.system, digest, p, ok}
	return p, ok
}

// Mirror the terminal projection in src/theme.ferro, using resolved tokens only.
func decodeSnapshot(in snapshotInput, raw []byte) (palette, bool) {
	var s themeSnapshot
	if !utf8.Valid(raw) || json.Unmarshal(raw, &s) != nil || s.Schema != 1 || s.Contract != "@ferro/theme@2" ||
		s.Revision != in.Appearance.Revision || s.ContentRevision != in.ContentRevision {
		return palette{}, false
	}
	if s.ID != in.Appearance.Theme {
		if _, builtin := catalogPalette(s.ID); !builtin {
			return palette{}, false
		}
	}
	t := s.Tokens
	p := palette{ID: s.ID, Name: s.Name, Canvas: t.Canvas, Rail: t.Rail, Surface: t.Surface, Edge: t.Edge,
		Text: t.Text, Muted: t.Muted, Quiet: t.Quiet, Accent: t.Accent, Focus: t.Focus, Selected: t.Selected,
		Good: t.Good, Warning: t.Warning, Danger: t.Danger}
	return p, p.validProjection(s.ID)
}

func (e *themeEngine) sources() themeSources {
	return themeSources{builtin: e.project, installed: e.project}
}
