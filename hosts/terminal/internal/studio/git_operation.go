package studio

import "golang.org/x/sys/unix"

type gitState struct{ branch, operation string }

// Each marker is a fixed single path component. Only absence is a negative
// result. Links, unexpected file types and failed reads are indeterminate.
func gitMarker(dir int, name string, kind uint32) (present, valid bool) {
	var stat unix.Stat_t
	err := unix.Fstatat(dir, name, &stat, unix.AT_SYMLINK_NOFOLLOW)
	if err == unix.ENOENT {
		return false, true
	}
	if err != nil || uint32(stat.Mode)&unix.S_IFMT != kind {
		return false, false
	}
	return true, true
}

// Report the outer operation before subordinate steps such as a cherry-pick
// during rebase. No operation makes no assertion about working tree changes.
func gitOperation(admin int) string {
	if found, ok := gitMarker(admin, "rebase-merge", unix.S_IFDIR); !ok {
		return branchUnavailable
	} else if found {
		return "Rebase"
	}
	// Open the directory separately so neither component can follow a link.
	apply, err := unix.Openat(admin, "rebase-apply", gitDirectoryFlags, 0)
	if err == nil {
		defer unix.Close(apply)
		found, ok := gitMarker(apply, "applying", unix.S_IFREG)
		if !ok {
			return branchUnavailable
		}
		if found {
			return "Apply patch"
		}
		return "Rebase"
	}
	if err != unix.ENOENT {
		return branchUnavailable
	}
	for _, marker := range []struct{ file, label string }{
		{"MERGE_HEAD", "Merge"},
		{"CHERRY_PICK_HEAD", "Cherry-pick"},
		{"REVERT_HEAD", "Revert"},
		{"BISECT_START", "Bisect"},
	} {
		found, ok := gitMarker(admin, marker.file, unix.S_IFREG)
		if !ok {
			return branchUnavailable
		}
		if found {
			return marker.label
		}
	}
	return "No operation"
}
