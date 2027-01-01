package studio

import (
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRepairCandidates(t *testing.T) {
	for _, kind := range []string{"dashboard", "workflow"} {
		t.Run(kind, func(t *testing.T) {
			w := fixture(t)
			w.agents = []agent.Provider{{ID: "codex"}, {ID: "claude"}}
			w.prefs.Agent = "codex"
			dash, err := mod.Dashboard("Links", []mod.Component{{Kind: "group", Children: []mod.Component{
				{Kind: "navigate", Value: kind + ":missing"},
				{Kind: "navigate", Value: kind + ":used"},
			}}})
			if err != nil {
				t.Fatal(err)
			}
			form, err := mod.PromptWorkflow("Review the changes")
			if err != nil {
				t.Fatal(err)
			}
			target, other := dash, form
			if kind == "workflow" {
				target, other = form, dash
			}
			entry := func(m mod.Manifest, id string) mod.Entry {
				m.ID, m.Name = id, "Label "+id
				return mod.Entry{Manifest: m, Path: "catalog/" + id, Digest: "version-" + id, Bindings: []mod.Binding{{Provider: "codex"}}}
			}
			source := entry(dash, "source")
			duplicate := entry(target, "dupe")
			duplicate.Path = "catalog/other"
			shared := entry(target, "shared")
			shared.Path = "catalog/collision"
			disabled := entry(target, "disabled")
			disabled.Disabled = true
			unsupported := entry(target, "unsupported")
			unsupported.Bindings = []mod.Binding{{Provider: "claude"}}
			broken := entry(target, "broken")
			broken.Bindings[0].Problem = "modified"
			w.mods.entries = []mod.Entry{source, entry(target, "zulu"), entry(other, "wrong"), entry(target, "used"), disabled, entry(target, "dupe"), duplicate, shared, entry(other, "collision"), unsupported, broken, entry(target, "alpha")}
			link := linkedMod{id: "missing", dashboard: kind == "dashboard"}
			want := []libraryRef{{name: "Label zulu", id: "zulu", path: "catalog/zulu", digest: "version-zulu"}, {name: "Label alpha", id: "alpha", path: "catalog/alpha", digest: "version-alpha"}}
			if got := w.repairCandidates(&source, link); !slices.Equal(got, want) {
				t.Fatalf("expected catalog order and eligible alternatives, got %v", got)
			}
			w.prefs.Agent = "claude"
			if got := w.repairCandidates(&source, link); len(got) != 1 || !got[0].matches(&unsupported) {
				t.Fatalf("did not refresh for provider change: %v", got)
			}
			if got := w.repairCandidates(nil, link); len(got) != 0 {
				t.Fatal("offered replacements without source")
			}
		})
	}
}
