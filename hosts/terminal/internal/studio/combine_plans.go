package studio

import (
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Pointer identity ties replies to the same approved send, even when another
// comparison has the exact same question. Never include this in a prompt.
type comparisonBatch struct{ recipients []string }

func (w *workspace) visibleBatch(batch *comparisonBatch) []agentReply {
	if batch == nil || len(batch.recipients) < 2 || w.zoom || w.frame.area.w <= 0 {
		return nil
	}
	tiles := w.layout.tiles(w.frame.area, w.focus)
	replies := make([]agentReply, 0, len(batch.recipients))
	for _, id := range batch.recipients {
		var pane *node
		for _, tile := range tiles {
			if tile.pane.Pane == "agent" && tile.pane.Agent == id {
				if pane != nil {
					return nil
				}
				pane = tile.pane
			}
		}
		if pane == nil {
			return nil
		}
		reply, ok := w.agentPaneReply(pane)
		if !ok || reply.thread.batch != batch {
			return nil
		}
		replies = append(replies, reply)
	}
	return replies
}

func (w *workspace) offerCombinedBoard(actions *contextActions, focused agentReply) {
	batch := focused.thread.batch
	replies := w.visibleBatch(batch)
	if len(replies) < 2 {
		return
	}
	p := &planPicker{batch: batch, replies: replies, focus: focused.pane, sources: make(map[mod.TaskSnapshot][]string)}
	for _, r := range replies {
		if len(r.body) > 128<<10 {
			return
		}
		rows, err := checklistTasks(r.body)
		if err != nil {
			return
		}
		// Preserve disagreements so the normal board validator can reject them.
		for _, task := range rows {
			if len(p.sources[task]) == 0 {
				p.tasks = append(p.tasks, task)
			}
			if !slices.Contains(p.sources[task], r.author) {
				p.sources[task] = append(p.sources[task], r.author)
			}
		}
	}
	add := func(label, detail string, run func()) {
		actions.options = append(actions.options, option{label, detail, func() {
			if w.menu == "Commands" && w.mods.contextActions == actions {
				run()
			}
		}})
	}
	add("Combine agent checklists", "Preview", func() { w.previewPlans(p, p.tasks) })
	add("Choose tasks from agents", "Select", func() {
		if w.currentPlans(p) {
			w.menuAt(planPickerMenu)
			w.mods.plans = p
		}
	})
}
