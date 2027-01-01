package studio

import (
	"regexp"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var taskRepairRequest = regexp.MustCompile(`(?i)^(?:please +)?(?:repair|fix) +(?:the +)?task +table[.!]?$`)

type taskDiagnosis struct {
	issue      string
	repairable bool
}

func (w *workspace) inspectTaskTable(e *mod.Entry) {
	w.mods.taskDiagnosis = taskDiagnosis{}
	if e.SchemaVersion == dashboardSchema && e.Problem == "" {
		issue, ok := e.Manifest.TaskTableIssue()
		w.mods.taskDiagnosis = taskDiagnosis{issue: issue, repairable: ok}
	}
}

func (w *workspace) canRepairTasks(e *mod.Entry) bool {
	return w.mods.taskDiagnosis.repairable && e != nil && canRevise(*e) && e.Supports(w.provider().ID)
}

func (w *workspace) reviewTaskRepair() {
	e := w.diagnosisSource()
	if !w.canRepairTasks(e) || !w.canPreviewTemplate() {
		return
	}
	if !e.Current() {
		w.mods.taskDiagnosis = taskDiagnosis{issue: "Dashboard changed · Diagnose again"}
		return
	}
	if w.reviseMod(*e) {
		b := &w.mods.builder
		b.instruction.set("Repair task table")
		w.localBuilderAction()
	}
}
