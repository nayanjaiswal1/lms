package bundle

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/generator"
)

// LoadLegacy loads one course from the legacy layout: canonical markdown in
// coursesDir/<name> and, when translationsDir is set, loose translations
// translationsDir/<name>/<path>.<lang>.md, which become I18n["<lang>/<path>.md"].
func LoadLegacy(coursesDir, translationsDir, name string) (Course, error) {
	dir := filepath.Join(coursesDir, name)
	docs, err := generator.Load(dir)
	if err != nil {
		return Course{}, fmt.Errorf("bundle.LoadLegacy: %s: %w", name, err)
	}
	meta, err := canonical.LoadCourseMeta(dir)
	if err != nil {
		return Course{}, fmt.Errorf("bundle.LoadLegacy: %s: %w", name, err)
	}
	for _, d := range docs {
		d.Path = "" // source path is not part of the bundle
	}
	c := Course{Meta: meta, Docs: docs}
	if translationsDir == "" {
		return c, nil
	}
	root := filepath.Join(translationsDir, name)
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return c, nil
	}
	files, err := ReadDir(root)
	if err != nil {
		return Course{}, fmt.Errorf("bundle.LoadLegacy: %s translations: %w", name, err)
	}
	for p, b := range files {
		if !strings.HasSuffix(p, ".md") {
			return Course{}, fmt.Errorf("bundle.LoadLegacy: %s: unexpected translation file %q", name, p)
		}
		base := strings.TrimSuffix(p, ".md")
		i := strings.LastIndex(base, ".")
		if i < 0 || strings.Contains(base[i+1:], "/") {
			return Course{}, fmt.Errorf("bundle.LoadLegacy: %s: translation %q must be <path>.<lang>.md", name, p)
		}
		if c.I18n == nil {
			c.I18n = Tree{}
		}
		c.I18n[base[i+1:]+"/"+base[:i]+".md"] = b
	}
	return c, nil
}

// ReadDir reads every regular file under root into a Tree.
func ReadDir(root string) (Tree, error) {
	t := Tree{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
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

// WriteDir atomically replaces dst with the tree: it is written to a sibling
// temp directory first, then renamed into place, so dst is never partial.
func WriteDir(dst string, t Tree) error {
	parent := filepath.Dir(dst)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("bundle.WriteDir: %w", err)
	}
	tmp, err := os.MkdirTemp(parent, "."+filepath.Base(dst)+".tmp-")
	if err != nil {
		return fmt.Errorf("bundle.WriteDir: %w", err)
	}
	defer os.RemoveAll(tmp)
	for p, b := range t {
		full := filepath.Join(tmp, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return fmt.Errorf("bundle.WriteDir: %w", err)
		}
		if err := os.WriteFile(full, b, 0o644); err != nil {
			return fmt.Errorf("bundle.WriteDir: %w", err)
		}
	}
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return fmt.Errorf("bundle.WriteDir: %w", err)
	}
	old := tmp + ".old"
	if err := os.Rename(dst, old); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("bundle.WriteDir: %w", err)
	}
	defer os.RemoveAll(old)
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Rename(old, dst) // restore the previous tree
		return fmt.Errorf("bundle.WriteDir: %w", err)
	}
	return nil
}

func keyOf(d *canonical.Document) string {
	switch d.Kind {
	case canonical.KindLesson:
		return d.Lesson.IDKey
	case canonical.KindQuiz:
		return d.Quiz.IDKey
	}
	return d.Lab.IDKey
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
			m[keyOf(d)] = d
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
