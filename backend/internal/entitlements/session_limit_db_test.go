package entitlements

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestSetSessionLimitOverride(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(NewRepo(pool), "")

	var id string
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (email, name) VALUES ($1, 'sl') RETURNING id`, "sl@"+testdomain.Domain,
	).Scan(&id); err != nil {
		t.Fatal(err)
	}
	audits := func() (n int) {
		if err := pool.QueryRow(ctx,
			`SELECT count(*) FROM platform_audit_logs WHERE target_user_id = $1`, id,
		).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	zero, five := 0, 5
	if err := svc.SetSessionLimitOverride(ctx, id, &zero, id); !errors.Is(err, ErrInvalidLimit) {
		t.Fatalf("zero: err = %v, want ErrInvalidLimit", err)
	}
	// set, repeat (no-op), clear: two real changes, two audit rows.
	for _, limit := range []*int{&five, &five, nil} {
		if err := svc.SetSessionLimitOverride(ctx, id, limit, id); err != nil {
			t.Fatal(err)
		}
	}
	if got := audits(); got != 2 {
		t.Fatalf("audit rows = %d, want 2", got)
	}
}
