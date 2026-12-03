package labauthor

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/mindforge/backend/internal/platformaudit/auditassert"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// Yanking a block version is audited once; a repeat yank is refused and not audited.
func TestYankVersionIsAudited(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)

	var admin, version string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name, platform_role) VALUES ($1, 'ly', 'super_admin') RETURNING id`, "ly@"+testdomain.Domain).Scan(&admin); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		WITH b AS (INSERT INTO lab_blocks (id, block_key, kind, stack) VALUES (gen_random_uuid(), 'yank-audit', 'k', 's') RETURNING id)
		INSERT INTO lab_block_versions (block_id, version, content_hash, manifest) SELECT id, '1', 'h', '{}' FROM b RETURNING id`,
	).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.YankVersion(ctx, version, "bad", admin); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.YankVersion(ctx, version, "bad", admin); !errors.Is(err, ErrAlreadyYanked) {
		t.Fatalf("repeat yank: %v", err)
	}
	want := []string{"lab_block_version.yanked lab_block_version:" + version}
	if got := auditassert.Rows(t, pool, admin); !slices.Equal(got, want) {
		t.Fatalf("audit = %v, want %v", got, want)
	}
}
