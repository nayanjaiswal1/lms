package rewards

import (
	"context"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
)

func TestUpdateDailyStreak(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('streak@example.test', 'S') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("user: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_stats (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, userID); err != nil {
		t.Fatalf("stats: %v", err)
	}
	repo := &Repo{pool: pool}
	today := time.Now().UTC().Truncate(24 * time.Hour)

	for _, tc := range []struct {
		name         string
		last         any
		streak, want int
	}{
		{"first ever", nil, 0, 1},
		{"already counted today", today, 4, 4},
		{"continues from yesterday", today.AddDate(0, 0, -1), 4, 5},
		{"broken streak resets", today.AddDate(0, 0, -3), 4, 1},
	} {
		if _, err := pool.Exec(ctx, `UPDATE user_stats SET last_active_date = $2::date, current_streak_days = $3 WHERE user_id = $1`, userID, tc.last, tc.streak); err != nil {
			t.Fatalf("%s: seed: %v", tc.name, err)
		}
		if got, err := repo.UpdateDailyStreak(ctx, userID); err != nil || got != tc.want {
			t.Errorf("%s: streak = %d err=%v, want %d", tc.name, got, err, tc.want)
		}
	}
}
