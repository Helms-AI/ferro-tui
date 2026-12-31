// Package patch reviews local, one-file Ferro edits. No shell, Git configuration
// or external patch utility participates in validation or application.
package patch

import (
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// Check verifies a proposed diff against the current source without writing.
func Check(dir, diff string) error { return review(dir, diff, false) }

// Apply repeats validation against the current source before atomic replacement.
// The caller must obtain user approval of this exact diff first.
func Apply(dir, diff string) error { return review(dir, diff, true) }

func review(dir, diff string, apply bool) error {
	p, err := parse(diff)
	if err != nil {
		return err
	}
	parent, name, err := openParent(dir, p.path)
	if err != nil {
		return err
	}
	defer unix.Close(parent)
	var state unix.Stat_t
	if unix.Fstatat(parent, name, &state, unix.AT_SYMLINK_NOFOLLOW) != nil ||
		state.Mode&unix.S_IFMT != unix.S_IFREG || state.Nlink != 1 || state.Size > maxSource ||
		state.Mode&07000 != 0 || state.Mode&0200 == 0 {
		return errPath
	}

	fd, err := unix.Openat(parent, name, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return errPath
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	var opened unix.Stat_t
	if unix.Fstat(fd, &opened) != nil || !same(state, opened) {
		return errStale
	}
	data, err := io.ReadAll(io.LimitReader(f, maxSource+1))
	if err != nil || int64(len(data)) != state.Size {
		return errStale
	}
	result, err := p.render(string(data))
	if err != nil || !apply {
		return err
	}
	return replace(parent, name, state, result)
}

// Descend by file descriptor so swapping a parent for a symlink cannot
// redirect a later open or rename into a different directory.
func openParent(root, path string) (int, string, error) {
	const flags = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC
	fd, err := unix.Open(filepath.Clean(root), flags, 0)
	if err != nil {
		return -1, "", errPath
	}
	parts := strings.Split(path, "/")
	for _, dir := range parts[:len(parts)-1] {
		next, err := unix.Openat(fd, dir, flags, 0)
		unix.Close(fd)
		if err != nil {
			return -1, "", errPath
		}
		fd = next
	}
	return fd, parts[len(parts)-1], nil
}

func same(a, b unix.Stat_t) bool {
	return a.Dev == b.Dev && a.Ino == b.Ino && a.Mode == b.Mode && a.Nlink == b.Nlink &&
		a.Size == b.Size && a.Mtim == b.Mtim && a.Ctim == b.Ctim
}

func replace(parent int, name string, state unix.Stat_t, result string) error {
	failure := errors.New("cannot save the edit, check directory permissions and free space")
	tmp := ".ferro-tui-" + rand.Text()
	fd, err := unix.Openat(parent, tmp, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return failure
	}
	f := os.NewFile(uintptr(fd), tmp)
	committed := false
	defer func() {
		f.Close()
		if !committed {
			unix.Unlinkat(parent, tmp, 0)
		}
	}()
	if _, err := f.WriteString(result); err != nil || f.Chmod(os.FileMode(state.Mode&0777)) != nil || f.Sync() != nil {
		return failure
	}
	var current unix.Stat_t
	if unix.Fstatat(parent, name, &current, unix.AT_SYMLINK_NOFOLLOW) != nil || !same(state, current) {
		return errStale
	}
	if unix.Renameat(parent, tmp, parent, name) != nil {
		return failure
	}
	committed = true
	return nil
}
