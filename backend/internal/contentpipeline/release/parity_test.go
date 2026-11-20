package release_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/drift"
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
// Build -> ToCanonical -> Render must reproduce every baseline id AND row hash
// (shared with `mf drift` through the drift package).
func TestParityWithBaseline(t *testing.T) {
	want, err := drift.ReadBaseline(baselineJSONPath)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(coursesDir)
	if err != nil {
		t.Fatal(err)
	}
	trees := map[string]bundle.Tree{}
	for _, e := range entries {
		if e.IsDir() {
			trees[e.Name()] = tree(t, e.Name())
		}
	}
	if _, err := drift.Check(trees, want); err != nil {
		t.Fatal(err)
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
