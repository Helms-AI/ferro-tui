package runner

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestExternalProgramDoesNotNeedWriteAccessToInstallDirectory(t *testing.T) {
	dir := t.TempDir()
	data := []byte("sample")
	p := filepath.Join(dir, "example")
	if err := os.WriteFile(p, data, 0700); err != nil {
		t.Fatal(err)
	}
	tmp, err := verifiedCopy(p, fmt.Sprintf("%x", sha256.Sum256(data)))
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp)
	if filepath.Dir(tmp) == dir {
		t.Fatal("staging in the CLI install directory")
	}
}
