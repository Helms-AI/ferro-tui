package studio

import (
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Each accepted scan replaces the catalog. Store positions so lookups always
// return the current entry, including its current provider bindings.
type modIndex struct {
	readyCount, pausedCount, disabledCount int
	first                                  *mod.Entry
	count                                  int
	byID                                   map[string][]int
	byPath                                 map[string]int
	duplicatePaths                         map[string]bool
	groups                                 []string
	paneProvider                           string
	paneCounts                             map[int]int
}

func (m *modWorkspace) catalogIndex() *modIndex {
	entries := m.entries
	if len(entries) == 0 {
		m.index = modIndex{}
		return &m.index
	}
	if m.index.count == len(entries) && m.index.first == &entries[0] {
		return &m.index
	}
	index := modIndex{first: &entries[0], count: len(entries), byID: make(map[string][]int, len(entries)), byPath: make(map[string]int, len(entries))}
	seen := make(map[string]bool)
	for i := range entries {
		e := &entries[i]
		switch {
		case e.Disabled:
			index.disabledCount++
		case e.Problem != "" || slices.ContainsFunc(e.Bindings, func(b mod.Binding) bool { return b.Problem != "" }):
			index.pausedCount++
		default:
			index.readyCount++
		}
		if e.ID != "" {
			index.byID[e.ID] = append(index.byID[e.ID], i)
		}
		if _, ok := index.byPath[e.Path]; !ok {
			index.byPath[e.Path] = i
		} else {
			if index.duplicatePaths == nil {
				index.duplicatePaths = make(map[string]bool)
			}
			index.duplicatePaths[e.Path] = true
		}
		if !e.Disabled && e.Problem == "" && !seen[e.Menu] && !slices.Contains(menuNames, e.Menu) {
			index.groups = append(index.groups, e.Menu)
			seen[e.Menu] = true
		}
	}
	slices.Sort(index.groups)
	m.index = index
	return &m.index
}

func (w *workspace) modNamed(id string) *mod.Entry {
	m := &w.mods
	var fallback *mod.Entry
	for _, i := range m.catalogIndex().byID[id] {
		e := &m.entries[i]
		if e.ID != id {
			continue
		}
		if !e.Disabled && e.Problem == "" {
			return e
		}
		if fallback == nil {
			fallback = e
		}
	}
	return fallback
}
