package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestLocalGitOperation(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\n: > \"$0.called\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ marker, want string }{
		{"", "No operation"},
		{"rebase-merge", "Rebase"},
		{"rebase-apply", "Rebase"},
		{"rebase-apply/applying", "Apply patch"},
		{"MERGE_HEAD", "Merge"},
		{"CHERRY_PICK_HEAD", "Cherry-pick"},
		{"REVERT_HEAD", "Revert"},
		{"BISECT_START", "Bisect"},
	} {
		t.Run(tc.want+"/"+tc.marker, func(t *testing.T) {
			root := t.TempDir()
			admin := filepath.Join(root, ".git")
			writeGitLine(t, filepath.Join(admin, "HEAD"), "ref: refs/heads/topic\n")
			switch tc.marker {
			case "":
			case "rebase-merge", "rebase-apply":
				if err := os.Mkdir(filepath.Join(admin, tc.marker), 0700); err != nil {
					t.Fatal(err)
				}
			default:
				writeGitLine(t, filepath.Join(admin, tc.marker), "local content never displayed")
			}
			if got := localGitState(root); got.branch != "topic" || got.operation != tc.want {
				t.Fatalf("got %+v, want %q", got, tc.want)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(bin, "git.called")); !os.IsNotExist(err) {
		t.Fatal("executed git")
	}
}

func TestLocalGitOperationLinkedPrecedence(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "linked")
	pointer := filepath.Join(root, ".git")
	admin := filepath.Join(dir, "main", ".git", "worktrees", "linked")
	writeGitLine(t, pointer, "gitdir: "+admin+"\n")
	writeGitLine(t, filepath.Join(admin, "HEAD"), strings.Repeat("a", 40))
	writeGitLine(t, filepath.Join(admin, "BISECT_START"), "")
	if got := localGitState(root); got.operation != "Unavailable" || got.branch != "Unavailable" {
		t.Fatal("missing backlink", got)
	}
	writeGitLine(t, filepath.Join(admin, "gitdir"), pointer+"\n")
	writeGitLine(t, filepath.Join(dir, "main", ".git", "MERGE_HEAD"), "ignored")
	check := func(want string) {
		t.Helper()
		if got := localGitState(root); got.branch != "Detached HEAD" || got.operation != want {
			t.Fatalf("got %+v, want %q", got, want)
		}
	}
	check("Bisect")
	writeGitLine(t, filepath.Join(admin, "REVERT_HEAD"), "")
	check("Revert")
	writeGitLine(t, filepath.Join(admin, "CHERRY_PICK_HEAD"), "")
	check("Cherry-pick")
	writeGitLine(t, filepath.Join(admin, "MERGE_HEAD"), "")
	check("Merge")
	writeGitLine(t, filepath.Join(admin, "rebase-merge", "head-name"), "")
	check("Rebase")
}

func TestLocalGitOperationInvalidMetadata(t *testing.T) {
	for _, marker := range []string{"rebase-merge", "rebase-apply", "rebase-apply/applying", "MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "BISECT_START", "fifo", "invalid HEAD", "wrong type"} {
		t.Run(marker, func(t *testing.T) {
			root := t.TempDir()
			admin := filepath.Join(root, ".git")
			head := filepath.Join(admin, "HEAD")
			writeGitLine(t, head, "ref: refs/heads/main")
			var err error
			switch marker {
			case "invalid HEAD":
				writeGitLine(t, head, "not a valid HEAD")
				writeGitLine(t, filepath.Join(admin, "MERGE_HEAD"), "")
			case "fifo":
				err = unix.Mkfifo(filepath.Join(admin, "MERGE_HEAD"), 0600)
			case "wrong type":
				writeGitLine(t, filepath.Join(admin, "rebase-merge"), "")
			default:
				path := filepath.Join(admin, marker)
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				err = os.Symlink(head, path)
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := localGitState(root); got.operation != "Unavailable" {
				t.Fatal("invalid metadata reported an operation", got)
			}
		})
	}
}
