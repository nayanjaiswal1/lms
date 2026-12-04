package srs

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

const (
	ProblemDueSQL = `(SELECT i.due_at FROM srs_items i
	   WHERE i.user_id = upp.user_id AND i.subject_type = 'problem' AND i.subject_id = upp.topic_tag)`

	ProblemReviewCountSQL = `(SELECT count(*)::int FROM completions c
	   WHERE c.user_id = upp.user_id AND c.subject_type = 'problem' AND c.subject_id = upp.topic_tag)`

	ProblemReviewsSQL = `COALESCE((SELECT array_agg(c.completed_at ORDER BY c.seq) FROM completions c
	   WHERE c.user_id = upp.user_id AND c.subject_type = 'problem' AND c.subject_id = upp.topic_tag), '{}')`
)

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

func AddProblemReview(ctx context.Context, db Execer, userID, topicTag string, seq int, at time.Time) error {
	if _, err := db.Exec(ctx,
		`INSERT INTO completions (user_id, subject_type, subject_id, occurred_on, seq, completed_at)
		 VALUES ($1, 'problem', $2, $3::timestamptz::date, $4, $3)`,
		userID, topicTag, at, seq); err != nil {
		return fmt.Errorf("srs: add problem review: %w", err)
	}
	return nil
}

func SetProblemReviewDate(ctx context.Context, db Execer, userID, topicTag string, seq int, at time.Time) error {
	if _, err := db.Exec(ctx,
		`UPDATE completions SET completed_at = $4, occurred_on = $4::timestamptz::date
		  WHERE user_id = $1 AND subject_type = 'problem' AND subject_id = $2 AND seq = $3`,
		userID, topicTag, seq, at); err != nil {
		return fmt.Errorf("srs: set problem review date: %w", err)
	}
	return nil
}

func DeleteProblemReview(ctx context.Context, db Execer, userID, topicTag string, seq int) error {
	if _, err := db.Exec(ctx,
		`DELETE FROM completions WHERE user_id = $1 AND subject_type = 'problem' AND subject_id = $2 AND seq = $3`,
		userID, topicTag, seq); err != nil {
		return fmt.Errorf("srs: delete problem review: %w", err)
	}
	return nil
}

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
