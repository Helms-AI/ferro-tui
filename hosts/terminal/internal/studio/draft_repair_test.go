package studio

import (
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func draftRepairFixture(t *testing.T, saved bool) (*workspace, *draftRepair, libraryRef) {
	t.Helper()
	w, target := workflowLookupFixture(t)
	m, err := mod.Dashboard("Repair desk", []mod.Component{{Kind: "navigate", Value: "runs.menu"}, {Kind: "navigate", Value: "workflow:lost"}})
	if err != nil {
		t.Fatal(err)
	}
	owner := ""
	if saved {
		owner = "desk"
		m.ID, m.Name = owner, "Desk"
		if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
			t.Fatal(err)
		}
		entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		w.receiveMods(modEvent{entries: entries, done: true})
		if !w.reviseMod(*w.modNamed(owner)) {
			t.Fatal(w.notice)
		}
	} else if !w.previewDashboardTemplate(m) {
		t.Fatal(w.notice)
	}
	d, err := w.startDraftRepair()
	if err != nil || d == nil || len(d.links) != 1 || d.owner != owner || d.links[0].status != "Missing" {
		t.Fatalf("missing draft repair: %v", err)
	}
	refs, err := w.draftCandidates(d, d.links[0])
	if err != nil || len(refs) != 1 || !refs[0].matches(&target) {
		t.Fatalf("wrong candidates: %v %v", refs, err)
	}
	d.candidates = refs
	return w, d, refs[0]
}

func TestDraftRepairWorkflow(t *testing.T) {
	for _, saved := range []bool{false, true} {
		w, d, ref := draftRepairFixture(t, saved)
		b := &w.mods.builder
		if err := w.applyDraftRepair(d, d.links[0], ref); err != nil {
			t.Fatal(err)
		}
		if b.history.Revision() != 2 || b.preview.entry.View[1].Value != "workflow:brief" || w.menu != builderMenu || len(b.turns) != 1 || w.attachment != "private notes" || w.draft.text() != "private draft" || saved && !b.original.Current() {
			t.Fatal("repair changed more than the draft")
		}
		if !b.history.Undo() {
			t.Fatal("not undoable")
		}
		m, _ := b.history.Current()
		if m.View[1].Value != "workflow:lost" {
			t.Fatal("lost original")
		}
		if w.applyDraftRepair(d, d.links[0], ref) == nil || !b.history.Redo() {
			t.Fatal("stale repair lost redo")
		}
	}
}

func TestDraftRepairRejectsStale(t *testing.T) {
	for _, change := range []string{"provider", "source", "replacement", "changed status", "digest", "revision", "unreviewed"} {
		t.Run(change, func(t *testing.T) {
			w, d, ref := draftRepairFixture(t, true)
			b := &w.mods.builder
			switch change {
			case "unreviewed":
				d.candidates = nil
			case "provider":
				w.agents = []agent.Provider{{ID: "codex"}}
				w.prefs.Agent = "codex"
			case "source", "replacement":
				path := ref.path
				if change == "source" {
					path = b.original.Path
				}
				if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			case "changed status":
				e := *w.modNamed("brief")
				e.ID = "lost"
				e.Disabled = true
				e.Path = "other"
				w.mods.entries = append(w.mods.entries, e)
			case "digest":
				ref.digest = "stale"
			case "revision":
				if err := b.history.Rename("Changed"); err != nil {
					t.Fatal(err)
				}
			}
			rev := b.history.Revision()
			if err := w.applyDraftRepair(d, d.links[0], ref); err == nil || rev != b.history.Revision() || len(b.turns) != 0 {
				t.Fatal("accepted stale repair")
			}
		})
	}
}

func TestDraftRepairDistinctUses(t *testing.T) {
	m, err := mod.Dashboard("Metrics", []mod.Component{{Kind: "metric", Binding: "run.test"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "pulse", "Pulse"
	w, _ := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.agents = nil
	preview, err := mod.Dashboard("Broken", []mod.Component{{Kind: "metrics", Value: "dashboard:lost"}, {Kind: "navigate", Value: "dashboard:lost"}})
	if err != nil || !w.previewDashboardTemplate(preview) {
		t.Fatal(err, w.notice)
	}
	for _, metrics := range []bool{true, false} {
		d, err := w.startDraftRepair()
		if err != nil || len(d.links) == 0 {
			t.Fatal(err)
		}
		r := d.links[0]
		for _, option := range d.links {
			if option.broken.metrics == metrics {
				r = option
			}
		}
		if r.broken.metrics != metrics {
			t.Fatal("merged link and metrics")
		}
		d.candidates, err = w.draftCandidates(d, r)
		if err != nil || len(d.candidates) != 1 {
			t.Fatal(err)
		}
		if err := w.applyDraftRepair(d, r, d.candidates[0]); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range w.mods.builder.preview.entry.View {
		if c.Value != "dashboard:pulse" {
			t.Fatal("unrepaired", c)
		}
	}
}
