// Package ciinputs_test guards the lists CI uses to decide what to run again.
package ciinputs_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const repoRoot = "../../.."

// A backend test that reads a file outside backend/ must make CI run the backend tests when that file changes.
func TestBackendTestInputsCoverOutsideReads(t *testing.T) {
	root, err := filepath.Abs(repoRoot)
	require.NoError(t, err)
	raw, err := os.ReadFile(filepath.Join(root, "scripts", "backend-test-inputs.re"))
	require.NoError(t, err)
	covered := regexp.MustCompile(strings.TrimSpace(string(raw)))
	relative := regexp.MustCompile(`"((?:\.\./)+[A-Za-z0-9_./-]+)"`)

	outside := 0
	require.NoError(t, filepath.WalkDir(filepath.Join(root, "backend"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range relative.FindAllStringSubmatch(string(src), -1) {
			target := filepath.Join(filepath.Dir(path), m[1])
			rel, err := filepath.Rel(root, target)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			info, statErr := os.Stat(target)
			// strings that name nothing (path-traversal cases) and files inside backend/ need no entry
			if statErr != nil || rel == "." || rel == "backend" || strings.HasPrefix(rel, "..") || strings.HasPrefix(rel, "backend/") {
				continue
			}
			if info.IsDir() {
				rel += "/x"
			}
			outside++
			require.Truef(t, covered.MatchString(rel), "%s reads %s, which scripts/backend-test-inputs.re does not cover", path, rel)
		}
		return nil
	}))
	require.NotZero(t, outside, "the scan found nothing: it no longer works")
}

// The checker id must move with everything that can change a lab verdict, and not with the cache migration.
func TestCheckerIDSources(t *testing.T) {
	out, err := exec.Command("bash", filepath.Join(repoRoot, "scripts", "checker-id.sh"), "--list").Output()
	require.NoError(t, err)
	files := strings.Fields(string(out))
	for _, want := range []string{
		"go.mod", "go.sum", "cmd/coursegen/blocks.go", "cmd/coursegen/blocks_verify.go",
		"internal/contentpipeline/verify/verify.go", "internal/labbuild/local.go", "internal/labs/container.go",
	} {
		require.Contains(t, files, want)
	}
	require.NotContains(t, files, "cmd/mf/migrate.go")
}
