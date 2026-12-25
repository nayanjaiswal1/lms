package srs

import (
	"context"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestSM2(t *testing.T) {
	cases := []struct {
		name                 string
		interval, reps       int
		ease                 float64
		quality              int
		wantInterval, wantRe int
		wantEase             float64
	}{
		{"again resets and penalises", 10, 3, 2.5, 0, 1, 0, 2.35},
		{"hard resets, ease floored", 10, 3, 1.35, 1, 1, 0, 1.3},
		{"good, first review", 1, 0, 2.5, 2, 1, 1, 2.5},
		{"good, second review", 1, 1, 2.5, 2, 6, 2, 2.5},
		{"good, later review", 6, 2, 2.5, 2, 15, 3, 2.5},
		{"easy boosts ease", 6, 2, 2.5, 3, 15, 3, 2.6},
		{"quality below range is again", 10, 3, 2.5, -5, 1, 0, 2.35},
		{"quality above range is easy", 6, 2, 2.5, 99, 15, 3, 2.6},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			interval, reps, ease := SM2(c.interval, c.reps, c.ease, c.quality)
			if interval != c.wantInterval || reps != c.wantRe || ease != c.wantEase {
				t.Fatalf("got (%d, %d, %v), want (%d, %d, %v)", interval, reps, ease, c.wantInterval, c.wantRe, c.wantEase)
			}
		})
	}
}

func TestSM2StaysInBounds(t *testing.T) {
	for quality := 0; quality <= 3; quality++ {
		interval, reps, ease := 1, 0, 2.5
		for range 200 {
			interval, reps, ease = SM2(interval, reps, ease, quality)
			if interval < 1 || interval > maxIntervalDays || ease < 1.3 {
				t.Fatalf("quality %d drifted to interval %d, ease %v", quality, interval, ease)
			}
		}
	}
}

func TestReviewCardIsDueOnTheLearnersOwnDate(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	for _, zone := range []string{"Pacific/Kiritimati", "Pacific/Pago_Pago"} {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		var userID, cardID string
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1 || '@`+testdomain.Domain+`', 'L') RETURNING id`, zone[8:]).Scan(&userID); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO user_profiles (user_id, timezone) VALUES ($1, $2)
			ON CONFLICT (user_id) DO UPDATE SET timezone = EXCLUDED.timezone`, userID, zone); err != nil {
			t.Fatal(err)
		}
		if err := pool.QueryRow(ctx, `INSERT INTO srs_items (user_id, front, back, source_type, due_at) VALUES ($1, 'Q', 'A', 'manual', CURRENT_DATE) RETURNING id`, userID).Scan(&cardID); err != nil {
			t.Fatal(err)
		}
		before := time.Now().In(loc)
		res, err := ReviewCard(ctx, repo, userID, cardID, 2, Attempt{})
		if err != nil {
			t.Fatal(err)
		}
		after := time.Now().In(loc)
		if res.NextDue != before.AddDate(0, 0, 1).Format(time.DateOnly) && res.NextDue != after.AddDate(0, 0, 1).Format(time.DateOnly) {
			t.Errorf("%s: next due %s, want the day after %s", zone, res.NextDue, before.Format(time.DateOnly))
		}
	}
}
