package db

import (
	"testing"
)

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
