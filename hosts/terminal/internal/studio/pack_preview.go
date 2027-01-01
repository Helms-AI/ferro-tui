package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

type packPreview struct {
	base     mod.Manifest
	sections mod.DashboardSections
	history  mod.Draft
}

// Compute the composition once at inspection time, independent of repaints
// and subsequent file changes. Activation transfers the staged history.
func preparePackPreview(base mod.Manifest, catalog []mod.Manifest) (*packPreview, error) {
	sections, err := mod.NewDashboardSections(catalog)
	if err != nil {
		return nil, err
	}
	p := &packPreview{sections: sections}
	if err := p.history.Push(base); err != nil {
		return nil, err
	}
	p.base, _ = p.history.Current()
	if err := p.history.AddPackTabs(sections, base.Title); err != nil {
		return nil, err
	}
	return p, nil
}

func (w *workspace) previewPackTabs(p *packPreview) {
	if !w.canPreviewTemplate() {
		return
	}
	b := modBuilder{history: p.history, focus: true, sections: p.sections, fromPack: true, packTitle: p.base.Title}
	b.preview.update(p.base)
	b.instruction.set("Add all pack templates as tabs")
	b.showPackTabs()
	w.openTemplatePreview(b)
}

func (b *modBuilder) showPackTabs() {
	next, _ := b.history.Current()
	b.recordRevision(next)
	b.preview.selectRootTab(len(rootTabs(next)) - 1)
}
