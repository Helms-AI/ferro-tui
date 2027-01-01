package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRepairOwnerPendingMetrics(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	m, err := mod.Dashboard("Untitled", []mod.Component{{Kind: "metrics", Value: "dashboard:team-board"}})
	if err != nil || !w.previewDashboardTemplate(m) {
		t.Fatal(err, w.notice)
	}
	w.stageNewMod("", "Team board")
	d, err := w.startDraftRepair()
	if err != nil || d.owner != "team-board" || len(d.links) != 1 || d.links[0].status != "Self reference" {
		t.Fatalf("expected pending dashboard identity, got %+v %v", d, err)
	}
}

func TestRepairOwnerExcludesPendingName(t *testing.T) {
	w, _, _ := draftRepairFixture(t, false)
	w.keepBuilder("")
	// A catalog refresh can register a colliding ID after review opens.
	w.mods.wizard.name = "Brief"
	d, err := w.startDraftRepair()
	if err != nil {
		t.Fatal(err)
	}
	if refs, err := w.draftCandidates(d, d.links[0]); err == nil || len(refs) != 0 {
		t.Fatal("offered pending owner", refs)
	}
}

func TestRepairOwnerGuardsReview(t *testing.T) {
	for _, changed := range []bool{true, false} {
		w, _, _ := draftRepairFixture(t, false)
		b := &w.mods.builder
		b.instruction.set("unfinished private instruction")
		w.keepBuilder("")
		d, err := w.startDraftRepair()
		if err != nil {
			t.Fatal(err)
		}
		r := d.links[0]
		d.candidates, err = w.draftCandidates(d, r)
		if err != nil || len(d.candidates) != 1 {
			t.Fatal(err)
		}
		if changed {
			w.mods.wizard.name = "Other board"
		}
		b.comparison = previousDesign
		b.redoAnswers = []map[string]redoAnswer{{}}
		err = w.applyDraftRepair(d, r, d.candidates[0])
		if changed {
			if err == nil || b.history.Revision() != 1 || len(b.turns) != 0 {
				t.Error("accepted changed pending owner")
			}
		} else if err != nil || b.history.Revision() != 2 || len(b.turns) != 1 || b.turns[0].request != "Repair broken links" || b.comparison != noComparison || b.redoAnswers != nil {
			t.Error("incorrect review revision", err)
		}
		if b.instruction.text() != "unfinished private instruction" {
			t.Error("lost pending instruction")
		}
	}
}

func TestRepairOwnerAfterReview(t *testing.T) {
	w, _, _ := draftRepairFixture(t, false)
	w.stageNewMod("", "Old")
	w.menuAt(builderMenu)
	d, err := w.startDraftRepair()
	if err != nil || d.owner != "" {
		t.Fatal("inherited inactive wizard identity", err)
	}
}
