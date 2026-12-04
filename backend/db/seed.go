package db

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"path"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed fixtures/dev_seed.sql fixtures/path_icons.sql fixtures/leetcode-150-roadmap.sql fixtures/*.generated.sql
var devSeedFS embed.FS

func seedRank(name string) int {
	switch {
	case name == "dev_seed.sql":
		return 0
	case strings.HasSuffix(name, ".generated.sql"):

		return 1
	default:

		return 2
	}
}

func sortSeedFiles(names []string) {
	sort.SliceStable(names, func(i, j int) bool {
		ri, rj := seedRank(names[i]), seedRank(names[j])
		if ri != rj {
			return ri < rj
		}
		return names[i] < names[j]
	})
}

func SeedDev(ctx context.Context, pool *pgxpool.Pool) error {
	entries, err := fs.ReadDir(devSeedFS, "fixtures")
	if err != nil {
		return fmt.Errorf("seed: read fixtures dir: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sortSeedFiles(names)

	for _, name := range names {
		file := path.Join("fixtures", name)
		sql, err := devSeedFS.ReadFile(file)
		if err != nil {
			return fmt.Errorf("seed: read %s: %w", file, err)
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("seed: apply %s: %w", file, err)
		}
		slog.Debug("seed applied", "file", file)
	}

	slog.Info("dev seed OK", "files", len(names))
	return nil
}
