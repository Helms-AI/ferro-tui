package addon_test

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/addon"
)

const (
	ref      = "example/tools@0123456789012345678901234567890123456789"
	content  = "Example standalone tool"
	target   = runtime.GOOS + "-" + runtime.GOARCH
	artifact = "dist/demo"
)

func manifest(platform, path, digest string) string {
	return fmt.Sprintf(`{"schema_version":1,"id":"demo","label":"Demo","detail":"Tool description","args":["status","one argument"],"artifacts":{%q:{"path":%q,"sha256":%q}}}`, platform, path, digest)
}

func digest() string { return fmt.Sprintf("%x", sha256.Sum256([]byte(content))) }

// TestMain doubles as an isolated gh fixture. It checks that all requests target
// the stated commit and that paths never reach a command interpreter.
func TestMain(m *testing.M) {
	if filepath.Base(os.Args[0]) != "gh" {
		os.Exit(m.Run())
	}
	args := os.Args[1:]
	if !slices.Contains(args, "github.com") || !slices.Contains(args, "api") {
		os.Exit(1)
	}
	matches := func(path string) bool {
		return slices.Contains(args, "repos/example/tools/contents/"+path+"?ref="+strings.Split(ref, "@")[1])
	}
	switch {
	case matches("ferro-tui/demo.json"):
		fmt.Print(os.Getenv("TEST_MANIFEST"))
	case matches(artifact):
		fmt.Print(content)
	default:
		os.Exit(2)
	}
	os.Exit(0)
}

func setup(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(exe, filepath.Join(bin, "gh")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("TEST_MANIFEST", manifest(target, artifact, digest()))
	return t.TempDir()
}

func TestInstallLoadAndRejectChanges(t *testing.T) {
	dir := setup(t)
	list, err := addon.Load(dir)
	if err != nil || len(list) > 0 {
		t.Fatalf("empty %v %v", list, err)
	}
	if err = addon.Install(t.Context(), dir, ref, "demo"); err != nil {
		t.Fatal(err)
	}
	if err = addon.Install(t.Context(), dir, ref, "demo"); err == nil {
		t.Fatal("replaced prior installation")
	}
	list, err = addon.Load(dir)
	if err != nil || len(list) != 1 {
		t.Fatalf("load %v %v", list, err)
	}
	cmd := list[0]
	if cmd.Risk != "private" || cmd.ID != "private.demo" || cmd.Label != "Demo" || !slices.Equal(cmd.Args, []string{"status", "one argument"}) || cmd.ExpectedSHA256 != digest() || cmd.Program != filepath.Join(dir, "addons", "bin", "demo") {
		t.Fatalf("wrong command %+v", cmd)
	}
	if err = os.WriteFile(cmd.Program, []byte("edited"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err = addon.Load(dir); err == nil {
		t.Fatal("accepted edited binary")
	}
}

func TestRejectInvalidInputsAndNoPartialWrites(t *testing.T) {
	dir := setup(t)
	for _, bad := range []string{"gh.example.com/owner/project@main", "-owner/tools@123", ref + "4", "example/tools@main", "../tools@" + strings.Repeat("1", 40)} {
		if err := addon.Install(t.Context(), dir, bad, "demo"); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
	for _, id := range []string{"../demo", "invalid?ref=other", "", "-flag"} {
		if err := addon.Install(t.Context(), dir, ref, id); err == nil {
			t.Errorf("accepted %s", id)
		}
	}
	valid := manifest(target, artifact, digest())
	for _, bad := range []string{manifest("bogus", artifact, digest()), manifest(target, "../demo", digest()), manifest(target, artifact, strings.Repeat("0", 64)), valid + "{}", strings.Replace(valid, "Demo", "Demo\\nnew", 1), strings.Replace(valid, "\"id\":\"demo\"", "\"id\":\"other\"", 1), strings.Replace(valid, "args", "unknown", 1)} {
		t.Setenv("TEST_MANIFEST", bad)
		if err := addon.Install(t.Context(), dir, ref, "demo"); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
	t.Setenv("TEST_MANIFEST", valid)
	if err := addon.Install(t.Context(), dir, ref, "demo"); err != nil {
		t.Fatal("unable to install after rejection", err)
	}
}

func TestLocalFileBoundaries(t *testing.T) {
	dir := setup(t)
	if err := addon.Install(t.Context(), dir, ref, "demo"); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "addons", "demo.json")
	if err := os.Chmod(file, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := addon.Load(dir); err == nil {
		t.Fatal("accepted shared manifest")
	}
	if err := os.Chmod(file, 0600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "addons", "bin", "demo")
	if err := os.Rename(bin, bin+".bak"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(bin+".bak", bin); err != nil {
		t.Fatal(err)
	}
	if _, err := addon.Load(dir); err == nil {
		t.Fatal("accepted symlink executable")
	}
	dir = t.TempDir()
	if err := os.Symlink(t.TempDir(), filepath.Join(dir, "addons")); err != nil {
		t.Fatal(err)
	}
	if err := addon.Install(t.Context(), dir, ref, "demo"); err == nil {
		t.Fatal("accepted symlink directory")
	}
}

func TestIsolation(t *testing.T) {
	dir := setup(t)
	if err := addon.Install(t.Context(), dir, ref, "demo"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "addons", "bad.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	cmds, err := addon.Load(dir)
	if len(cmds) != 1 || cmds[0].ID != "private.demo" || err == nil || !strings.Contains(err.Error(), "bad.json") {
		t.Fatal(cmds, err)
	}
}
