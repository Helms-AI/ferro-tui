package studio

import (
	"fmt"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const packSelectionMenu = "Choose pack dashboards"

func (w *workspace) reviewPackSelection(refs []libraryRef) {
	provider := w.provider()
	request := w.draft.text()
	w.reviewFileExport(packExportField, "Dashboard pack exported", func() (fileExport, bool) {
		if !w.canPreviewTemplate() {
			return fileExport{}, false
		}
		if w.provider() != provider || w.draft.text() != request {
			w.notice = "Context changed · reopen the picker"
			return fileExport{}, false
		}
		var summary strings.Builder
		fmt.Fprintf(&summary, "Create dashboard pack v%d?\nIncludes static text, lists, links and table data.\nExcludes live readings and permissions.", mod.DashboardPackCapabilities().PackVersion)
		entries := make(mod.DashboardSelection, 0, len(refs))
		for i, ref := range refs {
			e, err := w.verifiedDashboardSource(ref.id)
			if err != nil || !ref.matches(e) {
				w.notice = "Dashboard changed · reopen the picker"
				return fileExport{}, false
			}
			fmt.Fprintf(&summary, "\n%d. %q", i+1, e.Name)
			if e.Name != e.Title {
				fmt.Fprintf(&summary, " → %q", e.Title)
			}
			entries = append(entries, *e)
		}
		if w.menu == packSelectionMenu {
			if err := entries.ValidatePack(); err != nil {
				w.notice = err.Error()
				return fileExport{}, false
			}
		}
		return fileExport{summary: summary.String() + exportReferences(entries...), write: entries.ExportDashboardPack}, true
	})
}
