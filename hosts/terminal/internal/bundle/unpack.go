package bundle

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func (a archive) label() string {
	if a.build != "" {
		return a.build
	}
	if len(a.files) == 1 {
		for _, out := range a.files {
			return out
		}
	}
	if strings.Contains(a.url, "ferro-marketplace") {
		return "Ferro Marketplace tools"
	}
	if strings.Contains(a.url, "ferro-capture") {
		return "Ferro Capture"
	}
	return "Ferro Memories"
}

func (a archive) unpack(ctx context.Context, data []byte, stage string) error {
	dir := stage
	if a.build != "" {
		var err error
		dir, err = os.MkdirTemp(stage, ".build-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
	}
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer gz.Close()
	members := tar.NewReader(io.LimitReader(gz, 64<<20))
	count := 0
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		header, err := members.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		name, ok := a.files[header.Name]
		if !ok {
			continue
		}
		if header.Typeflag != tar.TypeReg || header.Size <= 0 || header.Size > maxDownload || !filepath.IsLocal(name) {
			return fmt.Errorf("invalid member for %s", name)
		}
		out := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(out), 0700); err != nil {
			return err
		}
		mode := os.FileMode(0700)
		if a.build != "" || strings.HasSuffix(name, ".py") {
			mode = 0600
		}
		file, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if err != nil {
			return err
		}
		_, copyErr := io.CopyN(file, members, header.Size)
		if err := errors.Join(copyErr, file.Close()); err != nil {
			return err
		}
		count++
	}
	if count != len(a.files) {
		return errors.New("incomplete archive")
	}
	if a.build == "" {
		return nil
	}

	// Output and source names passed to the compiler are always fixed relative
	// paths. The install location can include spaces or shell metacharacters.
	args := []string{"build", "src", "-o", "tool"}
	if a.build == "ferro-architect" {
		args = []string{"build", "--plugger", "src/architect/architect.lock", "src/architect/main.ferro", "-o", "tool"}
	}
	cmd := exec.CommandContext(ctx, filepath.Join(stage, "ferro"), args...)
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("build failed, check that clang is installed: %w", err)
	}
	out := filepath.Join(dir, "tool")
	if err := os.Chmod(out, 0700); err != nil {
		return err
	}
	return os.Rename(out, filepath.Join(stage, a.build))
}
