package studio

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const templateFileField = "Dashboard template file"

func (w *workspace) chooseTemplateFile() {
	if !w.canPreviewTemplate() {
		return
	}
	w.notice = ""
	w.field(templateFileField, w.openTemplateFile)
}

func (w *workspace) openTemplateFile(path string) {
	if !w.canPreviewTemplate() {
		return
	}
	// The generic field closes before its callback. Reopen it on a read
	// error so a path correction does not require navigating back through F9.
	file, ok := w.templateFilePath(path)
	if !ok {
		w.notice = "Enter a template file path"
	} else {
		templates, err := mod.LoadDashboardTemplates(file)
		if err == nil {
			w.notice = ""
			w.openTemplatePack(templates)
			return
		}
		w.notice = err.Error()
	}
	w.field(templateFileField, w.openTemplateFile)
	w.query.set(path)
}

func (w *workspace) templateFilePath(path string) (string, bool) {
	if path == "" || len(path) > 4096 || clean(path) != path || strings.HasSuffix(path, "/") {
		return "", false
	}
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil || !filepath.IsAbs(home) {
			return "", false
		}
		return filepath.Join(home, path[2:]), true
	}
	return w.modFolder(path), true
}
