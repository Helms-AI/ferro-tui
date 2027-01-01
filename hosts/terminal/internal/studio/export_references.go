package studio

import (
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// The file contains link and metric IDs, even for designs in the same pack.
// Import creates drafts and does not preserve registration identities.
func exportReferences(entries ...mod.Entry) string {
	manifests := make([]mod.Manifest, len(entries))
	for i := range entries {
		manifests[i] = entries[i].Manifest
	}
	refs := mod.DashboardReferences(manifests...)
	if len(refs) == 0 {
		return ""
	}
	var text strings.Builder
	text.WriteString("\nLocal IDs are saved. Target registrations are not included.")
	for _, id := range refs {
		text.WriteString("\n  ")
		text.WriteString(string(id))
	}
	return text.String()
}
