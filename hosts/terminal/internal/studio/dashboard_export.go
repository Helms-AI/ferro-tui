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
	kind, write := "template file", mod.Entry.ExportDashboardTemplate
	if field == packExportField {
		kind = fmt.Sprintf("dashboard pack v%d", mod.DashboardPackCapabilities().PackVersion)
		write = mod.Entry.ExportDashboardPack
	}
	provider := w.provider()
	source := func() *mod.Entry {
		if !w.canPreviewTemplate() {
			return nil
		}
		current, err := w.verifiedDashboardSource(e.ID)
		if err != nil || !canRevise(e) || current.ID != e.ID || current.Path != e.Path ||
			current.Digest != e.Digest || current.SchemaVersion != e.SchemaVersion || w.provider() != provider {
			w.notice = "Dashboard changed · reopen to export"
			return nil
		}
		return current
	}
	if source() == nil {
		return
	}
	var review func(string)
	retry := func(value, notice string) {
		w.field(field, review)
		w.query.set(value)
		w.notice = notice
	}
	review = func(value string) {
		current := source()
		if current == nil {
			return
		}
		path, err := w.dashboardExportDestination(value)
		if err != nil {
			retry(value, err.Error())
			return
		}
		w.notice = ""
		question := fmt.Sprintf("Create %s for %q?\nIncludes static text, lists and table data.\nExcludes live readings and permissions.\n%s", kind, current.Name, path)
		w.ask(question, func() {
			current := source()
			if current == nil {
				return
			}
			// A home directory or symlinked parent may have changed during review.
			checked, err := w.dashboardExportDestination(value)
			if err != nil {
				retry(value, err.Error())
				return
			}
			if checked != path {
				retry(value, "Folder changed · review the path")
				return
			}
			if err := write(*current, path); err != nil {
				retry(value, err.Error())
				return
			}
			w.notice = "Dashboard template exported"
			if field == packExportField {
				w.notice = "Dashboard pack exported"
			}
		})
	}
	retry("", "")
}

func (w *workspace) dashboardExportDestination(value string) (string, error) {
	path, ok := w.templateFilePath(value)
	if !ok {
		return "", errors.New("Choose a new .json file")
	}
	dest, err := mod.DashboardExportPath(path)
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
