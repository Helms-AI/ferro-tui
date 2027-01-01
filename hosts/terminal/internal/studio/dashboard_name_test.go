package studio

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestSuggestedDashboardName(t *testing.T) {
	base := "Project board"
	entry := func(id, name string) mod.Entry { return mod.Entry{Manifest: mod.Manifest{ID: id, Name: name}} }
	entries := []mod.Entry{entry("project-board", "Plan"), entry("archived", "PROJECT BOARD 2"), entry("other", "Project-Board-3"), entry("project-board-4", "Archived"), entry("project-board-6", "Future")}
	for i, want := range []string{base, base + " 2", base + " 3", base + " 4", base + " 5", base + " 5"} {
		if got := suggestedDashboardName(base, entries[:i]); got != want {
			t.Errorf("catalog size %d: got %q, want %q", i, got, want)
		}
	}
	for _, tc := range []struct {
		base     string
		existing mod.Entry
	}{
		{"Board", entry("board", "Other")},
		{"Tasks", entry("other", "Taſks")},
		{"Weekly ς", entry("other", "WEEKLY Σ")},
	} {
		if got := suggestedDashboardName(tc.base, []mod.Entry{tc.existing}); got != tc.base+" 2" {
			t.Errorf("missed name collision: %q", got)
		}
	}
}

func TestSuggestedDashboardNameBounds(t *testing.T) {
	for _, base := range []string{strings.Repeat("a", 64), strings.Repeat("1", 64), "View" + strings.Repeat("界", 20)} {
		if got := suggestedDashboardName(base, nil); got != base {
			t.Errorf("shortened unique name %q", got)
		}
		entries := []mod.Entry{{Manifest: mod.Manifest{ID: modID(base), Name: base}}}
		for n := 2; n <= 11; n++ {
			got := suggestedDashboardName(base, entries)
			id := modID(got)
			if !utf8.ValidString(got) || len(got) > 64 || !strings.HasSuffix(got, " "+strconv.Itoa(n)) || !strings.HasSuffix(id, "-"+strconv.Itoa(n)) {
				t.Fatalf("lost suffix or invalid name %q / %q", got, id)
			}
			w := workspace{}
			w.mods.entries = entries
			if !w.availableModName(got) {
				t.Fatalf("rejected suggestion %q: %s", got, w.notice)
			}
			entries = append(entries, mod.Entry{Manifest: mod.Manifest{ID: id, Name: got}})
		}
	}
}
