package courses

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/geo"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestGeoRulesGateLearnersButKeepEnrollees(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	svc := NewService(repo, nil, nil, &config.Config{GeoUnknownClosed: true}, nil, nil)
	orgID, _, courseID := seedCourseFixture(t, ctx, pool)

	var learner, otherOrg string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('geo-learner@`+testdomain.Domain+`', 'L') RETURNING id`).Scan(&learner); err != nil {
		t.Fatalf("seed learner: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('geo-other', 'Other') RETURNING id`).Scan(&otherOrg); err != nil {
		t.Fatalf("seed org: %v", err)
	}

	in := func(country string) context.Context { return geo.WithCountry(ctx, country) }
	if err := svc.CheckGeo(in(""), orgID, learner, courseID); err != nil {
		t.Fatalf("course without rules: %v", err)
	}

	if err := repo.SetGeoRules(ctx, orgID, courseID, geo.Rules{Allowed: []string{"IN"}, Blocked: []string{"RU"}}); err != nil {
		t.Fatalf("SetGeoRules: %v", err)
	}
	for _, tc := range []struct {
		country string
		want    error
	}{{"IN", nil}, {"DE", geo.ErrNotAllowed}, {"", geo.ErrUnknownCountry}} {
		if err := svc.CheckGeo(in(tc.country), orgID, learner, courseID); !errors.Is(err, tc.want) || (tc.want == nil && err != nil) {
			t.Errorf("country %q: err=%v, want %v", tc.country, err, tc.want)
		}
	}

	if err := repo.SetGeoRules(ctx, orgID, courseID, geo.Rules{Blocked: []string{"RU"}}); err != nil {
		t.Fatalf("replace rules: %v", err)
	}
	got, err := repo.GetGeoRules(ctx, orgID, courseID)
	if err != nil || len(got.Allowed) != 0 || len(got.Blocked) != 1 {
		t.Fatalf("rules after replace = %+v err=%v, want only RU blocked", got, err)
	}
	if err := svc.CheckGeo(in("RU"), orgID, learner, courseID); !errors.Is(err, geo.ErrBlocked) {
		t.Fatalf("blocked country: err=%v", err)
	}

	if _, err := pool.Exec(ctx, `INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2)`, learner, courseID); err != nil {
		t.Fatalf("enroll: %v", err)
	}
	if err := svc.CheckGeo(in("RU"), orgID, learner, courseID); err != nil {
		t.Fatalf("existing enrollee must keep access: %v", err)
	}

	if _, err := repo.GetGeoRules(ctx, otherOrg, courseID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other org read rules: err=%v, want ErrNotFound", err)
	}
	if err := repo.SetGeoRules(ctx, otherOrg, courseID, geo.Rules{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other org set rules: err=%v, want ErrNotFound", err)
	}
}
