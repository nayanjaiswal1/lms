package bundle_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
)

func TestCheckTreeRejects(t *testing.T) {
	many := bundle.Tree{}
	for i := 0; i <= bundle.MaxTreeFiles; i++ {
		many["modules/"+strconv.Itoa(i)+".md"] = nil
	}
	cases := map[string]bundle.Tree{
		"traversal":      {"../etc/passwd": []byte("x")},
		"inner dotdot":   {"modules/../../x.md": []byte("x")},
		"absolute":       {"/etc/passwd": []byte("x")},
		"backslash":      {`modules\x.md`: []byte("x")},
		"nul":            {"modules/x\x00.md": []byte("x")},
		"dot segment":    {"modules/.git/x.md": []byte("x")},
		"hidden file":    {".env": []byte("x")},
		"manifest":       {"manifest.json": []byte("{}")},
		"oversize file":  {"modules/big.md": make([]byte, bundle.MaxFileBytes+1)},
		"too many files": many,
	}
	for name, tree := range cases {
		if err := bundle.CheckTree(tree); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// Dot segments are legitimate inside lab starter files.
	if err := bundle.CheckTree(bundle.Tree{"labs/k/files/.lab/start.sh": []byte("x")}); err != nil {
		t.Errorf("starter dotfile rejected: %v", err)
	}

	for _, name := range []string{"traversal", "dot segment"} {
		if err := bundle.WriteDir(filepath.Join(t.TempDir(), "out"), cases[name]); err == nil {
			t.Errorf("WriteDir accepted %s", name)
		}
	}
}

func TestReadDirRejectsSymlinks(t *testing.T) {
	root := t.TempDir()
	secret := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(secret, []byte("s"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "course.yaml"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(root, "link.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := bundle.ReadDir(root); err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Fatalf("symlink file: %v", err)
	}
	dirLink := t.TempDir()
	if err := os.Symlink(t.TempDir(), filepath.Join(dirLink, "d")); err != nil {
		t.Fatal(err)
	}
	if _, err := bundle.ReadDir(dirLink); err == nil {
		t.Fatal("symlinked directory accepted")
	}
}

func TestToCanonicalRejectsUnknownAndInvalid(t *testing.T) {
	good := func() bundle.Tree {
		tr, err := bundle.FromCanonical(loadCourse(t, filepath.Join(coursesDir, "git")))
		if err != nil {
			t.Fatal(err)
		}
		return tr
	}
	if _, err := bundle.ToCanonical(good()); err != nil {
		t.Fatalf("baseline tree rejected: %v", err)
	}
	cases := map[string]func(bundle.Tree){
		"stray file":          func(tr bundle.Tree) { tr["notes.txt"] = []byte("x") },
		"stray module file":   func(tr bundle.Tree) { tr["modules/01-x/readme.txt"] = []byte("x") },
		"missing course.yaml": func(tr bundle.Tree) { delete(tr, "course.yaml") },
		"unknown version":     func(tr bundle.Tree) { tr["course.yaml"] = []byte("schema_version: 2\nslug: git\n") },
		"missing version":     func(tr bundle.Tree) { tr["course.yaml"] = []byte("slug: git\n") },
		"bad difficulty":      func(tr bundle.Tree) { tr["course.yaml"] = []byte("schema_version: 1\nslug: git\ndifficulty: nope\n") },
		"escaping slug":       func(tr bundle.Tree) { tr["course.yaml"] = []byte("schema_version: 1\nslug: ../evil\n") },
	}
	for name, mutate := range cases {
		tr := good()
		mutate(tr)
		if _, err := bundle.ToCanonical(tr); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	tr := good()
	tr["notes.txt"] = []byte("x")
	if _, err := bundle.ToCanonical(tr); err == nil || !strings.Contains(err.Error(), "notes.txt") {
		t.Errorf("unknown file not named in error: %v", err)
	}
}
