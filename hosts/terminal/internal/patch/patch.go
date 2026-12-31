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

// Check verifies a proposed diff against the current source without writing.
func Check(dir, diff string) error {
	_, err := OpenReview(dir, diff)
	return err
}

// Apply applies all hunks to the current source in one step. Interactive
// callers must keep an OpenReview snapshot across approval boundaries.
func Apply(dir, diff string) error {
	r, err := OpenReview(dir, diff)
	if err != nil {
		return err
	}
	_, err = r.Apply()
	return err
}

type revision struct {
	state unix.Stat_t
	text  string
}

func readRevision(parent int, name string) (revision, error) {
	var state unix.Stat_t
	if unix.Fstatat(parent, name, &state, unix.AT_SYMLINK_NOFOLLOW) != nil ||
		state.Mode&unix.S_IFMT != unix.S_IFREG || state.Nlink != 1 || state.Size > maxSource ||
		state.Mode&07000 != 0 || state.Mode&0200 == 0 {
		return revision{}, errPath
	}
	fd, err := unix.Openat(parent, name, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return revision{}, errPath
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	var opened unix.Stat_t
	if unix.Fstat(fd, &opened) != nil || !same(state, opened) {
		return revision{}, errStale
	}
	data, err := io.ReadAll(io.LimitReader(f, maxSource+1))
	if err != nil || int64(len(data)) != state.Size || unix.Fstat(fd, &opened) != nil || !same(state, opened) {
		return revision{}, errStale
	}
	return revision{state: state, text: string(data)}, nil
}

func (file sourceFile) commit(expected revision, result string) (revision, error) {
	parent, name, err := openParent(file.dir, file.path)
	if err != nil {
		return revision{}, err
	}
	defer unix.Close(parent)
	original, err := readRevision(parent, name)
	if err != nil {
		return revision{}, err
	}
	if expected.text != original.text {
		return revision{}, errStale
	}
	if !same(original.state, expected.state) {
		return revision{}, errors.New("file or metadata changed since review, request a fresh diff")
	}
	failure := errors.New("cannot save the edit, check directory permissions and free space")
	tmp := ".ferro-tui-" + rand.Text()
	fd, err := unix.Openat(parent, tmp, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return revision{}, failure
	}
	f := os.NewFile(uintptr(fd), tmp)
	committed := false
	defer func() {
		f.Close()
		if !committed {
			unix.Unlinkat(parent, tmp, 0)
		}
	}()
	if _, err := f.WriteString(result); err != nil || f.Chmod(os.FileMode(expected.state.Mode&0777)) != nil || f.Sync() != nil {
		return revision{}, failure
	}
	var current unix.Stat_t
	if unix.Fstatat(parent, name, &current, unix.AT_SYMLINK_NOFOLLOW) != nil || !same(expected.state, current) {
		return revision{}, errStale
	}
	if unix.Renameat(parent, tmp, parent, name) != nil {
		return revision{}, failure
	}
	committed = true
	// Use the open descriptor, never a fresh path lookup, for the undo anchor.
	var saved unix.Stat_t
	if unix.Fstat(fd, &saved) != nil {
		return revision{}, errors.New("edit saved but its revision could not be verified")
	}
	return revision{state: saved, text: result}, nil
}
