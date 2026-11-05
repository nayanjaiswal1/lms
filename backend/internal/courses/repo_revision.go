package courses

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// RevisionContent is the author-written revision document of a course.
type RevisionContent struct {
	Content   json.RawMessage `json:"content"`
	UpdatedAt string          `json:"updated_at"`
}

// GetRevisionContent returns the course's revision document, or ErrNotFound when none is written yet.
func (r *Repo) GetRevisionContent(ctx context.Context, orgID, courseID string) (RevisionContent, error) {
	var rc RevisionContent
	err := r.pool.QueryRow(ctx,
		`SELECT content, to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		 FROM course_revision_content WHERE course_id = $1 AND org_id = $2`, courseID, orgID,
	).Scan(&rc.Content, &rc.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return RevisionContent{}, ErrNotFound
	}
	if err != nil {
		return RevisionContent{}, fmt.Errorf("courses: get revision content: %w", err)
	}
	return rc, nil
}

// PutRevisionContent replaces the course's revision document. ErrNotFound when the course is not in the org.
func (r *Repo) PutRevisionContent(ctx context.Context, orgID, courseID, userID string, content json.RawMessage) (RevisionContent, error) {
	var rc RevisionContent
	err := r.pool.QueryRow(ctx,
		`INSERT INTO course_revision_content (course_id, org_id, content, updated_by)
		 SELECT c.id, c.org_id, $3, $4 FROM courses c WHERE c.id = $1 AND c.org_id = $2
		 ON CONFLICT (course_id) DO UPDATE SET content = EXCLUDED.content, updated_by = EXCLUDED.updated_by, updated_at = now()
		 RETURNING content, to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')`,
		courseID, orgID, content, userID,
	).Scan(&rc.Content, &rc.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return RevisionContent{}, ErrNotFound
	}
	if err != nil {
		return RevisionContent{}, fmt.Errorf("courses: put revision content: %w", err)
	}
	return rc, nil
}
