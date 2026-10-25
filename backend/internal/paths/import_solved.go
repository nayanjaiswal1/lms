package paths

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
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
	tag, err := tx.Exec(ctx,
		`INSERT INTO user_problem_progress (user_id, topic_tag, status, solved_at, revision_at, review_count, no_revision)
		 SELECT $1, t.tag, 'done', t.solved_at, t.due, 0, t.no_revision
		   FROM unnest($2::text[], $3::timestamptz[], $4::timestamptz[], $5::bool[]) AS t(tag, solved_at, due, no_revision)
		 ON CONFLICT (user_id, topic_tag) DO UPDATE SET
		   status = 'done', solved_at = EXCLUDED.solved_at, revision_at = EXCLUDED.revision_at,
		   review_count = 0, no_revision = EXCLUDED.no_revision
		 WHERE user_problem_progress.status = 'todo'`,
		userID, tags, solvedAt, due, noRevision)
	if err != nil {
		return 0, fmt.Errorf("paths: mark solved: %w", err)
	}
	return int(tag.RowsAffected()), nil
}
