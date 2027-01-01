package mod

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func folder(path string) (string, error) {
	if path == "" || !safe(path, 4096) {
		return "", errors.New("choose a valid folder")
	}
	dir, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("expected a directory")
	}
	return dir, nil
}

// Pin the real parent when a location is registered. Never allow replacing
// a registered directory with a symlink to redirect a later edit.
func parentOf(path string) (int, error) {
	dir := filepath.Dir(path)
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return -1, err
	}
	if resolved != dir {
		return -1, errors.New("folder location changed · register the folder again")
	}
	return unix.Open(dir, unix.O_DIRECTORY|unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
}

func readAt(fd int, name string, limit int) ([]byte, error) {
	file, err := unix.Openat(fd, name, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	in := os.NewFile(uintptr(file), name)
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > int64(limit) {
		return nil, fmt.Errorf("expected a regular file up to %d KiB", limit/1024)
	}
	b, err := io.ReadAll(io.LimitReader(in, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(b) > limit || len(b) != int(info.Size()) {
		return nil, errors.New("file changed while reading")
	}
	return b, nil
}

// readSourceFile resolves a user-selected parent directory before reading
// a bounded, regular file. The final component must not be a symlink.
func readSourceFile(path string) ([]byte, error) {
	return readSourceLimit(path, sourceLimit)
}

func readSourceLimit(path string, limit int) ([]byte, error) {
	if path == "" || !safe(path, 4096) || path[len(path)-1] == filepath.Separator {
		return nil, errors.New("choose a file")
	}
	dir, err := folder(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	return read(filepath.Join(dir, filepath.Base(path)), limit)
}

func read(path string, limit int) ([]byte, error) {
	parent, err := parentOf(path)
	if err != nil {
		return nil, err
	}
	defer unix.Close(parent)
	return readAt(parent, filepath.Base(path), limit)
}

// Publish via link for create-only and via rename for checked replacement.
// Both operations stay relative to the directory opened before the write.
func publish(path string, data []byte, expected string) error {
	parent, err := parentOf(path)
	if err != nil {
		return err
	}
	defer unix.Close(parent)
	name := filepath.Base(path)
	tmp := ".mod-" + rand.Text()
	fd, err := unix.Openat(parent, tmp, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return err
	}
	file := os.NewFile(uintptr(fd), tmp)
	defer file.Close()
	defer unix.Unlinkat(parent, tmp, 0)
	if _, err = file.Write(data); err != nil {
		return err
	}
	if err = file.Sync(); err != nil {
		return err
	}
	if expected == "" {
		if err = unix.Linkat(parent, tmp, parent, name, 0); errors.Is(err, unix.EEXIST) {
			return os.ErrExist
		}
		return err
	}
	var info unix.Stat_t
	if unix.Fstatat(parent, name, &info, unix.AT_SYMLINK_NOFOLLOW) != nil || info.Mode&unix.S_IFMT != unix.S_IFREG || info.Nlink != 1 || info.Mode&0200 == 0 {
		return errors.New("choose a writable, regular file without links")
	}
	old, err := readAt(parent, name, maxRegistry)
	if err != nil {
		return err
	}
	if digest(old) != expected {
		return errors.New("file changed on disk · reopen before saving")
	}
	if err = file.Chmod(os.FileMode(info.Mode & 0777)); err != nil {
		return err
	}
	var current unix.Stat_t
	if err = unix.Fstatat(parent, name, &current, unix.AT_SYMLINK_NOFOLLOW); err != nil || current.Dev != info.Dev || current.Ino != info.Ino || current.Ctim != info.Ctim {
		return errors.New("file changed while saving")
	}
	return unix.Renameat(parent, tmp, parent, name)
}

// Open each level relative to its parent so a preexisting link cannot send
// generated files or even their directories outside Ferro's configuration.
func bindingFolder(dir, id, fingerprint string) error {
	const flags = unix.O_DIRECTORY | unix.O_RDONLY | unix.O_NOFOLLOW | unix.O_CLOEXEC
	fd, err := unix.Open(dir, flags, 0)
	if err != nil {
		return err
	}
	defer func() { unix.Close(fd) }()
	for _, child := range []string{"mod-bindings", id, fingerprint} {
		if err := unix.Mkdirat(fd, child, 0700); err != nil && !errors.Is(err, unix.EEXIST) {
			return err
		}
		next, err := unix.Openat(fd, child, flags, 0)
		if err != nil {
			return err
		}
		unix.Close(fd)
		fd = next
	}
	return nil
}
