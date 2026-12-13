package rewards

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestAddXPOnceAwardsAModuleOnlyOnce(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('once@example.test', 'O') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("user: %v", err)
	}
	repo := &Repo{pool: pool}
	moduleID := "6f1c1f8e-2f6a-4a51-9a0f-7b0d1c2e3f40"
	req := AwardXPRequest{UserID: userID, Reason: "module_completed", RefID: &moduleID, XP: 100, Once: true}

	total, _, err := repo.AddXPAndGetTotal(ctx, req)
	if err != nil || total != 100 {
		t.Fatalf("first award: total=%d err=%v, want 100", total, err)
	}
	if _, _, err := repo.AddXPAndGetTotal(ctx, req); !errors.Is(err, ErrAlreadyAwarded) {
		t.Fatalf("second award: err=%v, want ErrAlreadyAwarded", err)
	}
	req.Once = false
	if total, _, err := repo.AddXPAndGetTotal(ctx, req); err != nil || total != 200 {
		t.Fatalf("repeatable award: total=%d err=%v, want 200", total, err)
	}
	req.Once, req.RefID = true, nil
	if _, _, err := repo.AddXPAndGetTotal(ctx, req); !errors.Is(err, ErrOnceNeedsRef) {
		t.Fatalf("once without ref: err=%v, want ErrOnceNeedsRef", err)
	}
}
