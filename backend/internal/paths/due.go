package paths

import (
	"errors"

	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// maxDueRevisions bounds a due-revision list; the rest surface once these are done.
const maxDueRevisions = 50

// DueRevision is a path item whose spaced revision date has arrived.
type DueRevision struct {
	TopicTag   string    `json:"topic_tag"`
	Title      string    `json:"title"`
	PathID     string    `json:"path_id"`
	PathTitle  string    `json:"path_title"`
	RevisionAt time.Time `json:"revision_at"`
}

// DueRevisions lists the caller's path items due for revision at now, oldest first, from paths the caller
// tracks; pathID narrows to one path. Items opted out of revision are skipped.
func (r *Repo) DueRevisions(ctx context.Context, userID string, pathID *string, now time.Time) ([]DueRevision, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT DISTINCT ON (due.due_at, upp.topic_tag, p.id)
		        upp.topic_tag, si.title, p.id::text, p.name, due.due_at
		   FROM user_problem_progress upp
		   JOIN srs_items due ON due.user_id = upp.user_id AND due.subject_type = 'problem' AND due.subject_id = upp.topic_tag
		   JOIN path_items si ON si.topic_tag = upp.topic_tag
		   JOIN paths p ON p.id = si.path_id AND p.deleted_at IS NULL
		   JOIN user_paths up ON up.path_id = p.id AND up.user_id = upp.user_id
		   JOIN path_item_acks pia ON pia.path_id = p.id AND pia.topic_tag = upp.topic_tag AND pia.user_id = upp.user_id
		  WHERE upp.user_id = $1 AND due.due_at <= $2
		    AND NOT upp.no_revision AND ($3::uuid IS NULL OR p.id = $3::uuid)
		  ORDER BY due.due_at, upp.topic_tag, p.id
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

// TodayPlan is TodayAndOverdue over the repo's pool.
func (r *Repo) TodayPlan(ctx context.Context, orgID, userID string, now time.Time) ([]DayPlan, error) {
	return TodayAndOverdue(ctx, r.pool, orgID, userID, now)
}

// TrackedPathTitle returns the title of a live path userID tracks, or ErrNotFound.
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
