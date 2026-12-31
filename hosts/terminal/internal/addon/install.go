package addon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

type artifact struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}
type release struct {
	definition
	Artifacts map[string]artifact `json:"artifacts"`
}

var (
	validRef  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,38}/[A-Za-z0-9][A-Za-z0-9._-]{0,99}@[0-9a-f]{40}$`)
	validPath = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*(/[a-zA-Z0-9][a-zA-Z0-9._-]*)*$`)
)

type sink struct {
	remaining int
	w         io.Writer
}

func (s *sink) Write(p []byte) (int, error) {
	if len(p) > s.remaining {
		return 0, errors.New("GitHub asset exceeds size limit")
	}
	s.remaining -= len(p)
	return s.w.Write(p)
}

func fetch(ctx context.Context, ref, path string, w io.Writer, limit int) error {
	repo, sha, _ := strings.Cut(ref, "@")
	endpoint := "repos/" + repo + "/contents/" + path + "?ref=" + sha
	cmd := exec.CommandContext(ctx, "gh", "api", "--hostname", "github.com", "--method", "GET", "-H", "Accept: application/vnd.github.raw+json", endpoint)
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1")
	cmd.Stdout = &sink{remaining: limit, w: w}
	cmd.WaitDelay = time.Second
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("GitHub download failed. Check gh authentication, repository access, commit, path and file size")
	}
	return nil
}

func prepare(configDir string) (string, error) {
	if configDir == "" {
		return "", unsafeLocation
	}
	root, err := filepath.Abs(configDir)
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	if err = checkDir(root, 0022); err != nil {
		return "", err
	}
	dir := filepath.Join(root, "addons")
	for _, p := range []string{dir, filepath.Join(dir, "bin")} {
		if err = os.Mkdir(p, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return "", err
		}
		if err = checkDir(p, 0077); err != nil {
			return "", err
		}
	}
	return dir, nil
}

// Install fetches one commit-pinned manifest and its current platform's
// standalone executable. A hard link publishes each file without overwriting.
func Install(ctx context.Context, configDir, ref, id string) error {
	if !validRef.MatchString(ref) || !validID.MatchString(id) {
		return errors.New("expected owner/repo@<40 lowercase hex commit> and a lowercase tool ID")
	}
	dir, err := prepare(configDir)
	if err != nil {
		return err
	}
	manifestPath := filepath.Join(dir, id+".json")
	program := filepath.Join(dir, "bin", id)
	for _, path := range []string{manifestPath, program} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			return errors.New("private tool already exists or is inaccessible")
		}
	}

	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var body bytes.Buffer
	if err = fetch(ctx, ref, "ferro-tui/"+id+".json", &body, manifestLimit); err != nil {
		return err
	}
	var r release
	if parse(body.Bytes(), &r) != nil || !r.valid(id) {
		return invalid
	}
	platform := runtime.GOOS + "-" + runtime.GOARCH
	item, ok := r.Artifacts[platform]
	if !ok {
		return fmt.Errorf("private tool has no executable for %s", platform)
	}
	if !validPath.MatchString(item.Path) || len(item.Path) > 512 || !validDigest.MatchString(item.SHA256) {
		return invalid
	}

	bin, err := os.CreateTemp(dir, ".binary-*")
	if err != nil {
		return err
	}
	defer os.Remove(bin.Name())
	h := sha256.New()
	err = fetch(ctx, ref, item.Path, io.MultiWriter(bin, h), binaryLimit)
	closeErr := bin.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	info, err := os.Stat(bin.Name())
	if err != nil || info.Size() == 0 || fmt.Sprintf("%x", h.Sum(nil)) != item.SHA256 {
		return errors.New("private tool failed SHA-256 verification")
	}
	if err = os.Chmod(bin.Name(), 0700); err != nil {
		return err
	}

	file, err := os.CreateTemp(dir, ".manifest-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	m := installed{definition: r.definition, Program: program, SHA256: item.SHA256}
	err = json.NewEncoder(file).Encode(m)
	closeErr = file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err = os.Link(bin.Name(), program); err != nil {
		return err
	}
	if err = os.Link(file.Name(), manifestPath); err != nil {
		if f, statErr := os.Lstat(program); statErr == nil && os.SameFile(info, f) {
			_ = os.Remove(program)
		}
		return err
	}
	return nil
}
