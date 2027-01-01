package mod

import "errors"

func (t TableSnapshot) searchableView() []Component {
	return []Component{
		{Kind: dashboardNavigate, Value: string(DestinationSearchTables)},
		{Kind: dashboardTable, Label: t.Label, Columns: t.Columns, Rows: t.Rows},
	}
}

// SearchableTable builds a standalone local table with a search link.
func SearchableTable(t TableSnapshot) (Manifest, error) {
	return Dashboard(t.Label, t.searchableView())
}

// AddSearchableTable adds a named table and, if needed, one dashboard-wide
// search link. Keep the root tab bar intact by using its first tab.
func (d *Draft) AddSearchableTable(t TableSnapshot) error {
	m, ok := d.Current()
	if !ok || m.SchemaVersion != dashboardVersion {
		return errors.New("Open a dashboard preview first")
	}
	if !label(t.Label) {
		return errors.New("Use a table name of 1–80 bytes")
	}
	key := dashboardTitleKey(t.Label)
	linked := false
	if hasDashboardComponent(m.View, func(c Component) bool {
		if c.Kind == dashboardNavigate && c.Value == string(DestinationSearchTables) {
			linked = true
		}
		return c.Kind == dashboardTable && dashboardTitleKey(c.Label) == key
	}) {
		return errors.New("Table already on dashboard · Choose another name")
	}
	additions := t.searchableView()
	if linked {
		additions = additions[1:]
	}
	view := &m.View
	if len(m.View) == 1 && m.View[0].Kind == dashboardTabs {
		view = &m.View[0].Children[0].Children
	}
	*view = append(*view, additions...)
	return d.Push(m)
}
