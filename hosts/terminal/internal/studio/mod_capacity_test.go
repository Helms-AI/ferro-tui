package studio

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

// FERRO_TUI_CAPACITY=1 enables the timed workload. Use a non-race build.
// Measurements end at SimulationScreen.Show, excluding terminal transport,
// provider inference and process launch.
func TestModCapacity(t *testing.T) {
	if os.Getenv("FERRO_TUI_CAPACITY") != "1" {
		t.Skip("set FERRO_TUI_CAPACITY=1 to record frame latency")
	}
	t.Setenv("PATH", t.TempDir())
	for _, count := range []int{100, 1000} {
		t.Run(fmt.Sprintf("%dMods", count), func(t *testing.T) {
			dir, cfg, root := t.TempDir(), t.TempDir(), t.TempDir()
			m, err := mod.Dashboard("Summary", []mod.Component{
				{Kind: "text", Value: "Ready"},
				{Kind: "metric", Binding: "workspace.files"},
			})
			if err != nil {
				t.Fatal(err)
			}
			for i := range count {
				entry := m
				entry.ID = fmt.Sprintf("board-%04d", i)
				entry.Name = fmt.Sprintf("Board %04d", i)
				data, err := json.Marshal(entry)
				if err != nil {
					t.Fatal(err)
				}
				folder := filepath.Join(root, entry.ID)
				if err := os.Mkdir(folder, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(folder, "mod.json"), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := mod.Open(cfg).AddRoot(root); err != nil {
				t.Fatal(err)
			}
			prefs := defaults()
			prefs.Agent = "offline"
			prefs.Layouts[prefs.Start] = capacityLayout(count)
			if err := prefs.Layouts[prefs.Start].validate(0); err != nil {
				t.Fatal(err)
			}
			screen := composerScreen(t, 144, 54)
			start := time.Now()
			w := newWorkspace(dir, cfg, "", prefs, nil)
			w.paint(screen)
			first := time.Since(start)
			scan := func() {
				t.Helper()
				entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
				if err != nil {
					t.Fatal(err)
				}
				w.receiveMods(modEvent{entries: entries, done: true})
				w.paint(screen)
			}
			scan()
			ready := time.Since(start)
			if len(w.mods.forms) != count || len(w.frame.panes) != 10 || strings.Count(screenText(screen), "Ready") < 8 {
				t.Fatalf("registered %d/%d, visible panes %d\n%s", len(w.mods.forms), count, len(w.frame.panes), screenText(screen))
			}
			start = time.Now()
			scan()
			t.Logf("offline workspace first frame=%v catalog ready=%v idle rescan + frame=%v", first, ready, time.Since(start))
			target := fmt.Sprintf("Board %04d", count-1)
			var palette []time.Duration
			for range 40 {
				w.menuAt("Commands")
				w.query.set(target[:len(target)-1])
				start = time.Now()
				w.key(tcell.NewEventKey(tcell.KeyRune, rune(target[len(target)-1]), 0))
				w.paint(screen)
				palette = append(palette, time.Since(start))
			}
			if !strings.Contains(screenText(screen), "Open "+target) {
				t.Fatal("filtered palette missed final Mod")
			}
			t.Logf("palette filter + frame p95=%v", capacityP95(palette))
			if count != 100 {
				return
			}
			w.menuAt("")
			w.resultName = "Progress"
			capacityFrames(t, w, screen, m)
		})
	}
}

func capacityLayout(count int) node {
	var rows [5]node
	for i := range rows {
		rows[i] = node{Split: "row", Ratio: 50, A: &node{Pane: "mod", Mod: fmt.Sprintf("board-%04d", count-1-2*i)}, B: &node{Pane: "mod", Mod: fmt.Sprintf("board-%04d", count-2-2*i)}}
	}
	rows[0].A = &node{Pane: "chat"}
	rows[0].B = &node{Pane: "output"}
	layout := &rows[4]
	for i := 3; i >= 0; i-- {
		layout = &node{Split: "column", Ratio: 100 / (5 - i), A: &rows[i], B: layout}
	}
	return *layout
}

func capacityP95(samples []time.Duration) time.Duration {
	slices.Sort(samples)
	return samples[(95*len(samples)+99)/100-1]
}

// Mirror the event loop's progress drain in 50 batches of 20 per second.
// The builder replaces the tile canvas while keeping the same workspace.
func capacityFrames(t *testing.T, w *workspace, screen tcell.SimulationScreen, m mod.Manifest) {
	for _, preview := range []bool{false, true} {
		name, limit := "typing", 50*time.Millisecond
		if preview {
			name, limit = "preview", 100*time.Millisecond
			provider := agent.Provider{ID: "codex", Name: "Codex"}
			w.agents = []agent.Provider{provider}
			w.prefs.Agent = provider.ID
			w.menuAt(builderMenu)
			w.mods.builder = modBuilder{stage: builderWaiting, request: agent.Request{Provider: provider, Effort: w.prefs.requestEffort(provider.ID)}}
		}
		var samples []time.Duration
		start := time.Now()
		for i := range 50 {
			revision := fmt.Sprintf("Revision %03d", i)
			m.View = slices.Clone(m.View)
			m.View[0].Value = revision
			if err := mod.Validate(m); err != nil {
				t.Fatal(err)
			}
			time.Sleep(time.Until(start.Add(time.Duration(i+1) * 20 * time.Millisecond)))
			if cap(w.updates)-len(w.updates) < 20 {
				t.Fatal("progress batch exceeds queue")
			}
			for j := range 20 {
				w.updates <- update{progress: fmt.Sprintf("Step %d", i*20+j+1)}
			}
			since := time.Now()
			for len(w.updates) > 0 {
				w.receive(<-w.updates)
			}
			if preview {
				w.previewDashboard(m)
			} else {
				w.key(tcell.NewEventKey(tcell.KeyRune, 'x', 0))
			}
			w.paint(screen)
			samples = append(samples, time.Since(since))
			if w.output != fmt.Sprintf("Step %d", (i+1)*20) {
				t.Fatal("incomplete progress batch")
			}
			shown := screenText(screen)
			if !preview && (len(w.frame.panes) != 10 || !strings.Contains(shown, strings.Repeat("x", i+1)) || !strings.Contains(shown, w.output)) {
				t.Fatalf("input or progress missing on frame %d", i)
			}
			if preview && !strings.Contains(shown, revision) {
				t.Fatalf("missing %s", revision)
			}
		}
		p95 := capacityP95(samples)
		t.Logf("%s 1000 updates in %v, 50 frames p95=%v budget=%v", name, time.Since(start), p95, limit)
		if p95 > limit {
			t.Errorf("%s p95 exceeded %v", name, limit)
		}
	}
}
