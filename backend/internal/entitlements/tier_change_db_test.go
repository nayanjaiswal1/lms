package entitlements

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestSetUsersTier_WritesAuditAtomically(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(NewRepo(pool), "")

	seed := func(name string) string {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`,
			fmt.Sprintf("%s@%s", name, testdomain.Domain), name,
		).Scan(&id); err != nil {
			t.Fatalf("seed %s: %v", name, err)
		}
		return id
	}
	admin, a, b := seed("tc-admin"), seed("tc-a"), seed("tc-b")

	count := func() (n int) {
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM account_tier_changes`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	tierOf := func(id string) (tier string) {
		if err := pool.QueryRow(ctx, `SELECT tier_id FROM users WHERE id = $1`, id).Scan(&tier); err != nil {
			t.Fatal(err)
		}
		return tier
	}

	// Single change writes exactly one audit row.
	if err := svc.SetAccountTier(ctx, "user", a, "individual_plus", "promo", admin); err != nil {
		t.Fatal(err)
	}
	if tierOf(a) != "individual_plus" || count() != 1 {
		t.Fatalf("tier=%s audit=%d, want individual_plus / 1", tierOf(a), count())
	}

	// No-op writes nothing.
	if err := svc.SetAccountTier(ctx, "user", a, "individual_plus", "", admin); err != nil || count() != 1 {
		t.Fatalf("no-op: err=%v audit=%d, want nil / 1", err, count())
	}

	// Bulk with an unknown id changes nothing.
	unknown := "00000000-0000-0000-0000-00000000dead"
	if _, err := svc.SetUsersTier(ctx, []string{b, unknown}, "individual_pro", "", admin); !errors.Is(err, ErrUnknownAccount) {
		t.Fatalf("err=%v, want ErrUnknownAccount", err)
	}
	if tierOf(b) != "individual_free" || count() != 1 {
		t.Fatalf("partial write: tier=%s audit=%d", tierOf(b), count())
	}

	// Bulk dedupes and skips accounts already on the tier.
	n, err := svc.SetUsersTier(ctx, []string{a, b, b}, "individual_plus", "", admin)
	if err != nil || n != 1 || count() != 2 {
		t.Fatalf("bulk: n=%d err=%v audit=%d, want 1 / nil / 2", n, err, count())
	}

	// An org tier is rejected for a user.
	if err := svc.SetAccountTier(ctx, "user", a, "org_starter", "", admin); !errors.Is(err, ErrInvalidTier) {
		t.Fatalf("err=%v, want ErrInvalidTier", err)
	}
}
