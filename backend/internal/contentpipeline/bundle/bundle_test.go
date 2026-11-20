package bundle_test

import (
	"github.com/mindforge/backend/internal/contentpipeline/baseline"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
)

const coursesDir = "../../../../content/courses"

func loadCourse(t *testing.T, dir string) bundle.Course {
	t.Helper()
	c, err := bundle.LoadLegacy(filepath.Dir(dir), "", filepath.Base(dir))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func courseDirs(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(coursesDir)
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	want, err := baseline.CourseCount("../../../../content/baseline-ids.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) != want {
		t.Fatalf("expected %d courses (baseline-ids.json), found %d", want, len(dirs))
	}
	return dirs
}

func TestRoundTripIsLossless(t *testing.T) {
	for _, name := range courseDirs(t) {
		t.Run(name, func(t *testing.T) {
			want := loadCourse(t, filepath.Join(coursesDir, name))
			tree, err := bundle.FromCanonical(want)
			if err != nil {
				t.Fatal(err)
			}
			got, err := bundle.ToCanonical(tree)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range bundle.Diff(want, got) {
				t.Error(d)
			}
		})
	}
}

func TestOutputIsDeterministic(t *testing.T) {
	for _, name := range courseDirs(t) {
		a, err := bundle.FromCanonical(loadCourse(t, filepath.Join(coursesDir, name)))
		if err != nil {
			t.Fatal(err)
		}
		b, err := bundle.FromCanonical(loadCourse(t, filepath.Join(coursesDir, name)))
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("%s: folder output differs between runs", name)
		}
	}
}

func TestI18nRoundTrip(t *testing.T) {
	tr := filepath.Join("..", "..", "..", "..", "content", "translations")
	c, err := bundle.LoadLegacy(coursesDir, tr, "engineering-playbook")
	if err != nil {
		t.Fatal(err)
	}
	const key = "hi-Latn/engineering-playbook/api-auth/jwt-lesson.md"
	if len(c.I18n[key]) == 0 {
		t.Fatalf("legacy translation not mapped to %s: %v", key, c.I18n)
	}
	tree, err := bundle.FromCanonical(c)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := tree["i18n/"+key]; !ok {
		t.Fatal("i18n file missing from tree")
	}
	got, err := bundle.ToCanonical(tree)
	if err != nil {
		t.Fatal(err)
	}
	if d := bundle.Diff(c, got); len(d) != 0 {
		t.Fatal(d)
	}
}
