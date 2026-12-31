package bundle

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPublishedTools(t *testing.T) {
	for _, tc := range []struct {
		platform    string
		unsupported []string
	}{
		{"darwin/arm64", nil},
		{"linux/arm64", []string{"ferro-designer", "ferrodisk-mcp"}},
		{"linux/amd64", []string{"ferro-designer", "ferro-desktop", "ferrodisk-mcp"}},
	} {
		t.Run(tc.platform, func(t *testing.T) {
			plan, err := platformPlan(tc.platform, 27)
			if err != nil {
				t.Fatal(err)
			}
			got := plan.report()
			if len(got.Installed)+len(got.Unsupported) != 9 || !slices.Equal(got.Unsupported, tc.unsupported) {
				t.Fatalf("incomplete tool matrix: %+v", got)
			}
			for _, a := range plan {
				if !strings.HasPrefix(a.url, "https://") || len(a.digest) != 64 || len(a.files) == 0 {
					t.Fatalf("unverified archive: %+v", a)
				}
			}
		})
	}
	if _, err := platformPlan("unknown/amd64", 0); err == nil {
		t.Fatal("accepted unknown host")
	}
}

type member struct {
	name, text string
	kind       byte
}

func fixture(t *testing.T, members ...member) []byte {
	t.Helper()
	var buf bytes.Buffer
	zip := gzip.NewWriter(&buf)
	tarball := tar.NewWriter(zip)
	for _, m := range members {
		h := tar.Header{Name: m.name, Mode: 0777, Size: int64(len(m.text)), Typeflag: m.kind}
		if m.kind == tar.TypeSymlink {
			h.Linkname = "/tmp/elsewhere"
		}
		if err := tarball.WriteHeader(&h); err != nil {
			t.Fatal(err)
		}
		if _, err := tarball.Write([]byte(m.text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tarball.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zip.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func fakeBundle(payload []byte) plan {
	return plan{{url: "https://example.invalid/compiler", digest: fmt.Sprintf("%x", sha256.Sum256(payload)), files: map[string]string{"release/compiler": "ferro"}}}
}

func TestInstallIsAtomicAndRepeatable(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tool kit", "bin")
	payload := fixture(t, member{"release/compiler", "compiler", tar.TypeReg}, member{"../outside", "must be ignored", tar.TypeReg})
	p := fakeBundle(payload)
	calls := 0
	fetch := func(context.Context, string) ([]byte, error) { calls++; return payload, nil }
	for range 2 {
		if err := p.install(t.Context(), dir, fetch, nil); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Fatalf("downloads %d", calls)
	}
	path := filepath.Join(dir, "ferro")
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0700 {
		t.Fatalf("executable missing or wrong mode: %v %v", info, err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "outside")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("unselected path extracted")
	}
	if err := os.WriteFile(path, []byte("changed"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := p.install(t.Context(), dir, fetch, nil); err == nil {
		t.Fatal("trusted modified tool")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "changed" {
		t.Fatal("overwrote existing file")
	}
}

func TestBadArchiveNeverPublishes(t *testing.T) {
	compiler := member{"release/compiler", "ok", tar.TypeReg}
	for _, tc := range []struct {
		name    string
		payload []byte
	}{
		{"broken", []byte("not gzip")},
		{"missing", fixture(t, member{"wrong", "ok", tar.TypeReg})},
		{"link", fixture(t, member{"release/compiler", "", tar.TypeSymlink})},
		{"duplicate", fixture(t, compiler, compiler)},
		{"checksum", fixture(t, compiler)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "bin")
			p := fakeBundle(tc.payload)
			if tc.name == "checksum" {
				p[0].digest = strings.Repeat("0", 64)
			}
			err := p.install(t.Context(), dir, func(context.Context, string) ([]byte, error) { return tc.payload, nil }, nil)
			if err == nil {
				t.Fatal("accepted unsafe payload")
			}
			if entries, err := os.ReadDir(filepath.Dir(dir)); err != nil || len(entries) > 0 {
				t.Fatalf("partial install remains: %v %v", entries, err)
			}
		})
	}
}
func TestDestinationGuards(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", ".", dir, link, filepath.Join(link, "bin")} {
		err := fakeBundle(nil).install(t.Context(), name, func(context.Context, string) ([]byte, error) { t.Fatal("unexpected network request"); return nil, nil }, nil)
		if err == nil {
			t.Fatalf("accepted %q", name)
		}
	}
}

func TestMacDeploymentTargets(t *testing.T) {
	if _, err := platformPlan("darwin/arm64", 14); err == nil {
		t.Fatal("accepted a host older than the compiler deployment target")
	}
	for _, major := range []int{15, 26, 27} {
		p, err := platformPlan("darwin/arm64", major)
		if err != nil {
			t.Fatal(err)
		}
		var compiled []string
		for _, a := range p {
			if a.build != "" {
				compiled = append(compiled, a.build)
			}
		}
		if major < 27 && !slices.Equal(compiled, []string{"ferro-acp", "ferro-harness-detect", "ferro-architect"}) {
			t.Errorf("macOS %d would install incompatible executables", major)
		}
		if major >= 27 && len(compiled) != 0 {
			t.Error("expected compatible prebuilt macOS package")
		}
		if len(p.report().Installed) != 9 || len(p.outputs()) != 10 {
			t.Errorf("unexpected output files: %v", p.outputs())
		}
	}
}
