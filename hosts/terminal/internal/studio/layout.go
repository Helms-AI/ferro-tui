package studio

import (
	"encoding/json"
	"errors"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"io"
	"slices"
	"strings"
	"unicode"
)

type rect struct{ x, y, w, h int }
type tile struct {
	rect
	index int
	pane  *node
}
type item struct {
	Label  string `json:"label"`
	Value  string `json:"value,omitempty"`
	Action string `json:"action,omitempty"`
}
type node struct {
	Pane  string `json:"pane,omitempty"`
	Split string `json:"split,omitempty"`
	Ratio int    `json:"ratio,omitempty"`
	A     *node  `json:"a,omitempty"`
	B     *node  `json:"b,omitempty"`
	Title string `json:"title,omitempty"`
	Items []item `json:"items,omitempty"`
}

var panes = []string{"chat", "files", "source", "tools", "output", "status", "review"}

func preset(name string) node {
	switch name {
	case "Tools":
		return node{Split: "row", Ratio: 34, A: &node{Pane: "tools"}, B: &node{Split: "column", Ratio: 40, A: &node{Pane: "status"}, B: &node{Pane: "output"}}}
	case "Project":
		return node{Split: "row", Ratio: 23, A: &node{Pane: "files"}, B: &node{Split: "column", Ratio: 60, A: &node{Pane: "source"}, B: &node{Pane: "chat"}}}
	default:
		return node{Split: "row", Ratio: 73, A: &node{Pane: "chat"}, B: &node{Pane: "status"}}
	}
}
func decodeLayout(s string) (node, error) {
	var n node
	d := json.NewDecoder(strings.NewReader(s))
	d.DisallowUnknownFields()
	if len(s) > 16384 || d.Decode(&n) != nil || d.Decode(new(node)) != io.EOF {
		return n, errors.New("invalid layout document")
	}
	return n, n.validate(0)
}
func plain(s string) bool {
	return len(s) <= 150 && strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) < 0
}
func (n node) validate(depth int) error {
	invalid := errors.New("invalid or oversized pane")
	if depth > 6 {
		return invalid
	}
	if n.Split != "" {
		if n.Pane != "" || n.Ratio < 15 || n.Ratio > 85 || (n.Split != "row" && n.Split != "column") || n.A == nil || n.B == nil || n.Title != "" || len(n.Items) > 0 || len(n.leaves()) > 12 {
			return invalid
		}
		if e := n.A.validate(depth + 1); e != nil {
			return e
		}
		return n.B.validate(depth + 1)
	}
	if n.A != nil || n.B != nil || n.Ratio != 0 {
		return invalid
	}
	if n.Pane == "panel" {
		if !plain(n.Title) || n.Title == "" || len(n.Items) < 1 || len(n.Items) > 24 {
			return invalid
		}
		for _, i := range n.Items {
			if i.Label == "" || !plain(i.Label) || !plain(i.Value) {
				return invalid
			}
			if i.Action != "" && !slices.ContainsFunc(spec.Actions, func(c runner.Command) bool { return c.ID == i.Action }) {
				return errors.New("unknown panel action")
			}
		}
		return nil
	}
	if !slices.Contains(panes, n.Pane) || n.Title != "" || len(n.Items) != 0 {
		return invalid
	}
	return nil
}
func (n *node) leaves() []*node {
	if n == nil {
		return nil
	}
	if n.Split == "" {
		return []*node{n}
	}
	return append(n.A.leaves(), n.B.leaves()...)
}
func (n *node) divide(axis, kind string) {
	old := *n
	*n = node{Split: axis, Ratio: 50, A: &old, B: &node{Pane: kind}}
}
func (n *node) parent(i int) (*node, bool) {
	if n.Split == "" {
		return nil, false
	}
	k := len(n.A.leaves())
	b := i >= k
	child := n.A
	if b {
		child = n.B
		i -= k
	}
	if child.Split == "" {
		return n, b
	}
	return child.parent(i)
}
func (n *node) adjust(i, delta int) {
	if p, _ := n.parent(i); p != nil {
		p.Ratio = max(15, min(85, p.Ratio+delta))
	}
}
func (n *node) close(i int) {
	if p, b := n.parent(i); p != nil {
		if b {
			*p = *p.A
		} else {
			*p = *p.B
		}
	}
}
func (n *node) minWidth() int {
	if n.Split == "row" {
		return n.A.minWidth() + n.B.minWidth() + 1
	}
	if n.Split == "column" {
		return max(n.A.minWidth(), n.B.minWidth())
	}
	switch n.Pane {
	case "files", "status", "panel":
		return 24
	case "tools":
		return 28
	default:
		return 60
	}
}

// When a divider cannot fit, the focused child temporarily gets the entire region.
func (n *node) tiles(r rect, focus int) []tile { return n.place(r, focus, 0) }
func (n *node) place(r rect, focus, base int) []tile {
	if n.Split == "" {
		return []tile{{r, base, n}}
	}
	k := base + len(n.A.leaves())
	a, b := r, r
	if (n.Split == "row" && r.w < n.minWidth()) || (n.Split == "column" && r.h < 17) {
		if focus >= k {
			return n.B.place(r, focus, k)
		}
		return n.A.place(r, focus, base)
	}
	if n.Split == "row" {
		a.w = max(n.A.minWidth(), min(r.w*n.Ratio/100, r.w-n.B.minWidth()-1))
		b.x += a.w + 1
		b.w -= a.w + 1
	} else {
		a.h = max(8, min(r.h*n.Ratio/100, r.h-9))
		b.y += a.h + 1
		b.h -= a.h + 1
	}
	return append(n.A.place(a, focus, base), n.B.place(b, focus, k)...)
}
