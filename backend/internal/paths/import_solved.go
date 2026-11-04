package paths

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/srs"
)

// ExternalSolve is a problem solved outside MindForge (a LeetCode import): its topic_tag (the
// LeetCode slug, see TopicTag) and, when the source knows it, when it was solved.
type ExternalSolve struct {
	TopicTag string
	SolvedAt *time.Time
}

// importRevisionWindow: an imported solve this recent enters the default revision schedule from its
// real date. Older or undated ones are marked "no revision needed", so linking an account with
// hundreds of solves never floods the revision queue with overdue problems; the user switches
// revision on per problem from the revision panel.
const importRevisionWindow = 7 * 24 * time.Hour

// MarkSolved marks each topic done for userID inside tx, but only where the user has no progress or
// it is still "todo": an import never downgrades, re-dates or resets progress the user made here.
// Returns how many topics it newly marked.
func MarkSolved(ctx context.Context, tx pgx.Tx, userID string, solves []ExternalSolve, now time.Time) (int, error) {
	seen := make(map[string]bool, len(solves))
	var tags []string
	var solvedAt, due []*time.Time
	var noRevision []bool
	for _, s := range solves {
		if seen[s.TopicTag] {
			continue // ON CONFLICT cannot touch the same row twice in one statement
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
		`INSERT INTO user_problem_progress (user_id, topic_tag, status, solved_at, no_revision)
		 SELECT $1, t.tag, 'done', t.solved_at, t.no_revision
		   FROM unnest($2::text[], $3::timestamptz[], $4::bool[]) AS t(tag, solved_at, no_revision)
		 ON CONFLICT (user_id, topic_tag) DO UPDATE SET
		   status = 'done', solved_at = EXCLUDED.solved_at, no_revision = EXCLUDED.no_revision
		 WHERE user_problem_progress.status = 'todo'
		 RETURNING topic_tag`,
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
