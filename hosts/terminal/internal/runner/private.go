package runner

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Copy before verifying so a replacement between verification and launch
// cannot be substituted for the signed-off executable.
func verifiedCopy(program, digest string) (string, error) {
	invalid := errors.New("Cannot verify private executable. Check its path, permissions and SHA-256 digest.")
	if !filepath.IsAbs(program) || len(digest) != 64 {
		return "", invalid
	}
	info, err := os.Lstat(program)
	const limit = 64 << 20
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return "", invalid
	}
	src, err := os.Open(program)
	if err != nil {
		return "", invalid
	}
	defer src.Close()
	dst, err := os.CreateTemp(filepath.Dir(program), ".run-*")
	if err != nil {
		return "", invalid
	}
	h := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(dst, h), io.LimitReader(src, limit+1))
	closeErr := dst.Close()
	if copyErr != nil || closeErr != nil || n > limit || fmt.Sprintf("%x", h.Sum(nil)) != digest || os.Chmod(dst.Name(), 0500) != nil {
		_ = os.Remove(dst.Name())
		return "", invalid
	}
	return dst.Name(), nil
}
