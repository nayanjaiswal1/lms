package release_test

import (
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/release"
)

const labHead = "kind: lab\nstable_key: l\ncourse: c\nsection: s\nsection_title: S\ntitle: L\n"

func TestBuildRejectsBadBundles(t *testing.T) {
	course := func(slug string) []byte { return []byte("schema_version: 1\nslug: " + slug + "\n") }
	cases := map[string]struct {
		tree bundle.Tree
		want string
	}{
		// A lab naming a recipe that is not in the bundle must error, not
		// reach the renderer with a nil RecipeSpec.
		"recipe without recipe.yaml": {bundle.Tree{
			"course.yaml":     course("c"),
			"labs/l/lab.yaml": []byte(labHead + "recipe: recipes/x.yaml\n"),
		}, "recipe"},
		"no documents": {bundle.Tree{"course.yaml": course("c")}, "no documents"},
		"course slug mismatch": {bundle.Tree{
			"course.yaml":     course("other"),
			"labs/l/lab.yaml": []byte(labHead + "lab_type: terminal\nenvironment: e\n"),
		}, "does not match"},
		"slug escapes output dir": {bundle.Tree{
			"course.yaml": course("../../evil"),
		}, "invalid slug"},
		"invalid document": {bundle.Tree{
			"course.yaml":     course("c"),
			"labs/l/lab.yaml": []byte(labHead + "lab_type: bogus\nenvironment: e\n"),
		}, "lab_type"},
	}
	for name, tc := range cases {
		_, err := release.Build(tc.tree)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want containing %q", name, err, tc.want)
		}
	}
}

func TestBuildRejectsNonCanonicalAndBadKeys(t *testing.T) {
	cases := map[string]struct {
		mutate func(bundle.Tree)
		want   string
	}{
		// A comment never reaches SQL but would change the digest.
		"non-canonical course.yaml": {func(tr bundle.Tree) { tr["course.yaml"] = append(tr["course.yaml"], "# note\n"...) }, "canonical form"},
		"i18n names no lesson": {func(tr bundle.Tree) {
			tr["i18n/hi/engineering-playbook/nope.md"] = []byte("x")
		}, "existing lesson"},
		"alias to missing key": {func(tr bundle.Tree) {
			tr["course.yaml"] = append(tr["course.yaml"], "aliases:\n  - from_key: old\n    to_key: missing\n"...)
		}, "does not exist"},
	}
	for name, tc := range cases {
		tr := tree(t, "engineering-playbook")
		tc.mutate(tr)
		if _, err := release.Build(tr); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want containing %q", name, err, tc.want)
		}
	}
}

func TestManifestEntitiesAndAliases(t *testing.T) {
	tr := tree(t, "engineering-playbook")
	tr["course.yaml"] = append(tr["course.yaml"], "aliases:\n  - from_key: engineering-playbook/api-auth/old\n    to_key: engineering-playbook/api-auth/jwt-lesson\n"...)
	b, err := release.Build(tr)
	if err != nil {
		t.Fatal(err)
	}
	m := b.Manifest
	if len(m.Aliases) != 1 || m.GeneratorVersion == "" {
		t.Fatalf("manifest missing aliases/generator_version: %+v", m)
	}
	for _, e := range m.Entities {
		if e.ID == "" {
			t.Fatalf("entity without id: %+v", e)
		}
	}
}

func TestManifestLabsAndTasks(t *testing.T) {
	b, err := release.Build(tree(t, "git"))
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]int{}
	for _, e := range b.Manifest.Entities {
		kinds[e.Kind]++
	}
	if len(b.Manifest.Labs) == 0 || kinds["lab"] != len(b.Manifest.Labs) || kinds["task"] == 0 || len(b.Manifest.UnpinnedImages) == 0 {
		t.Fatalf("labs=%d kinds=%v unpinned=%v", len(b.Manifest.Labs), kinds, b.Manifest.UnpinnedImages)
	}
}
