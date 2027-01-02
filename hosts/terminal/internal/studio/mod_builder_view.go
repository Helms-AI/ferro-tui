package studio

import (
	"fmt"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

// This split is transient. It never becomes a saved workspace node or gives a
// generated layout permission to open an arbitrary installed Mod.
func (b *modBuilder) columns(width int) (chat, preview int) {
	if b.history.Revision() == 0 && b.partial == nil {
		return width, 0
	}
	if width < 84 {
		if b.focus || b.partial != nil {
			return 0, width
		}
		return width, 0
	}
	return width / 2, width - width/2 - 1
}

func (b *modBuilder) referenceReview(cols int) (string, string) {
	count := len(b.reviewRefs)
	label := fmt.Sprintf("%d linked Mod IDs", count)
	if count == 1 {
		label = "1 linked Mod ID"
		if detail := label + " · " + string(b.reviewRefs[0]); width(detail) <= cols {
			return detail, b.request.Prompt
		}
	}
	// This index is local to the review, separate from the sent text.
	var body strings.Builder
	for _, id := range b.reviewRefs {
		body.WriteString(string(id))
		body.WriteByte('\n')
	}
	body.WriteString("Full request\n")
	body.WriteString(b.request.Prompt)
	return label, body.String()
}

func (w *workspace) drawBuilder(p painter) {
	b := &w.mods.builder
	if b.results != nil {
		b.results.draw(w, p)
		return
	}
	if b.repairs != nil {
		w.drawDraftRepair(p, b.repairs)
		return
	}
	area := rect{0, 0, p.w, p.h}
	foot := "Enter Review    Esc Back"
	switch b.stage {
	case builderReview:
		p.line(area, 0, "Send to "+b.request.Provider.Name+"?", p.Text, p.Canvas, true)
		if b.preview.entry.SchemaVersion == 2 {
			p.line(area, 1, b.reviewContent, p.Muted, p.Canvas, false)
			p.line(area, 2, "No live readings or chat history", p.Muted, p.Canvas, false)
		} else if b.preview.entry.SchemaVersion == mod.FormCapabilities().SchemaVersion {
			p.line(area, 1, "Includes form and template text", p.Muted, p.Canvas, false)
			p.line(area, 2, "No preview answers", p.Muted, p.Canvas, false)
		} else {
			p.line(area, 1, "No chat history or preview values", p.Muted, p.Canvas, false)
		}
		// Review the full text, including any retained form definition.
		source := b.request.Prompt
		if b.preview.entry.SchemaVersion == mod.FormCapabilities().SchemaVersion {
			source = embeddedTaskDisclosure + "\nFull request\n" + source
		}
		review := rect{0, 0, p.w, p.h - 1}
		if count := len(b.reviewRefs); count > 0 {
			label, body := b.referenceReview(p.w - 4)
			source = body
			p.line(area, 3, label, p.Text, p.Canvas, false)
			review.y++
			review.h--
		}
		w.designLines(p, review, source)
		foot = "Enter Send  PgDn More  Esc Edit"
	case builderDiscard:
		p.line(area, 1, "Discard this draft?", p.Text, p.Canvas, true)
		p.line(area, 3, "Your changes have not been saved.", p.Muted, p.Canvas, false)
		foot = "y Discard    Esc Resume"
	default:
		left, right := b.columns(p.w)
		earlier := b.comparedLabel
		if earlier == "" {
			earlier = "Previous"
		}
		version := ""
		switch b.comparison {
		case previousDesign:
			version = earlier
		case currentDesign:
			version = "Current"
		}
		if left > 0 {
			col := rect{0, 0, left, p.h - 2}
			heading, hint := "Chat  /  Mod builder", "Describe a form or dashboard."
			placeholder := "Describe your Mod"
			if b.history.Revision() > 0 {
				hint = "Describe a change to review."
				placeholder = "Describe a change"
				if b.original == nil && w.provider().ID == "" {
					heading = "Mod builder · Offline"
					hint = "Try “Keep it under Quality”"
					placeholder = "Keep this Mod"
				}
			}
			if b.original != nil {
				heading = "Edit · " + b.original.Name
				if w.provider().ID == "" {
					hint = "Offline · Review with Ctrl+S"
					placeholder = "Add a metric"
					if b.preview.entry.SchemaVersion == mod.FormCapabilities().SchemaVersion {
						placeholder = "Describe a change"
					}
				}
			}
			if b.preview.fieldExample != "" {
				hint = b.preview.fieldExample
				if w.provider().ID == "" {
					placeholder = "Add a text field"
				}
			}
			p.line(col, 0, heading, p.Text, p.Canvas, !b.focus)
			var rows []line
			if len(b.turns) == 0 {
				if example := b.preview.editExample; example != "" {
					rows = append(rows, line{"Try “" + example + "”", p.Text, false})
				}
				if b.fromPack {
					for _, example := range []string{"Add pack template", "Add all pack templates as tabs"} {
						for _, part := range wrap("Try “"+example+"”", left-5) {
							rows = append(rows, line{part, p.Text, false})
						}
					}
				}
				if example := b.preview.sectionExample; example != "" {
					for _, part := range wrap("“"+example+"”", left-5) {
						rows = append(rows, line{part, p.Text, false})
					}
				}
				for _, part := range wrap(hint, left-5) {
					rows = append(rows, line{part, p.Muted, false})
				}
			} else {
				rows = b.tail.render(b.turns, left-5, p.h-6, p.palette)
			}
			if b.issue != nil {
				for _, part := range wrap(b.issue.Error(), left-5) {
					rows = append(rows, line{part, p.Warning, false})
				}
			}
			p.lines(rect{0, 2, left, p.h - 6}, rows, 0, true)
			if b.stage == builderWaiting {
				p.line(col, p.h-3, "Designing with "+b.request.Provider.Name+"…", p.Good, p.Canvas, true)
			} else {
				p.entry(rect{0, p.h - 3, left, 1}, "Ask", b.instruction, placeholder, !b.focus)
			}
		}
		if right > 0 {
			x := p.w - right
			if left > 0 {
				p.fill(rect{x - 1, 0, 1, p.h - 2}, p.Edge)
			}
			v := &b.preview
			label := version
			if label == "" && b.originalDesign() {
				label = "Original"
			}
			if label == "" {
				label = fmt.Sprintf("Draft %d", b.history.Revision())
			}
			if b.partial != nil {
				v = b.partial
				label = "Building…"
			}
			p.line(rect{x, 0, right, 1}, 0, label+" · "+v.entry.Title, p.Accent, p.Canvas, true)
			content := rect{x, 2, right, p.h - 4}
			if v.entry.SchemaVersion == 2 {
				v.dashboard.draw(w, p, content, &v.entry, b.focus, true)
				if v.dashboard.collapsed && right >= 28 {
					p.line(rect{x, 1, right, 1}, 0, "Stacked to fit this pane", p.Muted, p.Canvas, false)
				}
			} else {
				v.draw(p, content, b.focus)
			}
		}
		if b.history.Revision() > 0 {
			foot = "Tab Preview  ^S Keep  ^Z/^Y  Esc"
			if b.focus && b.preview.entry.SchemaVersion == 2 {
				foot = "Tab Chat  Ctrl+S Keep  Esc Back"
			} else if b.focus {
				foot = "Tab Chat  ↑↓ Move  ←→ Edit  ^S Keep"
			}
			if p.w >= 76 {
				foot = "Tab Switch   Ctrl+S Keep   Ctrl+Z Undo   Ctrl+Y Redo   Esc Back"
			}
		}
		if w.draftReviewReady() && len(w.agents) > 0 {
			foot = "Tab Switch  ^K Review  ^S Keep  Esc"
			if p.w >= 72 {
				foot = "Tab Switch  ^K Review draft  ^S Keep  ^Z Undo  ^Y Redo  Esc Back"
			}
		}
		if b.original != nil {
			foot = "Tab Switch  ^S Review changes  Esc"
			if p.w >= 76 {
				foot = "Tab Switch   Ctrl+S Review changes   Ctrl+Z Undo   Ctrl+Y Redo   Esc Back"
			}
		}
		switch b.comparison {
		case previousDesign:
			foot = "^Z Current  Tab View  ^S Review  Esc"
			if p.w >= 76 {
				foot = "Ctrl+Z Current   Tab Switch   Ctrl+S Review changes   Esc Back"
			}
		case currentDesign:
			foot = "^Y " + earlier + "  Tab View  Esc Back"
			if p.w >= 76 {
				foot = "Ctrl+Y " + earlier + "   Tab Switch   Esc Back"
			}
		}
		if b.stage == builderWaiting {
			foot = "Esc Cancel request"
		}
		if w.notice != "" {
			p.line(area, p.h-2, w.notice, p.Warning, p.Canvas, false)
		} else if right == 0 && b.history.Revision() > 0 {
			if version == "" {
				version = "Preview ready"
			}
			p.line(area, p.h-2, version+" · "+b.preview.entry.Title, p.Good, p.Canvas, false)
		}
	}
	bottom := rect{0, p.h - 1, p.w, 1}
	p.fill(bottom, p.Rail)
	p.line(bottom, 0, foot, p.Text, p.Rail, false)
}

func (w *workspace) builderMouse(width, height, x, y int, click bool, direction tcell.Key) {
	b := &w.mods.builder
	if b.results != nil {
		if !click {
			w.builderKey(tcell.NewEventKey(direction, 0, 0))
		}
		return
	}
	if b.repairs != nil {
		w.draftRepairMouse(b.repairs, width, height, x, y, click, direction)
		return
	}
	if b.stage == builderReview && !click {
		w.builderKey(tcell.NewEventKey(direction, 0, 0))
		return
	}
	if b.stage != builderChat || y >= height-2 {
		return
	}
	left, right := b.columns(width)
	if x < left && click {
		b.focus = false
	}
	if right > 0 && x >= width-right {
		b.focus = true
		if b.preview.entry.SchemaVersion == 2 {
			if click {
				b.preview.dashboard.click(x-width+right, y-2)
			} else {
				b.preview.dashboard.key(dashboardWheel(direction))
			}
			return
		}
		if click {
			b.preview.click(y - 2)
		} else {
			b.preview.key(tcell.NewEventKey(direction, 0, 0))
		}
	}
}
