package studio

// The picker owns a single viewport width for the lifetime of its snapshot.
// Fit only the visible labels in the disposable option slice. Never replace
// prompt text in the selection or the full labels used for later resizes.
type workflowDisplay struct {
	columns int
	labels  []workflowLabel
}

type workflowLabel struct {
	source, fitted string
}

func (d *workflowDisplay) fitVisible(rows []option, area rect, selected int) {
	columns := area.w - 4
	if d.columns != columns || len(d.labels) != len(rows) {
		d.columns = columns
		d.labels = make([]workflowLabel, len(rows))
	}
	start := rangeStart(len(rows), selected, area.h)
	for i := start; i < min(len(rows), start+area.h); i++ {
		label := &d.labels[i]
		if label.source != rows[i].label {
			label.source = rows[i].label
			label.fitted = fit(clean(label.source), columns)
		}
		rows[i].label = label.fitted
	}
}
