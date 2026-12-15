package features

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/redis/go-redis/v9"

	ent "github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/nayanjaiswal1/kit/pagination"
)

func TestFeatureGroupPreview(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)

	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	svc := NewService(repo, ent.NewService(ent.NewRepo(pool), ""), rdb)

	var orgID string
	if err := pool.QueryRow(ctx, `INSERT INTO organizations (slug, name) VALUES ('feat-grp', 'G') RETURNING id`).Scan(&orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}
	user := func(name string) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO users (email, name, email_verified) VALUES ($1, $2, true) RETURNING id`, name+"@"+testdomain.Domain, name,
		).Scan(&id); err != nil {
			t.Fatalf("seed user: %v", err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'learner')`, orgID, id); err != nil {
			t.Fatalf("seed member: %v", err)
		}
		return id
	}
	member, outsider := user("grp-in"), user("grp-out")

	check := func(step, userID, key string, want bool) {
		t.Helper()
		cfg, err := svc.Resolve(ctx, userID, orgID)
		if err != nil {
			t.Fatalf("%s: resolve: %v", step, err)
		}
		if got := slices.Contains(cfg.Entitlements, key); got != want {
			t.Fatalf("%s: resolve %s = %v, want %v", step, key, got, want)
		}
		got, err := repo.UserHasFeature(ctx, userID, key)
		if err != nil || got != want {
			t.Fatalf("%s: UserHasFeature %s = %v (%v), want %v", step, key, got, err, want)
		}
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	must(svc.AddGroupMember(ctx, member, "dev", "GRP-IN@"+testdomain.Domain))

	groups, _, err := svc.ListGroups(ctx)
	must(err)
	if len(groups) != 1 || groups[0].MemberCount != 1 || !slices.Equal(groups[0].Features, []string{"captures", "practice_ai"}) {
		t.Fatalf("groups = %+v", groups)
	}
	page, err := svc.ListGroupMembers(ctx, "dev", pagination.Params{Limit: 10})
	must(err)
	if len(page.Items) != 1 || page.Items[0].UserID != member {
		t.Fatalf("members = %+v", page.Items)
	}
	check("seeded preview, member", member, "captures", true)
	check("seeded preview, outsider", outsider, "captures", false)

	must(svc.SetGroupFeature(ctx, member, "dev", "wiki", true))
	check("default-off in preview, member", member, "wiki", true)
	check("default-off in preview, outsider", outsider, "wiki", false)

	must(svc.SetOrgFeatureFlag(ctx, orgID, "captures", false, member))
	check("org off beats preview", member, "captures", false)
	must(svc.SetOrgFeatureFlag(ctx, orgID, "captures", true, member))
	check("org on does not open preview", outsider, "captures", false)

	must(svc.SetGroupFeature(ctx, member, "dev", "captures", false))
	check("released", outsider, "captures", true)

	must(svc.SetGroupRollout(ctx, member, "dev", "practice_ai", 100))
	check("100% rollout opens preview", outsider, "practice_ai", true)
	must(svc.SetGroupRollout(ctx, member, "dev", "practice_ai", 0))
	check("0% rollout keeps outsider out", outsider, "practice_ai", false)
	check("0% rollout keeps member in", member, "practice_ai", true)
	if err := svc.SetGroupRollout(ctx, member, "dev", "practice_ai", 101); !errors.Is(err, ErrInvalidRollout) {
		t.Fatalf("101%% = %v, want ErrInvalidRollout", err)
	}
	if err := svc.SetGroupRollout(ctx, member, "dev", "captures", 50); !errors.Is(err, ErrNotInGroup) {
		t.Fatalf("unassigned rollout = %v, want ErrNotInGroup", err)
	}
	var inHalf, stable int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FILTER (WHERE feature_rollout_bucket(u, 'wiki') < 50),
		        count(*) FILTER (WHERE feature_rollout_bucket(u, 'wiki') = feature_rollout_bucket(u, 'wiki')
		                           AND feature_rollout_bucket(u, 'wiki') BETWEEN 0 AND 99)
		   FROM (SELECT gen_random_uuid() AS u FROM generate_series(1, 2000)) s`,
	).Scan(&inHalf, &stable); err != nil {
		t.Fatalf("bucket spread: %v", err)
	}
	if stable != 2000 || inHalf < 850 || inHalf > 1150 {
		t.Fatalf("buckets: %d stable in range, %d of 2000 under 50", stable, inHalf)
	}

	if err := svc.SetGroupFeature(ctx, member, "dev", "path_tracker", true); !errors.Is(err, ErrUnknownFeatureKey) {
		t.Fatalf("unenforced key = %v, want ErrUnknownFeatureKey", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE users SET email_verified = false WHERE id = $1`, outsider); err != nil {
		t.Fatal(err)
	}
	if err := svc.AddGroupMember(ctx, member, "dev", "grp-out@"+testdomain.Domain); !errors.Is(err, ErrEmailUnverified) {
		t.Fatalf("unverified add = %v, want ErrEmailUnverified", err)
	}
}
