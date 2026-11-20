// Package drift is the M3 parity gate and the M8 drift check in one place:
// every course tree is built, rendered through the generator and its row ids
// and hashes are compared with content/baseline-ids.json.
package drift

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/mindforge/backend/internal/contentpipeline/baseline"
	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/generator"
	"github.com/mindforge/backend/internal/contentpipeline/release"
)

// maxListed bounds how many differing rows an error spells out.
const maxListed = 10

// Check builds every tree (keyed by course slug) and compares the rows its
// ToCanonical -> Render path produces with the baseline rows. It returns the
// number of rows compared; any course-count, id or hash difference is an error.
func Check(trees map[string]bundle.Tree, want []baseline.Row) (int, error) {
	var got []baseline.Row
	for slug, tree := range trees {
		b, err := release.Build(tree)
		if err != nil {
			return 0, fmt.Errorf("drift: %s: %w", slug, err)
		}
		if b.Manifest.Course != slug {
			return 0, fmt.Errorf("drift: %s: manifest course is %q", slug, b.Manifest.Course)
		}
		c, err := bundle.ToCanonical(tree)
		if err != nil {
			return 0, fmt.Errorf("drift: %s: %w", slug, err)
		}
		sql, err := generator.Render(c.Docs, c.Meta, generator.Options{})
		if err != nil {
			return 0, fmt.Errorf("drift: %s: render: %w", slug, err)
		}
		rows, err := baseline.ExtractRows(slug, sql)
		if err != nil {
			return 0, fmt.Errorf("drift: %w", err)
		}
		got = append(got, rows...)
	}
	baseline.Sort(got)
	wantCourses := map[string]bool{}
	for _, r := range want {
		wantCourses[r.Course] = true
	}
	if len(trees) != len(wantCourses) {
		return 0, fmt.Errorf("drift: %d courses built, baseline has %d", len(trees), len(wantCourses))
	}
	key := func(r baseline.Row) string { return r.Course + "/" + r.Entity + "/" + r.ID }
	wantByKey := make(map[string]string, len(want))
	for _, r := range want {
		wantByKey[key(r)] = r.SHA256
	}
	var diffs []string
	seen := make(map[string]bool, len(got))
	for _, r := range got {
		seen[key(r)] = true
		switch h, ok := wantByKey[key(r)]; {
		case !ok:
			diffs = append(diffs, "extra "+key(r))
		case h != r.SHA256:
			diffs = append(diffs, "hash "+key(r))
		}
	}
	for _, r := range want {
		if !seen[key(r)] {
			diffs = append(diffs, "missing "+key(r))
		}
	}
	if len(diffs) > 0 {
		sort.Strings(diffs)
		more := ""
		if len(diffs) > maxListed {
			more = fmt.Sprintf(" (+%d more)", len(diffs)-maxListed)
			diffs = diffs[:maxListed]
		}
		return 0, fmt.Errorf("drift: %d rows differ from the baseline: %v%s", len(diffs), diffs, more)
	}
	return len(got), nil
}

// ReadBaseline loads a baseline-ids.json.
func ReadBaseline(path string) ([]baseline.Row, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("drift: %w", err)
	}
	var rows []baseline.Row
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, fmt.Errorf("drift: %s: %w", path, err)
	}
	return rows, nil
}

// ReadBundles reads every course folder directly under dir.
func ReadBundles(dir string) (map[string]bundle.Tree, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("drift: %w", err)
	}
	trees := map[string]bundle.Tree{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		t, err := bundle.ReadDir(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, fmt.Errorf("drift: %s: %w", e.Name(), err)
		}
		trees[e.Name()] = t
	}
	return trees, nil
}

// CheckDir is Check over the bundle folders in bundlesDir and a baseline file.
func CheckDir(bundlesDir, baselinePath string) (int, error) {
	want, err := ReadBaseline(baselinePath)
	if err != nil {
		return 0, err
	}
	trees, err := ReadBundles(bundlesDir)
	if err != nil {
		return 0, err
	}
	return Check(trees, want)
}
