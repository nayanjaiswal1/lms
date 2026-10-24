package generator

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Dev org allowed_images is all-or-nothing (labs.Service.StartSession), so a
// course lab on an image missing from dev_seed.sql fails to start with "This
// lab is not available for your organization." This pins the two together.
func TestCourseLabImagesAreInDevAllowlist(t *testing.T) {
	seed, err := os.ReadFile("../../../db/fixtures/dev_seed.sql")
	require.NoError(t, err)

	env := regexp.MustCompile(`(?m)^\s*environment:\s*["']?(mindforge/[^\s"']+)`)
	root := "../../../../content/courses"
	seen := map[string]string{}
	require.NoError(t, filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range env.FindAllSubmatch(raw, -1) {
			seen[string(m[1])] = path
		}
		return nil
	}))
	require.NotEmpty(t, seen)
	for image, path := range seen {
		require.Contains(t, string(seed), "'"+image+"'", "%s uses %s: add it to org allowed_images in db/fixtures/dev_seed.sql", path, image)
	}
}
