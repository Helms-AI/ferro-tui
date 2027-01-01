package studio

import (
	"slices"
	"testing"
)

func TestFilterReplacements(t *testing.T) {
	a := libraryRef{name: "Équipe Qualité", id: "check-z", path: "private/z", digest: "hash-z"}
	b := libraryRef{name: "Build", id: "check-b", path: "private/b", digest: "hash-b"}
	c := libraryRef{name: "Équipe Qualité", id: "check-a", path: "private/a", digest: "hash-a"}
	refs := []libraryRef{a, b, c}
	for _, tc := range []struct {
		query string
		want  []libraryRef
	}{
		{"", []libraryRef{a, b, c}},
		{" \t\n", []libraryRef{a, b, c}},
		{"qualité", []libraryRef{a, c}},
		{" CHEck\tÉQuipE\u2003QUALITÉ ", []libraryRef{a, c}},
		{"-a équipe", []libraryRef{c}},
		{"BUILD check", []libraryRef{b}},
		{"Build check-a", nil},
		{"private", nil},
		{"hash", nil},
	} {
		if got := filterReplacements(refs, tc.query); !slices.Equal(got, tc.want) {
			t.Errorf("query %q: got %v, want %v", tc.query, got, tc.want)
		}
		if !slices.Equal(refs, []libraryRef{a, b, c}) {
			t.Fatal("changed snapshot")
		}
	}
}
