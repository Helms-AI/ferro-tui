package studio

import "testing"

func TestProjectSourceIndex(t *testing.T) {
	const file = "src/App.ferro"
	uninitialized := &node{Pane: "source"}
	freeState := &paneState{path: file, query: "keep", scroll: 7}
	free := &node{Pane: "source", state: freeState}
	pinnedState := &paneState{pinned: file, query: "exact", line: 42}
	exact := &node{Pane: "source", state: pinnedState}
	other := &node{Pane: "source", state: &paneState{pinned: "src/app.ferro"}}
	unrelated := &node{Pane: "chat", state: &paneState{pinned: file}}
	for _, tc := range []struct {
		name   string
		leaves []*node
		want   int
	}{
		{"empty", nil, -1},
		{"no source", []*node{unrelated}, -1},
		{"other pins", []*node{other, {Pane: "source", state: &paneState{pinned: "App.ferro"}}}, -1},
		{"first exact wins", []*node{unrelated, free, other, exact, {Pane: "source", state: &paneState{pinned: file}}}, 3},
		{"uninitialized fallback", []*node{unrelated, other, uninitialized, free}, 2},
		{"initialized fallback", []*node{free, uninitialized}, 0},
		{"later exact", []*node{uninitialized, exact}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := projectSourceIndex(tc.leaves, file); got != tc.want {
				t.Errorf("got %d want %d", got, tc.want)
			}
			if uninitialized.state != nil || free.state != freeState || freeState.path != file || freeState.query != "keep" || freeState.scroll != 7 || exact.state != pinnedState || pinnedState.pinned != file || pinnedState.query != "exact" || pinnedState.line != 42 {
				t.Fatal("lookup initialized or changed pane state")
			}
		})
	}
}
