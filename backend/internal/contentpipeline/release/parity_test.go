package release_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mindforge/backend/internal/contentpipeline/baseline"
	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/generator"
	"github.com/mindforge/backend/internal/contentpipeline/release"
)

const (
	coursesDir       = "../../../../content/courses"
	translationsDir  = "../../../../content/translations"
	baselineJSONPath = "../../../../content/baseline-ids.json"
)

func tree(t *testing.T, name string) bundle.Tree {
	t.Helper()
	c, err := bundle.LoadLegacy(coursesDir, translationsDir, name)
	if err != nil {
		t.Fatal(err)
	}
	tr, err := bundle.FromCanonical(c)
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

// TestParityWithBaseline is the migration gate: legacy markdown -> bundle ->
// Build -> ToCanonical -> Render must reproduce every baseline id AND row hash.
func TestParityWithBaseline(t *testing.T) {
	raw, err := os.ReadFile(baselineJSONPath)
	if err != nil {
		t.Fatal(err)
	}
	var want []baseline.Row
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(coursesDir)
	if err != nil {
		t.Fatal(err)
	}
	var got []baseline.Row
	courses := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		courses++
		b, err := release.Build(tree(t, e.Name()))
		if err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		// Independent ToCanonical -> Render path, as the importer will do.
		c, err := bundle.ToCanonical(tree(t, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		sql, err := generator.Render(c.Docs, c.Meta, generator.Options{})
		if err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		rows, err := baseline.ExtractRows(e.Name(), sql)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, rows...)
		if b.Manifest.Course != e.Name() {
			t.Errorf("manifest course %q, want %q", b.Manifest.Course, e.Name())
		}
	}
	wantCourses, err := baseline.CourseCount(baselineJSONPath)
	if err != nil {
		t.Fatal(err)
	}
	if courses != wantCourses {
		t.Fatalf("expected %d courses (baseline-ids.json), got %d", wantCourses, courses)
	}
	baseline.Sort(got)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parity broken: %d rows built vs %d baseline", len(got), len(want))
	}
}

func TestBuildDeterministicAndContentAddressed(t *testing.T) {
	a, err := release.Build(tree(t, "git"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := release.Build(tree(t, "git"))
	if err != nil {
		t.Fatal(err)
	}
	if a.Digest != b.Digest || !reflect.DeepEqual(a.Archive, b.Archive) {
		t.Fatal("two builds of the same folder differ")
	}
	tr := tree(t, "git")
	var p string
	for k := range tr {
		if filepath.Ext(k) == ".md" {
			p = k
			break
		}
	}
	tr[p] = append(tr[p], '\n')
	c, err := release.Build(tr)
	if err != nil {
		t.Fatal(err)
	}
	if c.Digest == a.Digest {
		t.Fatal("changing one file left the digest unchanged")
	}
}
