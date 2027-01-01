package studio

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestEncodeLayoutDocument(t *testing.T) {
	state := &paneState{text: "private output", path: "/private", query: "private query"}
	n := node{Split: "row", Ratio: 63, A: &node{Pane: "mod", Mod: "project-health", state: state}, B: &node{Pane: "agent", Agent: "claude", state: state}}
	got, err := encodeLayoutDocument("Engineering team", n)
	const want = `{
  "layout_version": 1,
  "name": "Engineering team",
  "layout": {
    "split": "row",
    "ratio": 63,
    "a": {
      "mod": "project-health",
      "pane": "mod"
    },
    "b": {
      "agent": "claude",
      "pane": "agent"
    }
  }
}
`
	if err != nil || string(got) != want || n.A.state != state || n.B.state != state {
		t.Fatalf("portable layout mismatch %v: %s", err, got)
	}
}

func TestEncodeLayoutDocumentPanels(t *testing.T) {
	n := node{Pane: "panel", Title: "Review", Items: []item{
		{Label: "Check", Action: "check"}, {Label: "Test", Action: "test"}, {Label: "Build", Action: "build"},
		{Label: "Note", Value: "Review first"}, {Label: "Branch", Binding: "git.branch"},
	}}
	got, err := encodeLayoutDocument("Review", n)
	var doc layoutDocument
	if err != nil || json.Unmarshal(got, &doc) != nil || doc.Version != 1 || doc.Name != "Review" || !reflect.DeepEqual(doc.Layout, n) {
		t.Fatal("lost portable panel", err)
	}
}

func TestEncodeLayoutDocumentInvalid(t *testing.T) {
	panel := func(action, value string) node {
		return node{Split: "column", Ratio: 50, A: &node{Pane: "chat"}, B: &node{Pane: "panel", Title: "Review", Items: []item{{Label: "Review", Action: action, Value: value}}}}
	}
	for _, tc := range []struct {
		name string
		n    node
	}{
		{"../private", node{Pane: "chat"}},
		{"Demo", node{Pane: "agent", Agent: "private/session"}},
		{"Demo", node{Pane: "mod", Mod: "private.json"}},
		{"Demo", node{Pane: "chat", Mod: "private"}},
		{"Demo", node{Pane: "unknown"}},
		{"Demo", panel("private.command", "")},
		{"Demo", panel("capture", "")},
		{"Demo", panel("version", "")},
		{"Demo", panel("test", "private note")},
	} {
		if got, err := encodeLayoutDocument(tc.name, tc.n); err == nil || got != nil || strings.Contains(err.Error(), "private") {
			t.Errorf("unsafe export %v %+v", err, tc)
		}
	}
}

func TestEncodeLayoutDocumentLimit(t *testing.T) {
	const limit = 64 << 10
	n := node{Split: "row", Ratio: 50, A: &node{Pane: "panel", Title: "First"}, B: &node{Pane: "panel", Title: "Second"}}
	for _, p := range n.leaves() {
		for range 24 {
			p.Items = append(p.Items, item{Label: strings.Repeat("<", 150), Value: "a"})
		}
	}
	// Pad with JSON-escaped characters to hit the exact wire limit, newline included.
	b, err := json.MarshalIndent(layoutDocument{Version: 1, Name: "Demo", Layout: n}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	remaining := limit - len(b) - 1
	for _, p := range n.leaves() {
		for i := range p.Items {
			count := min(148, remaining/6)
			tail := min(149-count, remaining-count*6)
			p.Items[i].Value += strings.Repeat("<", count) + strings.Repeat("x", tail)
			remaining -= count*6 + tail
		}
	}
	if got, err := encodeLayoutDocument("Demo", n); err != nil || len(got) != limit {
		t.Fatalf("boundary %d: %v", len(got), err)
	}
	n.B.Items[23].Value += "x"
	if got, err := encodeLayoutDocument("Demo", n); err == nil || got != nil {
		t.Fatalf("oversized layout returned %d bytes", len(got))
	}
}
