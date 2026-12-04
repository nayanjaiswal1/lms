package workspace

import (
	"context"
	"fmt"
	"time"
)

type reminderQuestion struct {
	ID        string
	ProjectID string
	OrgID     string
	AskedBy   *string
	CreatedAt time.Time
}

func (r *Repo) ListUnansweredQuestionsOlderThan(ctx context.Context, cutoff time.Time) ([]reminderQuestion, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT q.id, q.project_id, p.org_id, q.asked_by, q.created_at
		   FROM requirement_questions q JOIN workspace_projects p ON p.id = q.project_id
		  WHERE q.answered_at IS NULL AND q.created_at < $1`,
		cutoff)
	if err != nil {
		return nil, fmt.Errorf("workspace: list unanswered questions: %w", err)
	}
	defer rows.Close()
	out := []reminderQuestion{}
	for rows.Next() {
		var q reminderQuestion
		if err := rows.Scan(&q.ID, &q.ProjectID, &q.OrgID, &q.AskedBy, &q.CreatedAt); err != nil {
			return nil, fmt.Errorf("workspace: scan unanswered question: %w", err)
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

type reminderDoc struct {
	ItemID    string
	Key       string
	ProjectID string
	OrgID     string
	IdleSince time.Time
}

func (r *Repo) ListStaleInReviewDocs(ctx context.Context, cutoff time.Time) ([]reminderDoc, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT w.id, w.key_num, p.key_prefix, w.project_id, p.org_id, idle.idle_since
		   FROM work_items w
		   JOIN workspace_projects p ON p.id = w.project_id
		   CROSS JOIN LATERAL (
		     SELECT COALESCE(MAX(e.created_at), w.updated_at) AS idle_since
		       FROM work_item_events e WHERE e.item_id = w.id AND e.kind IN ('doc','review')
		   ) idle
		  WHERE w.type = 'feature' AND w.doc_status = 'in_review' AND w.archived_at IS NULL
		    AND idle.idle_since < $1`,
		cutoff)
	if err != nil {
		return nil, fmt.Errorf("workspace: list stale in-review docs: %w", err)
	}
	defer rows.Close()
	out := []reminderDoc{}
	for rows.Next() {
		var d reminderDoc
		var keyNum int
		var keyPrefix string
		if err := rows.Scan(&d.ItemID, &keyNum, &keyPrefix, &d.ProjectID, &d.OrgID, &d.IdleSince); err != nil {
			return nil, fmt.Errorf("workspace: scan stale in-review doc: %w", err)
		}
		d.Key = fmt.Sprintf("%s-%d", keyPrefix, keyNum)
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *Repo) GetProjectOwnerUserID(ctx context.Context, db DBTX, projectID string) (string, error) {
	var id string
	err := db.QueryRow(ctx,
		`SELECT user_id FROM project_members WHERE project_id = $1 AND status = 'active' AND role = 'owner' LIMIT 1`,
		projectID,
	).Scan(&id)
	if err != nil {
		return "", nil
	}
	return id, nil
}
