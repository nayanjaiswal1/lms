package rewards

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/redis/go-redis/v9"
)

// testRedis connects to TEST_REDIS_URL (falling back to the local dev
// instance) — GetUserRank always calls into rdb first, so a real client is
// needed even for the pure-DB-fallback assertions here.
func testRedis(t *testing.T) *redis.Client {
	t.Helper()
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		url = "redis://localhost:6379/0"
	}
	opts, err := redis.ParseURL(url)
	if err != nil {
		t.Fatalf("parse redis url: %v", err)
	}
	rdb := redis.NewClient(opts)
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		t.Skipf("redis not reachable at %s: %v", url, err)
	}
	t.Cleanup(func() { rdb.Close() })
	return rdb
}

// groupLBFixture seeds Class 10 -> Section A / Section B, one student per
// section (userA 150 XP, userB 200 XP), a student of Class 10 itself
// (userC 40 XP), and a mentor of Section A (never counted).
type groupLBFixture struct {
	classID, sectionAID, sectionBID string
	userAID, userBID, userCID       string
	mentorID                        string
}

func seedGroupLBFixture(t *testing.T, pool *pgxpool.Pool) groupLBFixture {
	t.Helper()
	ctx := context.Background()
	suffix := time.Now().UnixNano()

	var orgID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO organizations (name, slug) VALUES ($1, $2) RETURNING id`,
		fmt.Sprintf("Rewards Group Test Org %d", suffix), fmt.Sprintf("rg%d", suffix%1_000_000_000_000),
	).Scan(&orgID); err != nil {
		t.Fatalf("create org: %v", err)
	}

	seedUser := func(label string, xp int) string {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`,
			fmt.Sprintf("rewards-group-%s-%d@"+testdomain.Domain, label, suffix), "Rewards Group Test User",
		).Scan(&id); err != nil {
			t.Fatalf("create user %s: %v", label, err)
		}
		if xp > 0 {
			if _, err := pool.Exec(ctx, `INSERT INTO user_stats (user_id, total_xp) VALUES ($1, $2)`, id, xp); err != nil {
				t.Fatalf("seed user_stats %s: %v", label, err)
			}
		}
		return id
	}
	creator := seedUser("creator", 0)
	userA := seedUser("a", 150)
	userB := seedUser("b", 200)
	userC := seedUser("c", 40)
	mentor := seedUser("mentor", 9999)

	seedGroup := func(name string, parentID *string) string {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO groups (org_id, parent_id, name, slug, created_by)
			 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
			orgID, parentID, name, fmt.Sprintf("%s-%d", name, suffix), creator,
		).Scan(&id); err != nil {
			t.Fatalf("create group %s: %v", name, err)
		}
		return id
	}
	classID := seedGroup("class-10", nil)
	sectionAID := seedGroup("section-a", &classID)
	sectionBID := seedGroup("section-b", &classID)

	for _, m := range []struct{ group, user, role string }{
		{sectionAID, userA, "student"},
		{sectionBID, userB, "student"},
		{classID, userC, "student"},
		{sectionAID, mentor, "mentor"},
	} {
		if _, err := pool.Exec(ctx, `INSERT INTO group_members (group_id, user_id, role) VALUES ($1, $2, $3)`, m.group, m.user, m.role); err != nil {
			t.Fatalf("add %s %s: %v", m.role, m.user, err)
		}
	}

	return groupLBFixture{
		classID: classID, sectionAID: sectionAID, sectionBID: sectionBID,
		userAID: userA, userBID: userB, userCID: userC, mentorID: mentor,
	}
}

// TestGroupLeaderboard_SubtreeMemberTotal verifies the "group" scope sums the
// student members of the whole subtree: the Class board includes both
// sections' students and its own, a Section board only its own, and mentors
// never appear.
func TestGroupLeaderboard_SubtreeMemberTotal(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool, nil)
	fx := seedGroupLBFixture(t, pool)
	ctx := context.Background()

	classEntries, err := repo.leaderboardFromDB(ctx, "leaderboard:group:"+fx.classID, 20, 0)
	if err != nil {
		t.Fatalf("class leaderboard: %v", err)
	}
	xpByUser := map[string]int{}
	for _, e := range classEntries {
		xpByUser[e.UserID] = e.TotalXP
	}
	want := map[string]int{fx.userAID: 150, fx.userBID: 200, fx.userCID: 40}
	if len(xpByUser) != len(want) {
		t.Fatalf("class board must hold exactly the 3 students, got %v", classEntries)
	}
	for u, xp := range want {
		if xpByUser[u] != xp {
			t.Fatalf("user %s: want %d XP at class scope, got %d (entries=%v)", u, xp, xpByUser[u], classEntries)
		}
	}
	if classEntries[0].UserID != fx.userBID || classEntries[0].Rank != 1 {
		t.Fatalf("highest XP must rank first, got %v", classEntries)
	}

	sectionAEntries, err := repo.leaderboardFromDB(ctx, "leaderboard:group:"+fx.sectionAID, 20, 0)
	if err != nil {
		t.Fatalf("section A leaderboard: %v", err)
	}
	if len(sectionAEntries) != 1 || sectionAEntries[0].UserID != fx.userAID || sectionAEntries[0].TotalXP != 150 {
		t.Fatalf("expected only userA=150 at section A scope, got %v", sectionAEntries)
	}
}

// TestGroupUserRank_ComputesFromDBWhenRedisCold verifies GetUserRank falls
// back to a live Postgres computation for "group" scope, since no XP-award
// path ZIncrBy's a group's Redis key.
func TestGroupUserRank_ComputesFromDBWhenRedisCold(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool, testRedis(t))
	fx := seedGroupLBFixture(t, pool)
	ctx := context.Background()

	for _, c := range []struct {
		user string
		rank int64
		xp   float64
	}{
		{fx.userBID, 0, 200},
		{fx.userAID, 1, 150},
		{fx.userCID, 2, 40},
	} {
		rank, xp, err := repo.GetUserRank(ctx, "leaderboard:group:"+fx.classID, c.user)
		if err != nil {
			t.Fatalf("get user rank: %v", err)
		}
		if rank != c.rank || xp != c.xp {
			t.Fatalf("user %s: want rank=%d xp=%v, got rank=%d xp=%v", c.user, c.rank, c.xp, rank, xp)
		}
	}

	if rank, _, err := repo.GetUserRank(ctx, "leaderboard:group:"+fx.classID, fx.mentorID); err != nil || rank != -1 {
		t.Fatalf("mentor must be unranked: rank=%d err=%v", rank, err)
	}
}
