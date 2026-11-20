package db

import (
	"testing"
)

// TestSeedRankOrdering locks in the load order SeedDev depends on: base seed
// first, then the generated lab-block library, then anything else (which may
// reference IDs the generated files created).
func TestSeedRankOrdering(t *testing.T) {
	names := []string{
		"path_icons.sql",
		"lab-blocks.generated.sql",
		"dev_seed.sql",
	}
	sortSeedFiles(names)

	want := []string{
		"dev_seed.sql",
		"lab-blocks.generated.sql",
		"path_icons.sql",
	}
	for i, name := range want {
		if names[i] != name {
			t.Fatalf("position %d: got %q, want %q (full order: %v)", i, names[i], name, names)
		}
	}
}

// TestSeedFixturesEmbedded is a smoke check that every fixture file this
// package expects to auto-load actually matches one of the go:embed patterns
// — the exact class of bug this file was rewritten to make impossible.
func TestSeedFixturesEmbedded(t *testing.T) {
	required := []string{
		"fixtures/dev_seed.sql",
	}
	for _, name := range required {
		if _, err := devSeedFS.ReadFile(name); err != nil {
			t.Fatalf("required fixture %q not embedded: %v", name, err)
		}
	}
}
