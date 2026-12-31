package studio

import (
	"encoding/json"
	"errors"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"io"
	"regexp"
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
	Binding panelBinding `json:"binding,omitempty"`
	Label   string       `json:"label"`
	Value   string       `json:"value,omitempty"`
	Action  string       `json:"action,omitempty"`
}
type node struct {
	state *paneState
	Mod   string `json:"mod,omitempty"`
	Agent string `json:"agent,omitempty"`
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
	if err := n.validate(0); err != nil {
		return n, err
	}
	for _, pane := range n.leaves() {
		if pane.Pane == "mod" {
			return n, errors.New("open Mods from F9")
		}
		if pane.Pane == "agent" {
			return n, errors.New("open agents from F8")
		}
		// Older saved layouts could combine a note and an action. Keep
		// accepting those on disk, but require one purpose per new row.
		for _, it := range pane.Items {
			if it.Action != "" && it.Value != "" {
				return n, errors.New("choose a panel action or a note")
			}
		}
	}
	return n, nil
}
func plain(s string) bool {
	return len(s) <= 150 && strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) < 0
}

var modRef = regexp.MustCompile("^[a-z][a-z0-9_-]{0,47}$")

func (n node) validate(depth int) error {
	invalid := errors.New("invalid or oversized pane")
	if n.Pane != "mod" && n.Mod != "" {
		return invalid
	}
	if n.Pane != "agent" && n.Agent != "" {
		return invalid
	}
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
	if n.Pane == "mod" {
		if !modRef.MatchString(n.Mod) || n.Title != "" || len(n.Items) != 0 {
			return invalid
		}
		return nil
	}
	if n.Pane == "agent" {
		if n.Title != "" || len(n.Items) != 0 || !slices.Contains([]string{"codex", "claude", "ollama"}, n.Agent) {
			return invalid
		}
		return nil
	}
	if n.Pane == "panel" {
		if !plain(n.Title) || n.Title == "" || len(n.Items) < 1 || len(n.Items) > 24 {
			return invalid
		}
		for _, i := range n.Items {
			if i.Label == "" || !plain(i.Label) || !plain(i.Value) {
				return invalid
			}
			if i.Binding != "" && (i.Binding.title() == "" || i.Value != "" || i.Action != "") {
				return errors.New("choose one known panel binding, action or note")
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
	case "mod":
		return 36
	default:
		return 60
	}
}

const paneMinRows = 8

func (n *node) minHeight() int {
	switch n.Split {
	case "column":
		return n.A.minHeight() + n.B.minHeight() + 1
	case "row":
		return max(n.A.minHeight(), n.B.minHeight())
	default:
		return paneMinRows
	}
}

// clone keeps each named layout independent, including nested panels.
func (n node) clone() node {
	if n.state != nil {
		s := *n.state
		n.state = &s
	}
	n.Items = slices.Clone(n.Items)
	if n.Split != "" {
		a, b := n.A.clone(), n.B.clone()
		n.A, n.B = &a, &b
	}
	return n
}

// A frame records exactly the panes and separators that were painted.
// Pointer targets must use the same inset, collapsed branches and minimum sizes.
type layoutFrame struct {
	area     rect
	panes    []tile
	dividers []divider
}

func (n *node) tiles(r rect, focus int) []tile {
	f := layoutFrame{area: r}
	f.place(n, r, focus, 0)
	return f.panes
}

func (f *layoutFrame) place(n *node, r rect, focus, base int) {
	if n.Split == "" {
		f.panes = append(f.panes, tile{r, base, n})
		return
	}
	k := base + len(n.A.leaves())
	row := n.Split == "row"
	if row && r.w < n.minWidth() || !row && r.h < 2*paneMinRows+1 {
		if focus >= k {
			f.place(n.B, r, focus, k)
		} else {
			f.place(n.A, r, focus, base)
		}
		return
	}
	a, b := r, r
	d := divider{owner: n, rect: r}
	if row {
		d.origin, d.span, d.low, d.high = r.x, r.w, n.A.minWidth(), r.w-n.B.minWidth()-1
		a.w = d.size(n.Ratio)
		d.x, d.w = r.x+a.w, 1
		b.x = d.x + 1
		b.w -= a.w + 1
	} else {
		d.origin, d.span = r.y, r.h
		d.low, d.high = n.A.minHeight(), r.h-n.B.minHeight()-1
		if d.low > d.high {
			// Let descendants collapse only when the full stack cannot fit.
			d.low, d.high = paneMinRows, r.h-paneMinRows-1
		}
		a.h = d.size(n.Ratio)
		d.y, d.h = r.y+a.h, 1
		b.y = d.y + 1
		b.h -= a.h + 1
	}
	f.dividers = append(f.dividers, d)
	f.place(n.A, a, focus, base)
	f.place(n.B, b, focus, k)
}
