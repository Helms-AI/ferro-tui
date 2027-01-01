package studio

import (
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const dashboardGuide = "Dashboard Mods"
const dashboardCommand = "/mod capabilities"

func dashboardQuestion(text string) bool {
	switch strings.TrimRight(strings.ToLower(text), "?.!") {
	case "what can dashboard mods do", "what can i add to a dashboard mod", "show dashboard mod capabilities":
		return true
	}
	return false
}

// Selecting an example only stages text. The normal builder still owns review.
func (w *workspace) dashboardExamples() []option {
	c := mod.DashboardCapabilities()
	var rows []option
	add := func(label, detail, example string) {
		rows = append(rows, option{label, detail, func() {
			w.menuAt("")
			w.draft.set("Build a dashboard " + example + ".")
			w.notice = "Edit the example or press Enter to review"
		}})
	}
	for _, name := range c.Bindings {
		metric, _ := mod.LookupMetric(mod.MetricID(name))
		add(metric.Discovery, name, "showing the "+name+" metric")
	}
	for _, id := range c.Destinations {
		if label, ok := mod.DestinationLabel(mod.DestinationID(id)); ok {
			add("Link · "+label, id, "with a link to "+label)
		}
	}
	for _, name := range c.Actions {
		add("Button · "+name, "Reviewed action", "with a button to run "+name+" after approval")
	}
	for _, name := range c.Components {
		add("Component · "+name, "Layout and content", "using the "+name+" component")
	}
	return rows
}
