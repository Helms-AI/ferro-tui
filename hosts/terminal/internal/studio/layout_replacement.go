package studio

import (
	"encoding/json"
	"errors"
)

func (w *workspace) replaceLayoutMod(layout node, from, to string) (node, int, error) {
	if from == to || !modRef.MatchString(from) || !modRef.MatchString(to) {
		return node{}, 0, errors.New("Choose two different Mod IDs")
	}
	doc, err := portableLayoutCopy(layout)
	if err != nil {
		return node{}, 0, err
	}
	count := 0

	for _, n := range doc.Layout.leaves() {
		if n.Pane == "mod" && n.Mod == from {
			n.Mod = to
			count++
		}
	}
	if count == 0 || w.layoutModIssue(from) == "" {
		return node{}, 0, errors.New("Choose a Mod flagged by the layout check")
	}
	if w.layoutModIssue(to) != "" {
		return node{}, 0, errors.New("Choose an available replacement Mod")
	}
	e := w.modNamed(to)
	if e == nil || !e.Current() {
		return node{}, 0, errors.New("Replacement Mod changed · Check Mods in F9")
	}
	if _, err := encodeLayoutDocument(doc.Name, doc.Layout); err != nil {
		return node{}, 0, err
	}
	return doc.Layout, count, nil
}

func portableLayoutCopy(layout node) (layoutDocument, error) {
	// Copy only portable fields. A normal layout clone retains private pane state.
	// Use the shortest valid name here. The caller checks the actual copy name.
	raw, err := encodeLayoutDocument("A", layout)
	if err != nil {
		return layoutDocument{}, err
	}
	var doc layoutDocument
	if json.Unmarshal(raw, &doc) != nil {
		return layoutDocument{}, errors.New("Cannot copy this layout")
	}
	return doc, nil
}
