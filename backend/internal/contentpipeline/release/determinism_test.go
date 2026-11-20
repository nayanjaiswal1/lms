package release_test

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/release"
)

func tree(t *testing.T, name string) bundle.Tree {
	t.Helper()
	tr, err := bundle.ReadDir(filepath.Join("../../../../content/bundles", name))
	if err != nil {
		t.Fatal(err)
	}
	return tr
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
