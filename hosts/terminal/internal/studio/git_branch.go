package studio

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

const gitDirectoryFlags = unix.O_RDONLY | unix.O_CLOEXEC | unix.O_NONBLOCK | unix.O_NOFOLLOW | unix.O_DIRECTORY
const branchUnavailable = "Unavailable"

var gitObjectID = regexp.MustCompile(`^(?:[a-fA-F0-9]{40}|[a-fA-F0-9]{64})$`)

// localBranch reads metadata only at the selected root. It never searches
// ancestor projects, resolves a ref, or runs a repository command.
func localBranch(root string) string {
	if root == "" {
		return branchUnavailable
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return branchUnavailable
	}
	project, err := unix.Open(root, gitDirectoryFlags, 0)
	if err != nil {
		return branchUnavailable
	}
	defer unix.Close(project)
	admin, err := unix.Openat(project, ".git", gitDirectoryFlags, 0)
	if err != nil {
		admin = linkedGitDirectory(root, gitLine(project, ".git"))
		if admin < 0 {
			return branchUnavailable
		}
	}
	defer unix.Close(admin)
	head := gitLine(admin, "HEAD")
	if gitObjectID.MatchString(head) {
		return "Detached HEAD"
	}
	name, ok := strings.CutPrefix(head, "ref: refs/heads/")
	if !ok || !validBranchName(name) {
		return branchUnavailable
	}
	return name
}

func validBranchName(name string) bool {
	if name == "" || name == "HEAD" || name == "@" || strings.HasPrefix(name, "-") || strings.HasSuffix(name, ".") ||
		strings.Contains(name, "..") || strings.Contains(name, "@{") || strings.ContainsAny(name, " ~^:?*[\\") || gitObjectID.MatchString(name) {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".lock") {
			return false
		}
	}
	return true
}

// Accept only standard per-worktree administration, with a backlink to
// this exact checkout. Open each metadata directory without following links.
func linkedGitDirectory(root, line string) int {
	path, ok := strings.CutPrefix(line, "gitdir: ")
	if !ok || path == "" {
		return -1
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	entries := filepath.Dir(path)
	git := filepath.Dir(entries)
	if filepath.Base(entries) != "worktrees" || filepath.Base(git) != ".git" || filepath.Clean(path) != path {
		return -1
	}
	fd, err := unix.Open(filepath.Dir(git), gitDirectoryFlags, 0)
	if err != nil {
		return -1
	}
	for _, part := range []string{".git", "worktrees", filepath.Base(path)} {
		next, err := unix.Openat(fd, part, gitDirectoryFlags, 0)
		unix.Close(fd)
		if err != nil {
			return -1
		}
		fd = next
	}
	back := gitLine(fd, "gitdir")
	if !filepath.IsAbs(back) {
		back = filepath.Join(path, back)
	}
	if back != filepath.Join(root, ".git") {
		unix.Close(fd)
		return -1
	}
	return fd
}

func gitLine(dir int, name string) string {
	const limit = 4096
	fd, err := unix.Openat(dir, name, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NONBLOCK|unix.O_NOFOLLOW, 0)
	if err != nil {
		return ""
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return ""
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) != int(info.Size()) || !utf8.Valid(data) {
		return ""
	}
	line := strings.TrimSuffix(string(data), "\n")
	if clean(line) != line || strings.ContainsAny(line, "\u2028\u2029") {
		return ""
	}
	return line
}
