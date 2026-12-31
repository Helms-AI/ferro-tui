// Package bundle provisions the public Ferro tools in a private, versioned bin directory.
package bundle

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

var currentPlan = sync.OnceValues(func() (plan, error) {
	if runtime.GOOS != "darwin" {
		return platformPlan(platform, 0)
	}
	raw, err := exec.Command("/usr/bin/sw_vers", "-productVersion").Output()
	if err != nil {
		return nil, fmt.Errorf("cannot determine macOS version: %w", err)
	}
	version, _, _ := strings.Cut(strings.TrimSpace(string(raw)), ".")
	major, err := strconv.Atoi(version)
	if err != nil {
		return nil, errors.New("cannot read macOS version")
	}
	return platformPlan(platform, major)
})

// Report lists executable names. Ancillary libraries and helpers are omitted.
type Report struct {
	Installed   []string `json:"installed"`
	Unsupported []string `json:"unsupported"`
}

type downloader func(context.Context, string) ([]byte, error)

const (
	platform    = runtime.GOOS + "/" + runtime.GOARCH
	maxDownload = 32 << 20
	checksums   = ".ferro-tui.sha256"
)

// DefaultDir returns a private PATH entry. A different set of pins gets a
// different directory so an update never replaces an older working toolset.
func DefaultDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	p, err := currentPlan()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "ferro-tui", p.id(), "bin"), nil
}

func (p plan) id() string {
	hash := sha256.New()
	for _, a := range p {
		io.WriteString(hash, a.digest)
	}
	return fmt.Sprintf("tools-%x", hash.Sum(nil)[:8])
}

// Install publishes all supported tools as a single directory, or leaves the
// destination untouched. An existing matching installation is usable offline.
func Install(ctx context.Context, dir string, progress func(string)) (Report, error) {
	p, err := currentPlan()
	if err != nil {
		return Report{}, err
	}
	if err = p.install(ctx, dir, download, progress); err != nil {
		return Report{}, err
	}
	return p.report(), nil
}

func download(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	client := http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not fetch %s", url)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d fetching %s", resp.StatusCode, url)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxDownload+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxDownload {
		return nil, errors.New("tool download too large")
	}
	return body, nil
}

func (p plan) install(ctx context.Context, dir string, fetch downloader, progress func(string)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !filepath.IsAbs(dir) || dir != filepath.Clean(dir) || dir == "/" {
		return errors.New("choose an absolute directory dedicated to Ferro tools")
	}
	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	if info, err := os.Lstat(parent); err != nil || !info.IsDir() {
		return fmt.Errorf("expected a directory, not a link at %s", parent)
	}
	if info, err := os.Lstat(dir); err == nil {
		if !info.IsDir() {
			return fmt.Errorf("refusing to replace %s", dir)
		}
		return p.verify(dir)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".install-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)

	for i, a := range p {
		if err := ctx.Err(); err != nil {
			return err
		}
		if progress != nil {
			progress(fmt.Sprintf("Downloading %s (%d/%d)", a.label(), i+1, len(p)))
		}
		data, err := fetch(ctx, a.url)
		if err != nil {
			return err
		}
		if fmt.Sprintf("%x", sha256.Sum256(data)) != a.digest {
			return fmt.Errorf("SHA-256 mismatch for %s", a.label())
		}
		if err := a.unpack(ctx, data, stage); err != nil {
			return fmt.Errorf("%s: %w", a.label(), err)
		}
	}
	receipt, err := p.receipt(stage)
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(stage, checksums), receipt, 0600); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return os.Rename(stage, dir)
}

// Receipts detect local changes between setup runs. Download integrity is
// checked separately against the pins compiled into the client.
func (p plan) receipt(dir string) ([]byte, error) {
	var sum bytes.Buffer
	fmt.Fprintln(&sum, p.id())
	for _, name := range p.outputs() {
		path := filepath.Join(dir, name)
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() || info.Size() > maxDownload || info.Size() == 0 ||
			(!strings.HasSuffix(name, ".py") && info.Mode()&0100 == 0) {
			return nil, fmt.Errorf("invalid tool file %s", name)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&sum, "%x  %s\n", sha256.Sum256(data), name)
	}
	return sum.Bytes(), nil
}

func (p plan) verify(dir string) error {
	path := filepath.Join(dir, checksums)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 16384 {
		return fmt.Errorf("refusing to overwrite an unmanaged directory at %s", dir)
	}
	installed, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	current, err := p.receipt(dir)
	if err != nil {
		return err
	}
	if !bytes.Equal(installed, current) {
		return fmt.Errorf("local tools changed in %s, move that directory aside before reinstalling", dir)
	}
	return nil
}
