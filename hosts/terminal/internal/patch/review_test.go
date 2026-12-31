package patch_test

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/patch"
)

const multiple = `--- a/src/demo.ferro
+++ b/src/demo.ferro
@@ -1 +1,2 @@
+// Example
 namespace demo;
@@ -4 +5 @@
-    1u8
+    0u8
`

func TestHunkSubsetAndUndo(t *testing.T) {
	t.Parallel()
	dir, path := fixture(t)
	r, err := patch.OpenReview(dir, multiple)
	if err != nil {
		t.Fatal(err)
	}
	if r.Len() != 2 || r.Count() != 2 || r.Path() != "src/demo.ferro" || !strings.Contains(r.Hunk(1).Diff, "+    0u8") {
		t.Fatal("missing metadata")
	}
	if r.Toggle(-1) || r.Toggle(2) {
		t.Fatal("invalid hunk index")
	}
	if !r.Toggle(0) || r.Hunk(0).Included || r.Count() != 1 {
		t.Fatal("did not exclude first hunk")
	}
	want := strings.ReplaceAll(source, "1u8", "0u8")
	if preview, e := r.Preview(); e != nil || preview != want {
		t.Fatalf("incorrect preview %q, %v", preview, e)
	}
	assertSource(t, path, source)
	undo, err := r.Apply()
	if err != nil {
		t.Fatal(err)
	}
	assertSource(t, path, want)
	if _, err = r.Apply(); err == nil {
		t.Fatal("applied same review twice")
	}
	if err = undo.Revert(); err != nil {
		t.Fatal(err)
	}
	assertSource(t, path, source)
	if err = undo.Revert(); err == nil {
		t.Fatal("replayed undo")
	}
}

func TestHunkEmptySelection(t *testing.T) {
	t.Parallel()
	dir, path := fixture(t)
	r, err := patch.OpenReview(dir, edit)
	if err != nil {
		t.Fatal(err)
	}
	r.Toggle(0)
	if preview, e := r.Preview(); e != nil || preview != source {
		t.Error("empty preview", e)
	}
	if _, err = r.Apply(); err == nil {
		t.Fatal("empty selection write")
	}
	assertSource(t, path, source)
}

func TestHunkRejectInterveningReplacement(t *testing.T) {
	t.Parallel()
	for _, during := range []string{"apply", "undo"} {
		t.Run(during, func(t *testing.T) {
			dir, path := fixture(t)
			r, err := patch.OpenReview(dir, multiple)
			if err != nil {
				t.Fatal(err)
			}
			current := source
			var undo *patch.Undo
			if during == "undo" {
				current, err = r.Preview()
				if err != nil {
					t.Fatal(err)
				}
				undo, err = r.Apply()
				if err != nil {
					t.Fatal(err)
				}
			}
			// A save-by-replace using identical bytes must still invalidate the review.
			if err = os.WriteFile(path+".new", []byte(current), 0640); err != nil {
				t.Fatal(err)
			}
			if err = os.Rename(path+".new", path); err != nil {
				t.Fatal(err)
			}
			if during == "undo" {
				err = undo.Revert()
			} else {
				_, err = r.Apply()
			}
			if err == nil {
				t.Fatal("accepted a replaced target")
			}
			assertSource(t, path, current)
		})
	}
}

func TestMetadataChangeRequiresFreshReview(t *testing.T) {
	t.Parallel()
	dir, path := fixture(t)
	r, err := patch.OpenReview(dir, edit)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chmod(path, info.Mode().Perm()^0040); err != nil {
		t.Fatal(err)
	}
	if _, err = r.Apply(); err == nil || !strings.Contains(err.Error(), "metadata") {
		t.Fatalf("expected metadata conflict, got %v", err)
	}
	assertSource(t, path, source)
}
