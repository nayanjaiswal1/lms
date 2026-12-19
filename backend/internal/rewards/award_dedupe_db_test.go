package rewards

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestAwardXPDedupeKeyAwardsOnce(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('dedupe@example.test', 'D') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("user: %v", err)
	}
	var pathID string
	if err := pool.QueryRow(ctx, `INSERT INTO paths (name, slug, is_system, created_by) VALUES ('Sheet', 'sheet-dedupe', false, $1) RETURNING id`, userID).Scan(&pathID); err != nil {
		t.Fatalf("path: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_paths (user_id, path_id, role) VALUES ($1, $2, 'owner')`, userID, pathID); err != nil {
		t.Fatalf("follow: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO path_items (path_id, title, topic_key, group_path) VALUES ($1, 'Two sum', 'two-sum', '{Arrays}')`, pathID); err != nil {
		t.Fatalf("item: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_topics (user_id, topic_key, status, solved_at) VALUES ($1, 'two-sum', 'known', now())`, userID); err != nil {
		t.Fatalf("progress: %v", err)
	}
	svc := NewService(NewRepo(pool, testRedis(t)))
	req := AwardXPRequest{UserID: userID, Reason: "problem_solved", XP: XPProblemSolved, DedupeKey: "path:two-sum"}

	first := svc.AwardXP(ctx, req)
	second := svc.AwardXP(ctx, req)

	if first.Repeat || !second.Repeat {
		t.Fatalf("Repeat: first=%v second=%v, want false then true", first.Repeat, second.Repeat)
	}
	if first.XPGained != XPProblemSolved || second.XPGained != 0 || len(second.NewAchievements) != 0 {
		t.Fatalf("first=%+v second=%+v, want one award", first, second)
	}
	if len(first.NewAchievements) != 1 || first.NewAchievements[0].Definition.Slug != "first_problem" {
		t.Fatalf("first achievements = %+v, want first_problem", first.NewAchievements)
	}
	var events, totalXP, badges int
	if err := pool.QueryRow(ctx, `
		SELECT (SELECT COUNT(*) FROM xp_events WHERE user_id = $1),
		       (SELECT total_xp FROM user_stats WHERE user_id = $1),
		       (SELECT COUNT(*) FROM user_achievements WHERE user_id = $1)`, userID,
	).Scan(&events, &totalXP, &badges); err != nil {
		t.Fatalf("read back: %v", err)
	}
	if events != 1 || totalXP != XPProblemSolved || badges != 1 {
		t.Fatalf("events=%d total_xp=%d badges=%d, want 1/%d/1", events, totalXP, badges, XPProblemSolved)
	}
}
