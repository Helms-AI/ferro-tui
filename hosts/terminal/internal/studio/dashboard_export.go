package studio

import (
	"errors"
	"fmt"
	"os"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const packExportField = "Export dashboard pack"
const templateExportField = "Export dashboard template"

func (w *workspace) exportDashboard(e mod.Entry) {
	w.reviewDashboardExport(e, templateExportField)
}

func (w *workspace) reviewDashboardExport(e mod.Entry, field string) {
	plan := templateExport{
		field: field, kind: "template file", changed: "Dashboard changed · reopen to export",
		disclosure: "Includes static text, lists and table data.\nExcludes live readings and permissions.",
		success:    "Dashboard template exported",
		verify:     w.verifiedDashboardSource, write: mod.Entry.ExportDashboardTemplate,
	}
	if field == packExportField {
		plan.kind = fmt.Sprintf("dashboard pack v%d", mod.DashboardPackCapabilities().PackVersion)
		plan.write = mod.Entry.ExportDashboardPack
		plan.success = "Dashboard pack exported"
	}
	w.reviewTemplateExport(e, plan)
}

type templateExport struct {
	field, kind, changed, disclosure, success string
	verify                                    func(string) (*mod.Entry, error)
	write                                     func(mod.Entry, string) error
}

func (w *workspace) reviewTemplateExport(e mod.Entry, plan templateExport) {
	provider := w.provider()
	source := func() *mod.Entry {
		if !w.canPreviewTemplate() {
			return nil
		}
		current, err := plan.verify(e.ID)
		if err != nil || !canRevise(e) || current.ID != e.ID || current.Path != e.Path ||
			current.Digest != e.Digest || current.SchemaVersion != e.SchemaVersion || w.provider() != provider {
			w.notice = plan.changed
			return nil
		}
		return current
	}
	if source() == nil {
		return
	}
	var review func(string)
	retry := func(value, notice string) {
		w.field(plan.field, review)
		w.query.set(value)
		w.notice = notice
	}
	review = func(value string) {
		current := source()
		if current == nil {
			return
		}
		path, err := w.templateExportDestination(value)
		if err != nil {
			retry(value, err.Error())
			return
		}
		w.notice = ""
		question := fmt.Sprintf("Create %s for %q?\n%s\n%s", plan.kind, current.Name, plan.disclosure, path)
		w.ask(question, func() {
			current := source()
			if current == nil {
				return
			}
			// A home directory or symlinked parent may have changed during review.
			checked, err := w.templateExportDestination(value)
			if err != nil {
				retry(value, err.Error())
				return
			}
			if checked != path {
				retry(value, "Folder changed · review the path")
				return
			}
			if err := plan.write(*current, path); err != nil {
				retry(value, err.Error())
				return
			}
			w.notice = plan.success
		})
	}
	retry("", "")
}

func (w *workspace) templateExportDestination(value string) (string, error) {
	path, ok := w.templateFilePath(value)
	if !ok {
		return "", errors.New("Choose a new .json file")
	}
	dest, err := mod.TemplateExportPath(path)
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(dest); err == nil {
		return "", errors.New("File exists · choose another name")
	} else if !os.IsNotExist(err) {
		return "", errors.New("Choose a readable folder")
	}
	return dest, nil
}
