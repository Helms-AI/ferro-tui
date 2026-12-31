package patch_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/patch"
)

const source = "namespace demo;\n\npub fn main() -> u8 {\n    1u8\n}\n"

const edit = `--- a/src/demo.ferro
+++ b/src/demo.ferro
@@ -3,3 +3,3 @@ pub fn main()
 pub fn main() -> u8 {
-    1u8
+    0u8
 }
`

func fixture(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "src", "demo.ferro")
	if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(source), 0640); err != nil {
		t.Fatal(err)
	}
	return dir, path
}

func assertSource(t *testing.T, path, expected string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil || string(b) != expected {
		t.Fatalf("source = %q, expected %q, err = %v", b, expected, err)
	}
}

func TestReviewThenApply(t *testing.T) {
	t.Parallel()
	dir, path := fixture(t)
	if err := patch.Check(dir, edit); err != nil {
		t.Fatal(err)
	}
	assertSource(t, path, source)
	before, _ := os.Stat(path)
	if err := patch.Apply(dir, strings.TrimSuffix(edit, "\n")); err != nil {
		t.Fatal(err)
	}
	assertSource(t, path, strings.ReplaceAll(source, "1u8", "0u8"))
	after, _ := os.Stat(path)
	if after.Mode() != before.Mode() {
		t.Error("file mode changed")
	}
	if err := patch.Apply(dir, edit); err == nil {
		t.Error("stale diff accepted")
	}
}

func TestExactMultipleHunks(t *testing.T) {
	t.Parallel()
	dir, path := fixture(t)
	diff := `diff --git a/src/demo.ferro b/src/demo.ferro
index abcd123..0123def 100644
--- a/src/demo.ferro
+++ b/src/demo.ferro
@@ -1 +1,2 @@
+// Example
 namespace demo;
@@ -4 +5 @@
-    1u8
+    0u8
`
	if err := patch.Apply(dir, diff); err != nil {
		t.Fatal(err)
	}
	assertSource(t, path, "// Example\n"+strings.ReplaceAll(source, "1u8", "0u8"))
}

func TestRejectOtherOperations(t *testing.T) {
	t.Parallel()
	dir, path := fixture(t)
	for _, invalid := range []string{
		"", "git binary patch\n", edit + edit, edit + "trailing junk", "new file mode 100644\n" + edit,
		"diff --git a/a b/b\n" + edit, "old mode 100644\nnew mode 100755\n" + edit,
		strings.Replace(edit, "+++ b/src/demo.ferro", "+++ b/src/other.ferro", 1),
		strings.Replace(edit, "--- a/src/demo.ferro", "--- /dev/null", 1),
		strings.Replace(edit, "-3,3", "-3,2", 1), strings.Replace(edit, "+3,3", "+4,3", 1),
		strings.Replace(edit, "-3,3", "-0,3", 1), strings.Replace(edit, "-3,3", "-999999999999999999,3", 1),
		strings.Replace(edit, "1u8", "9u8", 1), strings.Replace(edit, "0u8", "1u8", 1),
		strings.Replace(edit, "0u8", "x\x00x", 1), strings.Replace(edit, "0u8", "x\u202ey", 1),
		edit + "@@ -4 +4 @@\n-    1u8\n+    2u8\n", edit + "\\ No newline at end of file\n",
	} {
		if patch.Check(dir, invalid) == nil || patch.Apply(dir, invalid) == nil {
			t.Errorf("accepted invalid diff %q", invalid)
		}
		assertSource(t, path, source)
	}
}

func TestRejectNonSourcePaths(t *testing.T) {
	t.Parallel()
	base, path := fixture(t)
	dir := filepath.Join(base, "src")
	for _, bad := range []string{"../src/demo.ferro", filepath.ToSlash(path), "./demo.ferro", ".secret/demo.ferro", ".hidden.ferro", "other.txt", "nested//demo.ferro", "foo\\.ferro", "missing.ferro"} {
		diff := strings.ReplaceAll(edit, "src/demo.ferro", bad)
		if patch.Apply(dir, diff) == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	assertSource(t, path, source)
}

func TestRejectLinks(t *testing.T) {
	t.Parallel()
	dir, path := fixture(t)
	for _, link := range []struct{ name, target string }{
		{"link.ferro", path}, {"alias", filepath.Dir(path)},
	} {
		if err := os.Symlink(link.target, filepath.Join(dir, link.name)); err != nil {
			t.Fatal(err)
		}
	}
	for _, alias := range []string{"link.ferro", "alias/demo.ferro"} {
		diff := strings.ReplaceAll(edit, "src/demo.ferro", alias)
		if patch.Check(dir, diff) == nil || patch.Apply(dir, diff) == nil {
			t.Errorf("followed %q", alias)
		}
	}
	if err := os.Link(path, filepath.Join(dir, "hard.ferro")); err != nil {
		t.Fatal(err)
	}
	if patch.Apply(dir, edit) == nil {
		t.Fatal("accepted multiply linked file")
	}
	assertSource(t, path, source)
}
