package bundle_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/generator"
)

const coursesDir = "../../../../content/courses"

func loadCourse(t *testing.T, dir string) bundle.Course {
	t.Helper()
	docs, err := generator.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	meta, err := canonical.LoadCourseMeta(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range docs {
		d.Path = "" // source path is not part of the bundle
	}
	return bundle.Course{Meta: meta, Docs: docs}
}

func byKey(c bundle.Course) map[string]*canonical.Document {
	m := map[string]*canonical.Document{}
	for _, d := range c.Docs {
		switch d.Kind {
		case canonical.KindLesson:
			m[d.Lesson.IDKey] = d
		case canonical.KindQuiz:
			m[d.Quiz.IDKey] = d
		default:
			m[d.Lab.IDKey] = d
		}
	}
	return m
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
	if len(dirs) != 11 {
		t.Fatalf("expected 11 courses, found %d", len(dirs))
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
			if !reflect.DeepEqual(want.Meta, got.Meta) {
				t.Fatalf("meta differs:\nwant %+v\ngot  %+v", want.Meta, got.Meta)
			}
			w, g := byKey(want), byKey(got)
			if len(w) != len(want.Docs) || len(g) != len(w) {
				t.Fatalf("doc count: want %d got %d", len(w), len(g))
			}
			for k, wd := range w {
				if !reflect.DeepEqual(wd, g[k]) {
					t.Errorf("%s differs after round trip", k)
				}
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
