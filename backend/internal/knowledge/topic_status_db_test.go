package knowledge

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/testdb"
)

func topicStatus(t *testing.T, pool *pgxpool.Pool, user string) string {
	t.Helper()
	var s string
	err := pool.QueryRow(context.Background(),
		`SELECT status FROM user_topics WHERE user_id = $1 AND topic_key = $2`, user, testConcept).Scan(&s)
	if errors.Is(err, pgx.ErrNoRows) {
		return ""
	}
	if err != nil {
		t.Fatalf("topic status: %v", err)
	}
	return s
}

func TestRecord_SetsTopicStatusFromPoints(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(pool)
	u, other := seedUser(t, pool, "topic-status"), seedUser(t, pool, "topic-status-other")

	if _, err := svc.Record(ctx, rec(u, "Goroutine leaks", OutcomeMiss, 1, 0, "ts1")); err != nil {
		t.Fatalf("record miss: %v", err)
	}
	if got := topicStatus(t, pool, u); got != "gap" {
		t.Fatalf("a gap point makes the topic gap, got %q", got)
	}
	if got := topicStatus(t, pool, other); got != "" {
		t.Fatalf("another user's topic must stay untouched, got %q", got)
	}

	if _, err := svc.Record(ctx, rec(u, "Goroutine leaks", OutcomeTaught, 2, 3, "ts2")); err != nil {
		t.Fatalf("record taught: %v", err)
	}
	if got := topicStatus(t, pool, u); got != "known" {
		t.Fatalf("every point done makes the topic known, got %q", got)
	}
	var solved bool
	if err := pool.QueryRow(ctx, `SELECT solved_at IS NOT NULL FROM user_topics WHERE user_id = $1 AND topic_key = $2`, u, testConcept).Scan(&solved); err != nil || !solved {
		t.Fatalf("a done topic needs solved_at: %v, %v", solved, err)
	}

	if _, err := svc.Record(ctx, rec(u, "Channel direction", OutcomeHit, 1, 4, "ts3")); err != nil {
		t.Fatalf("record new point: %v", err)
	}
	if got := topicStatus(t, pool, u); got != "known" {
		t.Fatalf("a learning point must not undo a done topic, got %q", got)
	}
}
