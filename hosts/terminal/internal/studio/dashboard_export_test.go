package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardExportRetryCancel(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	w.draft.set("pending message")
	w.attachment = "unsent attachment"
	w.exportDashboard(e)
	if w.input == nil || w.menu != templateExportField {
		t.Fatal("no destination prompt", w.notice)
	}
	for _, invalid := range []string{"", "folder/", "invalid\nname.json", "missing/file.json"} {
		w.query.set(invalid)
		keyboard(w, tcell.KeyEnter)
		if w.confirm != nil || w.menu != templateExportField || w.query.text() != invalid || w.notice == "" {
			t.Fatal("expected editable destination", invalid, w.notice)
		}
	}
	const name = "release report.json"
	file := filepath.Join(w.dir, name)
	w.query.set(name)
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, file) || !strings.Contains(w.question, e.Name) || !strings.Contains(w.question, "static text, lists and table data") || !strings.Contains(w.question, "live readings") || strings.Contains(w.question, w.attachment) {
		t.Fatal("missing export disclosure", w.question, w.notice)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("created before approval")
	}
	if err := os.WriteFile(file, []byte("other work"), 0600); err != nil {
		t.Fatal(err)
	}
	typeText(w, "y")
	if string(mustRead(t, file)) != "other work" || w.menu != templateExportField || w.query.text() != name || !strings.Contains(w.notice, "exists") || w.confirm != nil {
		t.Fatal("conflict overwrote file or lost path", w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	w.exportDashboard(e)
	typeText(w, "other.json")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil {
		t.Fatal("missing second approval")
	}
	keyboard(w, tcell.KeyEscape)
	if _, err := os.Stat(filepath.Join(w.dir, "other.json")); !os.IsNotExist(err) || w.draft.text() != "pending message" || w.attachment != "unsent attachment" || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 {
		t.Fatal("cancel changed local state")
	}
}

func TestDashboardExportRechecksSource(t *testing.T) {
	for _, change := range []string{"id", "path", "digest", "file", "disabled", "provider", "duplicate"} {
		t.Run(change, func(t *testing.T) {
			w, e := offlineRevisionFixture(t, "chat")
			w.exportDashboard(e)
			typeText(w, "review.json")
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil {
				t.Fatal("expected approval", w.notice)
			}
			current := &w.mods.entries[0]
			switch change {
			case "id":
				current.ID = "other"
			case "path":
				current.Path = "other"
			case "digest":
				current.Digest = "other"
			case "file":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			case "disabled":
				current.Disabled = true
			case "provider":
				w.agents = []agent.Provider{{ID: "codex"}}
				w.prefs.Agent = "codex"
			case "duplicate":
				w.mods.entries = append(w.mods.entries, e)
			}
			typeText(w, "y")
			if _, err := os.Stat(filepath.Join(w.dir, "review.json")); !os.IsNotExist(err) || w.confirm != nil || w.notice == "" {
				t.Fatal("accepted changed dashboard", w.notice)
			}
		})
	}
}

func TestDashboardExportRedirectedFolder(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	first, second := t.TempDir(), t.TempDir()
	link := filepath.Join(w.dir, "shared")
	if err := os.Symlink(first, link); err != nil {
		t.Fatal(err)
	}
	w.exportDashboard(e)
	typeText(w, "shared/team.json")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, filepath.Join(first, "team.json")) {
		t.Fatal("expected resolved destination", w.question)
	}
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(second, link); err != nil {
		t.Fatal(err)
	}
	typeText(w, "y")
	for _, dir := range []string{first, second} {
		if _, err := os.Stat(filepath.Join(dir, "team.json")); !os.IsNotExist(err) {
			t.Fatal("created file after folder changed")
		}
	}
	if w.menu != templateExportField || w.query.text() != "shared/team.json" || w.notice == "" {
		t.Fatal("redirect did not return to path review")
	}
}
