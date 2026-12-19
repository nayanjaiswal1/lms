package paths

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/srs"
)

type ExternalSolve struct {
	TopicTag string
	SolvedAt *time.Time
}

const importRevisionWindow = 7 * 24 * time.Hour

func MarkSolved(ctx context.Context, tx pgx.Tx, userID string, solves []ExternalSolve, now time.Time) (int, error) {
	seen := make(map[string]bool, len(solves))
	var tags []string
	var solvedAt, due []*time.Time
	var noRevision []bool
	for _, s := range solves {
		if seen[s.TopicTag] {
			continue
		}
		seen[s.TopicTag] = true
		at, d, off := now, (*time.Time)(nil), true
		if s.SolvedAt != nil && !s.SolvedAt.After(now) && now.Sub(*s.SolvedAt) <= importRevisionWindow {
			at, off = *s.SolvedAt, false
			d = NextDue(at, DefaultRevisionIntervals(), 0)
		}
		tags = append(tags, s.TopicTag)
		solvedAt = append(solvedAt, &at)
		due = append(due, d)
		noRevision = append(noRevision, off)
	}
	if len(tags) == 0 {
		return 0, nil
	}
	rows, err := tx.Query(ctx,
		`INSERT INTO user_topics (user_id, topic_key, status, solved_at, no_revision)
		 SELECT $1, t.tag, 'known', t.solved_at, t.no_revision
		   FROM unnest($2::text[], $3::timestamptz[], $4::bool[]) AS t(tag, solved_at, no_revision)
		 ON CONFLICT (user_id, topic_key) DO UPDATE SET
		   status = 'known', solved_at = EXCLUDED.solved_at, no_revision = EXCLUDED.no_revision, updated_at = now()
		 WHERE user_topics.status IN ('new', 'learning')
		 RETURNING topic_key`,
		userID, tags, solvedAt, noRevision)
	if err != nil {
		return 0, fmt.Errorf("paths: mark solved: %w", err)
	}
	marked, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, fmt.Errorf("paths: mark solved: collect: %w", err)
	}
	dueOf := make(map[string]*time.Time, len(tags))
	for i, t := range tags {
		dueOf[t] = due[i]
	}
	markedDue := make([]*time.Time, len(marked))
	for i, t := range marked {
		markedDue[i] = dueOf[t]
	}
	if err := srs.ClearProblems(ctx, tx, userID, marked); err != nil {
		return 0, fmt.Errorf("paths: mark solved: %w", err)
	}
	if err := srs.SetProblemDues(ctx, tx, userID, marked, markedDue); err != nil {
		return 0, fmt.Errorf("paths: mark solved: %w", err)
	}
	return len(marked), nil
}
