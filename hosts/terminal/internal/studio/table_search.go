package studio

import (
	"fmt"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

const tableSearchMenu = "Table search"
const tableColumnMenu = "Filter by column"
const tableValueMenu = "Filter by value"
const tableRecordMenu = "Table record"

type tableSearch struct {
	facet             *tableFacet
	position, columns filterPosition
	facetLabel        string
	board             libraryRef
	tables            []mod.TableSnapshot
	results           []option
	filter            string
	table, row        int
	page              int
}

func (w *workspace) browseTables(text string) bool {
	board, matched, err := parseTableSearch(text)
	if !matched {
		return false
	}
	if err != nil {
		w.notice = err.Error()
		return true
	}
	if w.menu != "" || w.active().Pane != "chat" || !w.canPreviewTemplate() {
		return true
	}
	e, err := w.verifiedDashboardSource(board)
	if err != nil {
		w.notice = err.Error()
		return true
	}
	w.openTableSearch(e)
	return true
}

func (w *workspace) openTableSearch(e *mod.Entry) {
	tables, err := e.Manifest.DashboardTables()
	if err != nil {
		w.notice = err.Error()
		return
	}
	if len(tables) == 0 {
		w.notice = "This dashboard has no tables"
		return
	}
	w.menuAt(tableSearchMenu)
	w.mods.tables = &tableSearch{board: libraryRef{e.Name, e.ID, e.Path, e.Digest}, tables: tables}
}

func (w *workspace) tableResults() []option {
	s := w.mods.tables
	if s == nil {
		return nil
	}
	filter := strings.ToLower(w.query.text())
	if s.results != nil && s.filter == filter {
		return s.results
	}
	facet := s.facet
	s.filter = filter
	s.results = make([]option, 0)
	for i, t := range s.tables {
		tableMatch := strings.Contains(strings.ToLower(t.Label), filter)
		for j, values := range t.Rows {
			if !facet.matches(i, values) {
				continue
			}
			col := 0
			if !tableMatch {
				for col < len(values) && !strings.Contains(strings.ToLower(values[col]), filter) {
					col++
				}
				if col == len(values) {
					continue
				}
			}
			label := values[col]
			detail := fmt.Sprintf("%d.%d", i+1, j+1)
			if t.Label != "" {
				detail = t.Label + " · " + detail
			}
			s.results = append(s.results, option{label, detail, func() {
				if w.menu != tableSearchMenu || w.mods.tables != s || s.facet != facet || filter != strings.ToLower(w.query.text()) {
					return
				}
				e, err := w.verifiedDashboardSource(s.board.id)
				if err != nil || !s.board.matches(e) {
					w.notice = "Dashboard changed · Search again"
					return
				}
				s.table, s.row = i, j
				w.menu = tableRecordMenu
				w.scroll = 0
			}})
		}
	}
	return s.results
}

func (w *workspace) drawTableRecord(p painter, r rect) {
	s := w.mods.tables
	if s == nil {
		return
	}
	t := s.tables[s.table]
	heading := fmt.Sprintf("Table %d · Row %d", s.table+1, s.row+1)
	p.line(r, 0, heading, p.Text, p.Canvas, true)
	lines := dashboardRecordLines(t.Columns, t.Rows[s.row], r.w-4)
	if t.Label != "" {
		lines = append(wrap(t.Label, r.w-4), lines...)
	}
	h := max(1, r.h-2)
	s.page = max(1, h-1)
	w.scroll = min(w.scroll, max(0, len(lines)-h))
	for i, line := range lines[w.scroll:min(len(lines), w.scroll+h)] {
		p.line(r, i+2, line, p.Text, p.Canvas, false)
	}
}

func (w *workspace) tableRecordKey(key tcell.Key) {
	s := w.mods.tables
	if s == nil {
		w.menuAt("")
		return
	}
	switch key {
	case tcell.KeyEscape:
		w.menu = tableSearchMenu
		w.scroll = 0
	case tcell.KeyDown:
		w.scroll++
	case tcell.KeyUp:
		w.scroll = max(0, w.scroll-1)
	case tcell.KeyPgDn:
		w.scroll += s.page
	case tcell.KeyPgUp:
		w.scroll = max(0, w.scroll-s.page)
	}
}
