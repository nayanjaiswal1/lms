package ppp

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/geo"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestQuoteCourse(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)

	var orgID, userID, courseID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('ppp-org', 'P') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, 'U') RETURNING id`, "ppp@"+testdomain.Domain).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO courses (org_id, creator_id, title, slug, price_cents, is_free, status) VALUES ($1, $2, 'Course', 'ppp-c', 1000, false, 'published') RETURNING id`,
		orgID, userID).Scan(&courseID); err != nil {
		t.Fatal(err)
	}
	in := func(country string) context.Context { return geo.WithCountry(ctx, country) }
	quote := func(c context.Context) Quote {
		t.Helper()
		q, err := svc.QuoteCourse(c, orgID, courseID, 1000)
		if err != nil {
			t.Fatalf("quote: %v", err)
		}
		return q
	}

	if q := quote(in("IN")); q.Percent != 0 || q.AmountCents != 1000 {
		t.Fatalf("org has not turned regional pricing on: %+v", q)
	}
	defer func() {
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE org_id = $1 AND action = 'regional_pricing.update' AND actor_user_id = $2`, orgID, userID).Scan(&n); err != nil || n != 1 {
			t.Errorf("settings save must write exactly one audit row, got %d (err %v)", n, err)
		}
	}()
	if _, err := svc.SaveSettings(ctx, orgID, userID, Settings{Enabled: true, MinDiscountPct: 10, MaxDiscountPct: 70, Overrides: map[string]float64{"BR": 0.8}}); err != nil {
		t.Fatalf("save: %v", err)
	}
	for _, tc := range []struct {
		country string
		pct     int
		amount  int
	}{{"IN", 70, 300}, {"ET", 70, 300}, {"US", 0, 1000}, {"", 0, 1000}, {"BR", 20, 800}, {"FI", 0, 1000}} {
		if q := quote(in(tc.country)); q.Percent != tc.pct || q.AmountCents != tc.amount {
			t.Errorf("country %q: got %+v, want %d%% / %d", tc.country, q, tc.pct, tc.amount)
		}
	}

	if _, err := pool.Exec(ctx, `UPDATE courses SET ppp_enabled = false WHERE id = $1`, courseID); err != nil {
		t.Fatal(err)
	}
	if q := quote(in("IN")); q.Percent != 0 {
		t.Fatalf("course opted out: %+v", q)
	}
	if q, err := svc.QuoteCourse(in("IN"), "00000000-0000-0000-0000-000000000000", courseID, 1000); err != nil || q.Percent != 0 {
		t.Fatalf("other org must get no discount: %+v err=%v", q, err)
	}
}
