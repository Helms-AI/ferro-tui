package studio

import "fmt"

type filterPosition struct {
	query  string
	choice int
}

func (w *workspace) filterPosition() filterPosition {
	return filterPosition{w.query.text(), w.choice}
}

func (w *workspace) restoreTableSearch(s *tableSearch, apply bool, f *tableFacet) {
	if apply {
		s.facet = f
		s.facetLabel = ""
		if f != nil {
			s.facetLabel = fmt.Sprintf("%d.%d · %s = %s", f.table+1, f.column+1, s.tables[f.table].Columns[f.column], f.value)
		}
		s.results = nil
		s.position.choice = 0
	}
	w.menuAt(tableSearchMenu)
	w.mods.tables = s
	w.query.set(s.position.query)
	w.choice = s.position.choice
}

func (w *workspace) filterColumns(s *tableSearch) {
	w.menuAt(tableColumnMenu)
	w.mods.tables = s
	w.query.set(s.columns.query)
	w.choice = s.columns.choice
	var rows []option
	if s.facet != nil {
		rows = append(rows, option{"Clear filter", "", func() {
			if w.menu == tableColumnMenu && w.mods.tables == s {
				w.restoreTableSearch(s, true, nil)
			}
		}})
	}
	for i, t := range s.tables {
		for j, name := range t.Columns {
			detail := fmt.Sprintf("%d.%d", i+1, j+1)
			if t.Label != "" {
				detail = t.Label + " · " + detail
			}
			rows = append(rows, option{name, detail, func() {
				if w.menu == tableColumnMenu && w.mods.tables == s {
					s.columns = w.filterPosition()
					w.filterValues(s, i, j)
				}
			}})
		}
	}
	w.mods.formChoices = rows
}

func (w *workspace) filterValues(s *tableSearch, i, j int) {
	w.menuAt(tableValueMenu)
	w.mods.tables = s
	for _, value := range tableValues(s.tables[i], j) {
		label := value
		if label == "" {
			label = "Empty cell"
		}
		w.mods.formChoices = append(w.mods.formChoices, option{label, "", func() {
			if w.menu == tableValueMenu && w.mods.tables == s {
				w.restoreTableSearch(s, true, &tableFacet{i, j, value})
			}
		}})
	}
}

func (w *workspace) tableFilterKey() {
	if s := w.mods.tables; s != nil {
		s.position = w.filterPosition()
		s.columns = filterPosition{}
		w.filterColumns(s)
	}
}
