package rewards

import (
	"context"
	"testing"

	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/testdb"
)

func TestRebuildGlobalDropsMembersNoLongerInDB(t *testing.T) {
	pool := testdb.New(t)
	rdb := testRedis(t)
	repo := NewRepo(pool, rdb)
	ctx := context.Background()

	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('warm@example.test', 'W') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("user: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_stats (user_id, total_xp) VALUES ($1, 50)`, userID); err != nil {
		t.Fatalf("stats: %v", err)
	}
	const key = "leaderboard:global"
	if err := rdb.ZAdd(ctx, key, redis.Z{Score: 200, Member: "stale-user"}, redis.Z{Score: 200, Member: userID}).Err(); err != nil {
		t.Fatalf("seed redis: %v", err)
	}

	if err := repo.rebuildGlobal(ctx); err != nil {
		t.Fatalf("rebuild: %v", err)
	}

	got, err := rdb.ZRangeWithScores(ctx, key, 0, -1).Result()
	if err != nil {
		t.Fatalf("read board: %v", err)
	}
	if len(got) != 1 || got[0].Member != userID || got[0].Score != 50 {
		t.Fatalf("board = %+v, want only %s at 50", got, userID)
	}
}
