package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func writeGitLine(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestLocalBranch(t *testing.T) {
	dir := t.TempDir()
	head := filepath.Join(dir, ".git", "HEAD")
	if got := localBranch(dir); got != "Unavailable" {
		t.Fatal(got)
	}
	for _, tc := range []struct{ body, want string }{
		{"ref: refs/heads/main\n", "main"},
		{"ref: refs/heads/Feature/Δ-2.0", "Feature/Δ-2.0"},
		{strings.Repeat("ab", 20) + "\n", "Detached HEAD"},
		{strings.Repeat("C", 64), "Detached HEAD"},
		{"ref: refs/tags/secret", "Unavailable"},
		{"ref: refs/remotes/origin/main", "Unavailable"},
		{"ref: refs/heads/private\nother", "Unavailable"},
		{"ref: refs/heads/\x1b[31m", "Unavailable"},
		{"ref: refs/heads/hello\u202e", "Unavailable"},
		{"ref: refs/heads/" + strings.Repeat("x", 8192), "Unavailable"},
		{"0123456789abcdef", "Unavailable"},
	} {
		writeGitLine(t, head, tc.body)
		if got := localBranch(dir); got != tc.want {
			t.Errorf("HEAD %.50q got %q, want %q", tc.body, got, tc.want)
		}
	}
	for _, bad := range []string{"", "HEAD", "-dash", "/private/path", "a//b", "a/", "a/../b", "a..b", ".hidden", "a/.hidden", "trail.", "a.lock/b", "a b", "a:b", "a\\b", "a~b", "a^b", "a@{b", "a*b", "a?b", "a[b", "bad\u2028line", "bad\u2029line", "\xff", strings.Repeat("a", 40)} {
		writeGitLine(t, head, "ref: refs/heads/"+bad+"\n")
		if got := localBranch(dir); got != "Unavailable" {
			t.Errorf("invalid branch %q returned %q", bad, got)
		}
	}
	writeGitLine(t, head, "ref: refs/heads/outer")
	child := filepath.Join(dir, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	if got := localBranch(child); got != "Unavailable" {
		t.Fatal("parent repository leaked", got)
	}
}

func TestLocalBranchWorktree(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "Project Alpha")
	pointer := filepath.Join(root, ".git")
	admin := filepath.Join(dir, "Main Repo", ".git", "worktrees", "Project-Alpha")
	writeGitLine(t, pointer, "gitdir: "+admin+"\n")
	writeGitLine(t, filepath.Join(admin, "HEAD"), "ref: refs/heads/topic/one\n")
	if got := localBranch(root); got != "Unavailable" {
		t.Fatal("read without backlink", got)
	}
	back := filepath.Join(admin, "gitdir")
	writeGitLine(t, back, pointer+"-other\n")
	if got := localBranch(root); got != "Unavailable" {
		t.Fatal("read with wrong backlink", got)
	}
	writeGitLine(t, back, pointer+"\n")
	if got := localBranch(root); got != "topic/one" {
		t.Fatal(got)
	}
	rel, err := filepath.Rel(root, admin)
	if err != nil {
		t.Fatal(err)
	}
	backRel, err := filepath.Rel(admin, pointer)
	if err != nil {
		t.Fatal(err)
	}
	writeGitLine(t, pointer, "gitdir: "+rel+"\n")
	writeGitLine(t, back, backRel+"\n")
	if got := localBranch(root); got != "topic/one" {
		t.Fatal("relative worktree", got)
	}
	foreign := filepath.Join(dir, "other")
	writeGitLine(t, filepath.Join(foreign, "HEAD"), "ref: refs/heads/private\n")
	writeGitLine(t, filepath.Join(foreign, "gitdir"), pointer+"\n")
	writeGitLine(t, pointer, "gitdir: "+foreign+"\n")
	if got := localBranch(root); got != "Unavailable" {
		t.Fatal("accepted arbitrary directory", got)
	}
}

func TestLocalBranchRejectsLinksAndPipes(t *testing.T) {
	for _, part := range []string{"repo", "pointer", "head", "worktrees", "admin", "backlink", "linked head", "fifo", "linked fifo"} {
		t.Run(part, func(t *testing.T) {
			dir := t.TempDir()
			root := filepath.Join(dir, "project")
			pointer := filepath.Join(root, ".git")
			admin := filepath.Join(dir, "main", ".git", "worktrees", "project")
			head := filepath.Join(admin, "HEAD")
			back := filepath.Join(admin, "gitdir")
			switch part {
			case "repo", "head", "fifo":
				head = filepath.Join(pointer, "HEAD")
			default:
				writeGitLine(t, pointer, "gitdir: "+admin+"\n")
				writeGitLine(t, back, pointer+"\n")
			}
			writeGitLine(t, head, "ref: refs/heads/private\n")
			path := head
			switch part {
			case "repo", "pointer":
				path = pointer
			case "worktrees":
				path = filepath.Dir(admin)
			case "admin":
				path = admin
			case "backlink":
				path = back
			}
			if err := os.Rename(path, path+".real"); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(part, "fifo") {
				if err := unix.Mkfifo(path, 0600); err != nil {
					t.Fatal(err)
				}
			} else if err := os.Symlink(path+".real", path); err != nil {
				t.Fatal(err)
			}
			if got := localBranch(root); got != "Unavailable" {
				t.Fatal("unsafe branch", got)
			}
		})
	}
}
