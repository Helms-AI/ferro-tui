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

func (w *workspace) offerCombinedBoard(actions *replyActions, focused agentReply) {
	batch := focused.thread.batch
	replies := w.visibleBatch(batch)
	if len(replies) < 2 {
		return
	}
	var tasks []mod.TaskSnapshot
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
			if !slices.Contains(tasks, task) {
				tasks = append(tasks, task)
			}
		}
	}
	actions.options = append(actions.options, option{"Combine agent checklists", "Preview", func() {
		if w.menu != "Commands" || w.mods.replyActions != actions {
			return
		}
		if w.active() != focused.pane || !slices.Equal(replies, w.visibleBatch(batch)) {
			w.notice = "Comparison changed · Reopen commands"
			return
		}
		if !w.canPreviewTemplate() {
			return
		}
		board, err := mod.ProjectBoardWithTasks("Project board", tasks)
		if err != nil {
			w.notice = "Check task conflicts or choose up to 32 tasks"
			return
		}
		w.menuAt("")
		w.previewDashboardTemplate(board)
	}})
}
