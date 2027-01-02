package studio

import (
	"slices"
	"strings"
	"testing"
)

func TestWorkflowSelection(t *testing.T) {
	sources := []string{"Latest", "Intermediate", "Oldest"}
	selection := newWorkflowSelection(sources)
	check := func(fallback int, want ...string) {
		t.Helper()
		got, err := selection.prompts(sources, fallback)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("got %q (%v), want %q", got, err, want)
		}
		got[0] = "modified"
	}
	check(1, "Intermediate")
	selection.toggle(0)
	selection.toggle(2)
	if !selection.marked(0) || selection.marked(1) || !selection.marked(2) || selection.count() != 2 {
		t.Fatal("unexpected marked prompts")
	}
	check(1, "Oldest", "Latest")
	selection.toggle(2)
	check(1, "Latest")
	selection.toggle(0)
	if selection.count() != 0 {
		t.Fatal("did not clear selection")
	}
	check(2, "Oldest")
}

func TestWorkflowSelectionBounds(t *testing.T) {
	for _, sources := range [][]string{nil, {"private"}} {
		selection := newWorkflowSelection(sources)
		for _, index := range []int{-1, len(sources)} {
			selection.toggle(index)
			if selection.marked(index) || selection.count() != 0 {
				t.Fatal("marked invalid index", index)
			}
			if got, err := selection.prompts(sources, index); err == nil || got != nil || strings.Contains(err.Error(), "private") {
				t.Fatalf("unsafe invalid fallback %d", index)
			}
		}
	}
}

func TestWorkflowSelectionStale(t *testing.T) {
	sources := []string{"private newest", "private oldest"}
	selection := newWorkflowSelection(sources)
	original := slices.Clone(sources)
	sources[0] = "private replacement"
	for _, current := range [][]string{sources, original[1:], {"private oldest", "private newest"}, append(slices.Clone(original), "private extra")} {
		for range 2 {
			if got, err := selection.prompts(current, 1); err == nil || got != nil || strings.Contains(err.Error(), "private") {
				t.Fatal("stale selection did not fail safely")
			}
			selection.toggle(1)
		}
	}
	if got, err := selection.prompts(original, 0); err != nil || !slices.Equal(got, original[:1]) {
		t.Fatal("original snapshot lost")
	}
}
