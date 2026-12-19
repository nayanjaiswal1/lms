package paths

import (
	"errors"

	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

const maxDueRevisions = 50

type DueRevision struct {
	TopicTag   string    `json:"topic_tag"`
	Title      string    `json:"title"`
	PathID     string    `json:"path_id"`
	PathTitle  string    `json:"path_title"`
	RevisionAt time.Time `json:"revision_at"`
}

func (r *Repo) DueRevisions(ctx context.Context, userID string, pathID *string, now time.Time) ([]DueRevision, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT DISTINCT ON (due.due_at, ut.topic_key, p.id)
		        ut.topic_key, si.title, p.id::text, p.name, due.due_at
		   FROM user_topics ut
		   JOIN srs_items due ON due.user_id = ut.user_id AND due.subject_type = 'problem' AND due.subject_id = ut.topic_key
		   JOIN path_items si ON si.topic_key = ut.topic_key
		   JOIN paths p ON p.id = si.path_id AND p.deleted_at IS NULL
		   JOIN user_paths up ON up.path_id = p.id AND up.user_id = ut.user_id
		  WHERE ut.user_id = $1 AND due.due_at <= $2 AND `+solvedSQL+`
		    AND NOT ut.no_revision AND ($3::uuid IS NULL OR p.id = $3::uuid)
		  ORDER BY due.due_at, ut.topic_key, p.id
		  LIMIT $4`, userID, now, pathID, maxDueRevisions)
	if err != nil {
		return nil, fmt.Errorf("paths: due revisions: %w", err)
	}
	defer rows.Close()
	out := []DueRevision{}
	for rows.Next() {
		var d DueRevision
		if err := rows.Scan(&d.TopicTag, &d.Title, &d.PathID, &d.PathTitle, &d.RevisionAt); err != nil {
			return nil, fmt.Errorf("paths: scan due revision: %w", err)
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *Repo) TodayPlan(ctx context.Context, orgID, userID string, now time.Time) ([]DayPlan, error) {
	return TodayAndOverdue(ctx, r.pool, orgID, userID, now)
}

func (r *Repo) TrackedPathTitle(ctx context.Context, userID, pathID string) (string, error) {
	var title string
	err := r.pool.QueryRow(ctx,
		`SELECT p.name FROM user_paths up JOIN paths p ON p.id = up.path_id AND p.deleted_at IS NULL
		  WHERE up.user_id = $1 AND up.path_id = $2::uuid`, userID, pathID).Scan(&title)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("paths: tracked path title: %w", err)
	}
	return title, nil
}
