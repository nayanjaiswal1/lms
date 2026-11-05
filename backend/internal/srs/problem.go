package srs

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

// Problem revisions share the srs_items / completions tables with cards: one
// srs_items row (subject_type 'problem', subject_id = topic tag) holds the next
// due date, and one completions row per revision (seq = revision number).

// Execer is the part of pgxpool.Pool / pgx.Tx the problem helpers need.
type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Scalar subqueries over a user_problem_progress row aliased "upp".
const (
	// ProblemDueSQL is the next revision date, NULL when none is scheduled.
	ProblemDueSQL = `(SELECT i.due_at FROM srs_items i
	   WHERE i.user_id = upp.user_id AND i.subject_type = 'problem' AND i.subject_id = upp.topic_tag)`
	// ProblemReviewCountSQL is the number of revisions done.
	ProblemReviewCountSQL = `(SELECT count(*)::int FROM completions c
	   WHERE c.user_id = upp.user_id AND c.subject_type = 'problem' AND c.subject_id = upp.topic_tag)`
	// ProblemReviewsSQL is the dated revisions in order, never NULL.
	ProblemReviewsSQL = `COALESCE((SELECT array_agg(c.completed_at ORDER BY c.seq) FROM completions c
	   WHERE c.user_id = upp.user_id AND c.subject_type = 'problem' AND c.subject_id = upp.topic_tag), '{}')`
)

// SetProblemDue schedules the next revision of a problem; nil clears it.
func SetProblemDue(ctx context.Context, db Execer, userID, topicTag string, due *time.Time) error {
	if due == nil {
		if _, err := db.Exec(ctx,
			`DELETE FROM srs_items WHERE user_id = $1 AND subject_type = 'problem' AND subject_id = $2`,
			userID, topicTag); err != nil {
			return fmt.Errorf("srs: clear problem due: %w", err)
		}
		return nil
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO srs_items (user_id, subject_type, subject_id, source_type, due_at)
		 VALUES ($1, 'problem', $2, 'problem', $3)
		 ON CONFLICT (user_id, subject_id) WHERE subject_type = 'problem' DO UPDATE SET due_at = EXCLUDED.due_at`,
		userID, topicTag, *due); err != nil {
		return fmt.Errorf("srs: set problem due: %w", err)
	}
	return nil
}

// SetProblemDues schedules the next revision of many problems at once; dues[i]
// belongs to topicTags[i] and nil entries are skipped.
func SetProblemDues(ctx context.Context, db Execer, userID string, topicTags []string, dues []*time.Time) error {
	if _, err := db.Exec(ctx,
		`INSERT INTO srs_items (user_id, subject_type, subject_id, source_type, due_at)
		 SELECT $1, 'problem', t.tag, 'problem', t.due
		   FROM unnest($2::text[], $3::timestamptz[]) AS t(tag, due)
		  WHERE t.due IS NOT NULL
		 ON CONFLICT (user_id, subject_id) WHERE subject_type = 'problem' DO UPDATE SET due_at = EXCLUDED.due_at`,
		userID, topicTags, dues); err != nil {
		return fmt.Errorf("srs: set problem dues: %w", err)
	}
	return nil
}

// AddProblemReview records revision number seq, done at at.
func AddProblemReview(ctx context.Context, db Execer, userID, topicTag string, seq int, at time.Time) error {
	if _, err := db.Exec(ctx,
		`INSERT INTO completions (user_id, subject_type, subject_id, occurred_on, seq, completed_at)
		 VALUES ($1, 'problem', $2, $3::timestamptz::date, $4, $3)`,
		userID, topicTag, at, seq); err != nil {
		return fmt.Errorf("srs: add problem review: %w", err)
	}
	return nil
}

// SetProblemReviewDate re-dates revision number seq.
func SetProblemReviewDate(ctx context.Context, db Execer, userID, topicTag string, seq int, at time.Time) error {
	if _, err := db.Exec(ctx,
		`UPDATE completions SET completed_at = $4, occurred_on = $4::timestamptz::date
		  WHERE user_id = $1 AND subject_type = 'problem' AND subject_id = $2 AND seq = $3`,
		userID, topicTag, seq, at); err != nil {
		return fmt.Errorf("srs: set problem review date: %w", err)
	}
	return nil
}

// DeleteProblemReview removes revision number seq.
func DeleteProblemReview(ctx context.Context, db Execer, userID, topicTag string, seq int) error {
	if _, err := db.Exec(ctx,
		`DELETE FROM completions WHERE user_id = $1 AND subject_type = 'problem' AND subject_id = $2 AND seq = $3`,
		userID, topicTag, seq); err != nil {
		return fmt.Errorf("srs: delete problem review: %w", err)
	}
	return nil
}

// ClearProblems removes every revision and the due date of the given topic tags.
func ClearProblems(ctx context.Context, db Execer, userID string, topicTags []string) error {
	if len(topicTags) == 0 {
		return nil
	}
	if _, err := db.Exec(ctx,
		`DELETE FROM completions WHERE user_id = $1 AND subject_type = 'problem' AND subject_id = ANY($2)`,
		userID, topicTags); err != nil {
		return fmt.Errorf("srs: clear problem reviews: %w", err)
	}
	if _, err := db.Exec(ctx,
		`DELETE FROM srs_items WHERE user_id = $1 AND subject_type = 'problem' AND subject_id = ANY($2)`,
		userID, topicTags); err != nil {
		return fmt.Errorf("srs: clear problem due: %w", err)
	}
	return nil
}

// DeleteTopics removes the revisions and due dates every user holds on the given
// topic tags, for when the topic itself is deleted.
func DeleteTopics(ctx context.Context, db Execer, topicTags []string) error {
	if len(topicTags) == 0 {
		return nil
	}
	if _, err := db.Exec(ctx,
		`DELETE FROM completions WHERE subject_type = 'problem' AND subject_id = ANY($1)`, topicTags); err != nil {
		return fmt.Errorf("srs: delete topic reviews: %w", err)
	}
	if _, err := db.Exec(ctx,
		`DELETE FROM srs_items WHERE subject_type = 'problem' AND subject_id = ANY($1)`, topicTags); err != nil {
		return fmt.Errorf("srs: delete topic dues: %w", err)
	}
	return nil
}
