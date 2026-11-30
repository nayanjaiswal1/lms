package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/contentpipeline/verify"
)

// manifestImages lists the lab images a bundle's labs run in, sorted and unique.
func manifestImages(m release.Manifest) []string {
	var out []string
	for _, l := range m.Labs {
		if l.Image != "" {
			out = append(out, l.Image)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// runImages prints every lab image the bundles under --bundles need, so CI builds exactly what the manifests name.
func runImages(args []string) error {
	fs := newFlagSet("images")
	dir := fs.String("bundles", "", "directory of bundle course folders (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *dir == "" {
		return errors.New("--bundles is required")
	}
	return listImages(os.Stdout, *dir)
}

func listImages(w io.Writer, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("--bundles: %w", err)
	}
	var all []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		b, _, err := verify.Load(filepath.Join(dir, e.Name()))
		if err != nil {
			return fmt.Errorf("bundle %s: %w", e.Name(), err)
		}
		all = append(all, manifestImages(b.Manifest)...)
	}
	slices.Sort(all)
	for _, name := range slices.Compact(all) {
		if _, err := fmt.Fprintln(w, name); err != nil {
			return fmt.Errorf("write image list: %w", err)
		}
	}
	return nil
}

// readImageIDs reads "<image name> <image id>" lines (the verified-images record ci-bundle-verify.sh writes);
// blank lines and lines starting with # are ignored.
func readImageIDs(path string) (map[string]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read image ids: %w", err)
	}
	out := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if len(f) != 2 || !strings.HasPrefix(f[1], "sha256:") {
			return nil, fmt.Errorf("read image ids %s: want \"<name> sha256:<id>\", got %q", path, line)
		}
		out[f[0]] = f[1]
	}
	return out, nil
}
