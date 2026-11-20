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
// translationsDir/<name>/<path>.<lang>.md. Each translates the lesson whose
// id_key is "<name>/<path>" and becomes I18n["<lang>/<lesson stable_key>.md"].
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
	meta.Slug, meta.SchemaVersion = name, SchemaVersion
	for _, d := range docs {
		d.Path = "" // source path is not part of the bundle
		// The recipe file path is a source detail; bundles always use recipe.yaml.
		if d.Kind == canonical.KindLesson && d.Lesson.Lab != nil && d.Lesson.Lab.RecipeSpec != nil {
			d.Lesson.Lab.Recipe = RecipeMarker
		}
		if d.Kind == canonical.KindLab && d.Lab.RecipeSpec != nil {
			d.Lab.Recipe = RecipeMarker
		}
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
		// Legacy files are named by the lesson's path under the course; the
		// bundle keys them by the lesson's stable_key (id_key = <course>/<path>).
		stable := name + "/" + base[:i]
		if !hasLesson(docs, stable) {
			return Course{}, fmt.Errorf("bundle.LoadLegacy: %s: translation %q matches no lesson %q", name, p, stable)
		}
		c.I18n[base[i+1:]+"/"+stable+".md"] = b
	}
	return c, nil
}

func hasLesson(docs []*canonical.Document, key string) bool {
	for _, d := range docs {
		if d.Kind == canonical.KindLesson && d.Lesson.IDKey == key {
			return true
		}
	}
	return false
}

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

// WriteDir replaces dst with the tree. The tree is checked with CheckTree,
// written to a sibling temp directory, then swapped in with two renames (dst
// aside, temp into place). That is not a single atomic step: a crash between
// the renames leaves dst missing and the previous tree in a ".<name>.tmp-*.old"
// sibling. Callers run CleanStale before a batch to remove such leftovers.
func WriteDir(dst string, t Tree) error {
	if err := CheckTree(t); err != nil {
		return fmt.Errorf("bundle.WriteDir: %w", err)
	}
	parent := filepath.Dir(dst)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("bundle.WriteDir: %w", err)
	}
	tmp, err := os.MkdirTemp(parent, staleName(filepath.Base(dst)))
	if err != nil {
		return fmt.Errorf("bundle.WriteDir: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }() // best-effort temp cleanup
	for p, b := range t {
		full := filepath.Join(tmp, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return fmt.Errorf("bundle.WriteDir: %w", err)
		}
		if err := os.WriteFile(full, b, 0o644); err != nil {
			return fmt.Errorf("bundle.WriteDir: %w", err)
		}
	}
	old := tmp + ".old"
	if err := os.Rename(dst, old); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("bundle.WriteDir: %w", err)
	}
	defer func() { _ = os.RemoveAll(old) }() // best-effort temp cleanup
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Rename(old, dst) // restore the previous tree
		return fmt.Errorf("bundle.WriteDir: %w", err)
	}
	return nil
}

func staleName(base string) string { return "." + base + ".tmp-" }

// CleanStale removes the ".*.tmp-*" siblings an interrupted WriteDir left in dir.
func CleanStale(dir string) error {
	matches, err := filepath.Glob(filepath.Join(dir, ".*.tmp-*"))
	if err != nil {
		return fmt.Errorf("bundle.CleanStale: %w", err)
	}
	for _, m := range matches {
		if err := os.RemoveAll(m); err != nil {
			return fmt.Errorf("bundle.CleanStale: %w", err)
		}
	}
	return nil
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
