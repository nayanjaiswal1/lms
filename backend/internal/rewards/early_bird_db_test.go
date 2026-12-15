package rewards

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestEarlyBirdCountUsesLearnerTimezone(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool, testRedis(t))
	for _, tc := range []struct {
		email, tz string
		want      int
	}{
		{"kolkata@example.test", "Asia/Kolkata", 1},
		{"newyork@example.test", "America/New_York", 0},
		{"bogus@example.test", "Not/AZone", 1},
	} {
		var userID string
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'E') RETURNING id`, tc.email).Scan(&userID); err != nil {
			t.Fatalf("user: %v", err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO user_profiles (user_id, timezone) VALUES ($1, $2)`, userID, tc.tz); err != nil {
			t.Fatalf("profile: %v", err)
		}
		if _, err := pool.Exec(ctx,
			`INSERT INTO xp_events (user_id, xp_amount, reason, created_at) VALUES ($1, 100, 'module_completed', '2026-12-15 01:30:00+00')`,
			userID); err != nil {
			t.Fatalf("xp event: %v", err)
		}
		got, err := repo.GetCountForBadgeCheck(ctx, userID, EventEarlyBird)
		if err != nil {
			t.Fatalf("%s: %v", tc.tz, err)
		}
		if got != tc.want {
			t.Errorf("%s: early lessons = %d, want %d", tc.tz, got, tc.want)
		}
	}
}
