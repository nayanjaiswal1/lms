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
