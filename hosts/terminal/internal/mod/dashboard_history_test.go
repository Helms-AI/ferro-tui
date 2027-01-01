package mod_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func checkVersions(t *testing.T, e mod.Entry, titles ...string) []mod.DesignVersion {
	t.Helper()
	versions, err := e.DashboardHistory()
	if err != nil || len(versions) != len(titles) {
		t.Fatalf("got %d versions, want %d: %v", len(versions), len(titles), err)
	}
	for i, title := range titles {
		if versions[i].Title != title {
			t.Fatalf("version %d = %q, want %q", i, versions[i].Title, title)
		}
	}
	return versions
}

func historyFixture(t *testing.T) (*mod.Catalog, mod.Entry, mod.Manifest) {
	t.Helper()
	m := previousDesign(t)
	m.Title = "A"
	c, e := exportSource(t, m)
	m.Title = "B"
	write(t, e.Path, m)
	return c, one(t, c), m
}

func TestDashboardHistoryVersions(t *testing.T) {
	c, e, m := historyFixture(t)
	checkVersions(t, e, "A")
	for _, title := range []string{"C", "D", "E"} {
		m.Title = title
		write(t, e.Path, m)
		e = one(t, c)
	}
	checkVersions(t, e, "D", "C", "B")
	m.Title = "C"
	write(t, e.Path, m)
	e = one(t, c)
	checkVersions(t, e, "E", "D", "B")
	m.Menu = "Private"
	write(t, e.Path, m)
	one(t, c)
	if err := os.WriteFile(e.Path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	broken := one(t, c)
	if _, err := broken.DashboardHistory(); err == nil {
		t.Fatal("invalid dashboard reported active history")
	}
	m.Title = "F"
	write(t, e.Path, m)
	e = one(t, c)
	if err := c.SetChatEnabled(e.Path, e.Digest, true); err != nil {
		t.Fatal(err)
	}
	e = one(t, c)
	versions := checkVersions(t, e, "C", "E", "D")
	if b, err := json.Marshal(versions[0]); err != nil || string(b) != `{"Title":"C"}` {
		t.Fatal("unexpected public information", err)
	}
	want, err := mod.Dashboard("D", m.View)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		got, err := e.DashboardAt(versions[2])
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatal("expected independent draft", err)
		}
		got.View[0].Children[1].Children[1].Rows[0][0] = "mutated"
		got.Commands[0].Action = "exec"
	}
	if latest := one(t, c); latest.Digest != e.Digest || !latest.ChatEnabled {
		t.Fatal("preview changed file or grant")
	}
}

func TestDashboardHistoryStale(t *testing.T) {
	for _, kind := range []string{"ABA", "changed metadata", "disabled", "removed", "unscanned", "wrong ID", "wrong schema", "empty token", "changed title", "other catalog", "replaced ID", "replaced schema"} {
		t.Run(kind, func(t *testing.T) {
			c, e, m := historyFixture(t)
			v := checkVersions(t, e, "A")[0]
			var err error
			switch kind {
			case "ABA":
				for _, title := range []string{"C", "A", "B"} {
					m.Title = title
					write(t, e.Path, m)
					one(t, c)
				}
				if _, err := e.DashboardHistory(); err == nil {
					t.Fatal("old entry accepted history with same file and predecessor")
				}
				e = one(t, c)
				checkVersions(t, e, "A", "C")
			case "changed metadata":
				m.Name = "Other"
				write(t, e.Path, m)
				e = one(t, c)
				checkVersions(t, e, "A")
			case "disabled":
				err = c.SetEnabled(e.Path, false)
			case "removed":
				err = c.Unregister(e.Path)
			case "unscanned":
				m.Title = "changed"
				write(t, e.Path, m)
			case "wrong ID":
				e.ID = "other"
			case "wrong schema":
				e.SchemaVersion = 1
			case "empty token":
				v = mod.DesignVersion{Title: "A"}
			case "changed title":
				v.Title = "Changed"
			case "other catalog":
				_, e, _ = historyFixture(t)
			case "replaced ID", "replaced schema":
				other := m
				other.ID = "other"
				if kind == "replaced schema" {
					other = sample(m.ID)
				}
				write(t, e.Path, other)
				one(t, c)
				write(t, e.Path, m)
				e = one(t, c)
				checkVersions(t, e)
			}
			if err != nil {
				t.Fatal(err)
			}
			if got, err := e.DashboardAt(v); err == nil || strings.Contains(err.Error(), e.Path) || !reflect.DeepEqual(got, mod.Manifest{}) {
				t.Fatal("stale preview", err)
			}
		})
	}
}

func TestDashboardHistoryAcceptedScans(t *testing.T) {
	for _, kind := range []string{"cancel", "disable", "unregister"} {
		t.Run(kind, func(t *testing.T) {
			c, e, m := historyFixture(t)
			v := checkVersions(t, e, "A")[0]
			switch kind {
			case "cancel":
				m.Title = "discarded"
				write(t, e.Path, m)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				if _, err := c.Scan(ctx, []string{"codex"}, func(mod.Progress) { cancel() }); err == nil {
					t.Fatal("expected cancelled scan")
				}
				m.Title = "B"
				write(t, e.Path, m)
				e = one(t, c)
				checkVersions(t, e, "A")
				if _, err := e.DashboardAt(v); err != nil {
					t.Fatal("cancelled scan invalidated token", err)
				}
				return
			case "disable":
				if err := c.SetEnabled(e.Path, false); err != nil {
					t.Fatal(err)
				}
				one(t, c)
				if err := c.SetEnabled(e.Path, true); err != nil {
					t.Fatal(err)
				}
			case "unregister":
				if err := c.Unregister(e.Path); err != nil {
					t.Fatal(err)
				}
				scan(t, c)
				if err := c.Register(e.Path); err != nil {
					t.Fatal(err)
				}
			}
			checkVersions(t, one(t, c))
		})
	}
}

func TestDashboardHistorySessionLimit(t *testing.T) {
	c, cfg := catalog(t)
	root := t.TempDir()
	if err := c.AddRoot(root); err != nil {
		t.Fatal(err)
	}
	m, err := mod.Dashboard("First", []mod.Component{{Kind: "metric", Binding: "run.build"}})
	if err != nil {
		t.Fatal(err)
	}
	for i := range 65 {
		m.ID, m.Name = fmt.Sprintf("item%d", i), "Item"
		dir := filepath.Join(root, m.ID)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(dir, "mod.json"), m)
	}
	entries, err := c.Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 65 {
		t.Fatal("missing dashboards", err)
	}
	for _, e := range entries {
		m := e.Manifest
		m.Title = "Second"
		write(t, e.Path, m)
	}
	entries, err = c.Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 65 {
		t.Fatal("missing revisions", err)
	}
	checkVersions(t, entries[0])
	for _, e := range entries[1:] {
		checkVersions(t, e, "First")
	}
	fresh, err := mod.Open(cfg).Scan(t.Context(), nil, nil)
	if err != nil || len(fresh) != 65 {
		t.Fatal("new session", err)
	}
	checkVersions(t, fresh[64])
}
