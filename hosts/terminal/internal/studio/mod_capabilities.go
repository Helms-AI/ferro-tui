package studio

import (
	"iter"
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

type dashboardExample struct {
	label, detail, request, search string
	build                          func() (mod.Manifest, error)
}

// Enter stages prose and Tab opens the corresponding local design. Both
// operations use the same filtered examples, including duplicate bindings.
var dashboardExamples = dashboardExampleCatalog()

func dashboardExampleCatalog() []dashboardExample {
	c := mod.DashboardCapabilities()
	var rows []dashboardExample
	add := func(label, detail, example string, build func() (mod.Manifest, error)) {
		rows = append(rows, dashboardExample{label, detail, "Build a dashboard " + example + ".", strings.ToLower(label + " " + detail), build})
	}
	for _, name := range c.Bindings {
		id := mod.MetricID(name)
		metric, _ := mod.LookupMetric(id)
		add(metric.Discovery, name, "showing the "+name+" metric", func() (mod.Manifest, error) { return mod.DashboardMetricExample(id) })
	}
	for _, name := range c.Destinations {
		id := mod.DestinationID(name)
		if label, ok := mod.DestinationLabel(id); ok {
			add("Link · "+label, name, "with a link to "+label, func() (mod.Manifest, error) { return mod.DashboardLinkExample(id) })
		}
	}
	for _, name := range c.Actions {
		add("Button · "+name, "Reviewed action", "with a button to run "+name+" after approval", func() (mod.Manifest, error) { return mod.DashboardActionExample(mod.DashboardActionID(name)) })
	}
	for _, name := range c.Components {
		detail, example := "Layout and content", "using the "+name+" component"
		if name == "metrics" {
			detail, example = "Shared metrics from a saved dashboard", "showing metrics from dashboard project-pulse"
		}
		add("Component · "+name, detail, example, func() (mod.Manifest, error) { return mod.DashboardComponentExample(name) })
	}
	return rows
}

func (w *workspace) matchingExamples() iter.Seq[dashboardExample] {
	q := strings.ToLower(w.query.text())
	return func(yield func(dashboardExample) bool) {
		for _, sample := range dashboardExamples {
			if strings.Contains(sample.search, q) && !yield(sample) {
				return
			}
		}
	}
}

func (w *workspace) dashboardExampleOptions() []option {
	var rows []option
	for sample := range w.matchingExamples() {
		rows = append(rows, option{sample.label, sample.detail, func() {
			w.menuAt("")
			w.draft.set(sample.request)
			w.notice = "Edit the example or press Enter to review"
		}})
	}
	return rows
}

func (w *workspace) previewGuideExample() {
	index := w.choice
	for sample := range w.matchingExamples() {
		if index == 0 {
			m, err := sample.build()
			if err != nil {
				w.notice = "Example unavailable"
				return
			}
			w.previewDashboardTemplate(m)
			return
		}
		index--
	}
}
