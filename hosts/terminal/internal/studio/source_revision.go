package studio

import (
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/sys/unix"
)

// Keep the file picker, pinned panes and result history on the same scan.
// Inode and ctime also detect replacements preserving size and mtime. Reading
// metadata here avoids loading all source bodies into the terminal.
type sourceStamp struct {
	inode                   uint64
	size, modified, changed int64
}

func (w *workspace) refreshSources() {
	selected := ""
	if w.file < len(w.files) {
		selected = w.files[w.file]
	}
	next := make(map[string]sourceStamp)
	w.files = nil
	_ = filepath.WalkDir(w.dir, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return nil
		}
		if len(w.files) >= 2000 {
			return fs.SkipAll
		}
		if path == w.dir {
			return nil
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") || slices.Contains([]string{"target", "node_modules", "dist", "vendor", "build"}, d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || strings.HasPrefix(d.Name(), ".") || !strings.HasSuffix(d.Name(), ".ferro") {
			return nil
		}
		rel, err := filepath.Rel(w.dir, path)
		var st unix.Stat_t
		if err != nil || unix.Lstat(path, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFREG {
			return nil
		}
		next[rel] = sourceStamp{st.Ino, st.Size, st.Mtim.Nano(), st.Ctim.Nano()}
		w.files = append(w.files, rel)
		return nil
	})
	if w.runs.sources != nil && !maps.Equal(w.runs.sources, next) {
		w.advanceRevision()
	}
	w.runs.sources = next
	if i := slices.Index(w.files, selected); i >= 0 {
		w.file = i
	} else {
		w.file = max(0, min(len(w.files)-1, w.file))
	}
	w.preview()
	w.reloadPinned()
}
