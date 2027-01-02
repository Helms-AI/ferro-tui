package studio

import (
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const planPickerMenu = "Agent tasks"

type planPicker struct {
	filter        string
	choice        int
	batch         *comparisonBatch
	replies       []agentReply
	focus         *node
	tasks, marked []mod.TaskSnapshot
	sources       map[mod.TaskSnapshot][]string
}

func (w *workspace) currentPlans(p *planPicker) bool {
	if p == nil || w.active() != p.focus || !slices.Equal(p.replies, w.visibleBatch(p.batch)) {
		w.notice = "Comparison changed · Reopen commands"
		return false
	}
	return w.canPreviewTemplate()
}

func (w *workspace) planOptions() []option {
	p := w.mods.plans
	if p == nil {
		return nil
	}
	var rows []option
	for _, task := range p.tasks {
		label := checkbox(slices.Contains(p.marked, task)) + task.Title
		detail := task.Status + " · " + strings.Join(p.sources[task], ", ")
		rows = append(rows, option{label, detail, func() {
			if w.mods.plans != p || w.menu != planPickerMenu {
				return
			}
			if i := slices.Index(p.marked, task); i >= 0 {
				p.marked = slices.Delete(p.marked, i, i+1)
				return
			}
			if len(p.marked) >= 32 {
				w.notice = "Choose up to 32 tasks"
				return
			}
			next := append(p.marked, task)
			if _, err := mod.ProjectBoardWithTasks("Project board", next); err != nil {
				w.notice = "Choose only one status per task"
				return
			}
			p.marked = next
		}})
	}
	return rows
}

func (w *workspace) previewPlans(p *planPicker, tasks []mod.TaskSnapshot) {
	if !w.currentPlans(p) {
		return
	}
	if len(tasks) == 0 {
		w.notice = "Mark tasks with Ctrl+T first"
		return
	}
	board, err := mod.ProjectBoardWithTasks("Project board", tasks)
	if err != nil {
		w.notice = "Check task conflicts or choose up to 32 tasks"
		return
	}
	w.menuAt("")
	w.previewDashboardTemplate(board)
}
