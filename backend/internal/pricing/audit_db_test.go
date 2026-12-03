package pricing

import (
	"context"
	"slices"
	"testing"

	"github.com/mindforge/backend/internal/platformaudit/auditassert"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestUpdateIsAudited(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)

	var admin string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'pr') RETURNING id`, "pr@"+testdomain.Domain).Scan(&admin); err != nil {
		t.Fatal(err)
	}
	tiers, err := repo.ListAll(ctx)
	if err != nil || len(tiers) == 0 {
		t.Fatalf("list: %v (%d tiers)", err, len(tiers))
	}
	edited := tiers[0]
	edited.Price = "₹1"
	if _, err := repo.Update(ctx, edited.ID, edited, admin); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Update(ctx, "no-such-tier", edited, admin); err != ErrNotFound {
		t.Fatalf("unknown tier: %v", err)
	}
	want := []string{"pricing_tier.updated pricing_tier:" + edited.ID}
	if got := auditassert.Rows(t, pool, admin); !slices.Equal(got, want) {
		t.Fatalf("audit = %v, want %v", got, want)
	}
}
