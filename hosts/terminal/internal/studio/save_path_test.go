package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/rivo/uniseg"
)

func TestWrapSavePath(t *testing.T) {
	for _, tc := range []struct {
		path string
		cols int
		want []string
	}{
		{"/Users/ryan/Mods/my-desk/mod.json", 16, []string{"/Users/ryan/", "Mods/", "my-desk/mod.json"}},
		{"/work/Team Notes/abc/mod.json", 12, []string{"/work/", "Team Notes/", "abc/mod.json"}},
		{"/abc//東京/desk//mod.json", 14, []string{"/abc//東京/", "desk//mod.json"}},
		{"//team/  queue  /mod.json", 40, []string{"//team/  queue  /mod.json"}},
		{"/12345678/id/mod.json", 8, []string{"/", "12345678", "/id/", "mod.json"}},
	} {
		if got := wrapSavePath(tc.path, tc.cols); !slices.Equal(got, tc.want) {
			t.Errorf("width %d: got %q, want %q", tc.cols, got, tc.want)
		}
	}
}

func TestWrapSavePathClusters(t *testing.T) {
	const suffix = "東京👩🏽‍💻/mod.json"
	path := "//Root//" + strings.Repeat("東e\u0301 👩🏽‍💻", 20) + "/Team  Docs/" + suffix
	boundaries := map[int]bool{}
	g := uniseg.NewGraphemes(path)
	for g.Next() {
		_, end := g.Positions()
		boundaries[end] = true
	}
	for cols := 2; cols <= 40; cols++ {
		rows := wrapSavePath(path, cols)
		if strings.Join(rows, "") != path {
			t.Fatalf("path changed at width %d", cols)
		}
		end := 0
		for _, line := range rows {
			end += len(line)
			if line == "" || width(line) > cols || !boundaries[end] {
				t.Fatalf("invalid line %q at width %d", line, cols)
			}
		}
		if cols >= width(suffix) && !strings.HasSuffix(rows[len(rows)-1], suffix) {
			t.Fatalf("split final ID and file at width %d: %q", cols, rows)
		}
		if cols >= width("Team  Docs") && !strings.Contains(strings.Join(rows, "\n"), "Team  Docs") {
			t.Fatalf("split a folder that fits at width %d", cols)
		}
	}
}

func TestWrapSavePathLeadingMark(t *testing.T) {
	const path = "/a/\u0301id/mod.json"
	got := wrapSavePath(path, 11)
	if !slices.Equal(got, []string{"/a/\u0301", "id/mod.json"}) {
		t.Fatalf("split a combining mark from the separator: %q", got)
	}
}
