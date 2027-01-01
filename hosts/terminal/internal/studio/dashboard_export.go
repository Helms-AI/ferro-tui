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
	w.reviewFileExport(plan.field, plan.success, func() (fileExport, bool) {
		current := source()
		if current == nil {
			return fileExport{}, false
		}
		return fileExport{
			summary: fmt.Sprintf("Create %s for %q?\n%s", plan.kind, current.Name, plan.disclosure) + exportReferences(*current),
			write:   func(path string) error { return plan.write(*current, path) },
		}, true
	})
}

type fileExport struct {
	summary string
	write   func(string) error
}

// Refresh the source before staging a path, before review and at approval.
func (w *workspace) reviewFileExport(field, success string, prepare func() (fileExport, bool)) {
	if _, ok := prepare(); !ok {
		return
	}
	var review func(string)
	retry := func(value, notice string) {
		w.field(field, review)
		w.query.set(value)
		w.notice = notice
	}
	review = func(value string) {
		current, ok := prepare()
		if !ok {
			return
		}
		path, err := w.templateExportDestination(value)
		if err != nil {
			retry(value, err.Error())
			return
		}
		w.notice = ""
		question := current.summary + "\n" + path
		w.ask(question, func() {
			approved, ok := prepare()
			if !ok {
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
			if err := approved.write(path); err != nil {
				retry(value, err.Error())
				return
			}
			w.notice = success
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
