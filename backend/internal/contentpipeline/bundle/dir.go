package bundle

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
)

// ReadDir reads every regular file under root into a Tree. Symlinks and other
// special files are rejected (lstat semantics, never followed), and the size
// caps are enforced before a file is read.
func ReadDir(root string) (Tree, error) {
	t := Tree{}
	var total int64
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s: not a regular file (symlinks and special files are not allowed)", p)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		total += info.Size()
		switch {
		case info.Size() > MaxFileBytes:
			return fmt.Errorf("%s: %d bytes exceeds the per-file limit of %d", p, info.Size(), MaxFileBytes)
		case total > MaxTreeBytes:
			return fmt.Errorf("tree exceeds the limit of %d bytes", MaxTreeBytes)
		case len(t) >= MaxTreeFiles:
			return fmt.Errorf("tree exceeds the limit of %d files", MaxTreeFiles)
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		t[filepath.ToSlash(rel)] = b
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("bundle.ReadDir: %w", err)
	}
	return t, nil
}

// Diff lists every difference between two courses (nil when deep-equal).
// Documents are matched by id_key, so order is irrelevant.
func Diff(want, got Course) []string {
	var out []string
	if !reflect.DeepEqual(want.Meta, got.Meta) {
		out = append(out, "course meta differs")
	}
	index := func(c Course) map[string]*canonical.Document {
		m := map[string]*canonical.Document{}
		for _, d := range c.Docs {
			m[d.Common().IDKey] = d
		}
		return m
	}
	w, g := index(want), index(got)
	if len(w) != len(want.Docs) || len(g) != len(got.Docs) {
		out = append(out, "duplicate id_key among documents")
	}
	for k, wd := range w {
		gd, ok := g[k]
		switch {
		case !ok:
			out = append(out, k+": missing after round trip")
		case !reflect.DeepEqual(wd, gd):
			out = append(out, k+": differs after round trip")
		}
	}
	for k := range g {
		if _, ok := w[k]; !ok {
			out = append(out, k+": unexpected after round trip")
		}
	}
	if len(want.I18n) != len(got.I18n) {
		out = append(out, "i18n file count differs")
	}
	for p, b := range want.I18n {
		if gb, ok := got.I18n[p]; !ok || !bytes.Equal(b, gb) {
			out = append(out, "i18n/"+p+": differs after round trip")
		}
	}
	sort.Strings(out)
	return out
}
