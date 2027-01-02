package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

const templateDetailMenu = "Template details"

type templateInspection struct {
	combined           *packPreview
	conflict           string
	menu, query, title string
	choice             int
	catalog            []mod.Manifest
	warnings, summary  []string
}

// Keep the validated catalog and summarize the selected design once. No
// template content or live measurements are needed to describe its actions.
func (w *workspace) inspectTemplate() {
	rows := w.options()
	if w.choice < 0 || w.choice >= len(rows) {
		return
	}
	catalog := w.mods.templates
	if w.menu == templatePackMenu {
		catalog = w.mods.pack
	}
	title := rows[w.choice].label
	for _, m := range catalog {
		if m.Title != title {
			continue
		}
		// A preview has no registration ID, even if a saved Mod is called preview.
		base := m
		m.ID = ""
		review := w.reviewDependencies(m)
		inspection := &templateInspection{
			menu: w.menu, query: w.query.text(), choice: w.choice, title: title, catalog: catalog,
			warnings: review.warnings, summary: review.dashboardReviewDetails(m),
		}
		if inspection.menu == templatePackMenu && len(catalog) > 1 {
			combined, err := preparePackPreview(base, catalog)
			if err != nil {
				inspection.conflict = err.Error()
			} else {
				inspection.combined = combined
			}
		}
		w.menuAt(templateDetailMenu)
		w.mods.templateDetail = inspection
		return
	}
}

func (w *workspace) restoreTemplateList() {
	d := w.mods.templateDetail
	w.menuAt(d.menu)
	if d.menu == templatePackMenu {
		w.mods.pack = d.catalog
	} else {
		w.mods.templates = d.catalog
	}
	w.query.set(d.query)
	w.choice = d.choice
}

func (w *workspace) drawTemplateDetails(p painter, r rect) {
	d := w.mods.templateDetail
	p.line(r, 0, templateDetailMenu, p.Text, p.Canvas, true)
	if d == nil {
		return
	}
	var rows []line
	add := func(text, tone string, bold bool) {
		for _, part := range wrap(text, r.w-4) {
			rows = append(rows, line{part, tone, bold})
		}
	}
	add(d.title, p.Text, true)
	if d.conflict != "" {
		add("Cannot combine tabs · "+d.conflict, p.Warning, false)
	}
	if d.combined != nil {
		add("Combine as tabs · Preview the full pack with this design first", p.Muted, false)
	}
	if len(d.warnings) > 0 {
		add("Check local dependencies", p.Warning, true)
		for _, warning := range d.warnings {
			add(warning, p.Warning, false)
		}
	}
	for _, summary := range d.summary {
		add(summary, p.Text, false)
	}
	w.scroll = p.lines(rect{r.x, r.y + 1, r.w, r.h - 1}, rows, w.scroll, false)
}
