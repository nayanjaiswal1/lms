package bundle_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mindforge/backend/internal/contentpipeline/baseline"
	"github.com/mindforge/backend/internal/contentpipeline/bundle"
)

const (
	bundlesDir   = "../../../../content/bundles"
	baselineJSON = "../../../../content/baseline-ids.json"
)

func courseNames(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(bundlesDir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	want, err := baseline.CourseCount(baselineJSON)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != want {
		t.Fatalf("expected %d bundles (baseline-ids.json), found %d", want, len(names))
	}
	return names
}

func readTree(t *testing.T, name string) bundle.Tree {
	t.Helper()
	tree, err := bundle.ReadDir(filepath.Join(bundlesDir, name))
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

// Every committed bundle must be in canonical form: reading it into the
// canonical model and writing it back reproduces the same files, so a
// hand-edited bundle that the tooling would rewrite differently is caught.
func TestBundlesAreCanonicalAndLossless(t *testing.T) {
	for _, name := range courseNames(t) {
		t.Run(name, func(t *testing.T) {
			tree := readTree(t, name)
			c, err := bundle.ToCanonical(tree)
			if err != nil {
				t.Fatal(err)
			}
			again, err := bundle.FromCanonical(c)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(tree, again) {
				t.Fatal("bundle differs from its canonical rewrite")
			}
			got, err := bundle.ToCanonical(again)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range bundle.Diff(c, got) {
				t.Error(d)
			}
		})
	}
}

func TestI18nRoundTrip(t *testing.T) {
	const key = "hi-Latn/engineering-playbook/api-auth/jwt-lesson.md"
	tree := readTree(t, "engineering-playbook")
	if len(tree["i18n/"+key]) == 0 {
		t.Fatalf("translation %s missing from the bundle", key)
	}
	c, err := bundle.ToCanonical(tree)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.I18n[key]) == 0 {
		t.Fatalf("translation not read as %s: %v", key, c.I18n)
	}
	again, err := bundle.FromCanonical(c)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(tree["i18n/"+key], again["i18n/"+key]) {
		t.Fatal("translation bytes changed on rewrite")
	}
}
