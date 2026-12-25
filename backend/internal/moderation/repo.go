package moderation

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("moderation: not found")

	ErrContentNotFound = errors.New("moderation: content not found")
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

const reportColumns = `id, org_id, reporter_id, content_type, content_id, reason, description,
	status, resolved_by, resolution_note, created_at, updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanReport(row rowScanner) (Report, error) {
	var rp Report
	err := row.Scan(&rp.ID, &rp.OrgID, &rp.ReporterID, &rp.ContentType, &rp.ContentID, &rp.Reason,
		&rp.Description, &rp.Status, &rp.ResolvedBy, &rp.ResolutionNote, &rp.CreatedAt, &rp.UpdatedAt)
	return rp, err
}

var contentOrgQueries = map[string]string{
	ContentWikiPage: `SELECT ws.org_id FROM wiki_pages wp
	                    JOIN wiki_spaces ws ON ws.id = wp.space_id
	                   WHERE wp.id = $1 AND wp.deleted_at IS NULL`,
	ContentCourseModule: `SELECT c.org_id FROM course_modules cm
	                        JOIN courses c ON c.id = cm.course_id
	                       WHERE cm.id = $1 AND cm.deleted_at IS NULL`,

	ContentGroupMessage: `SELECT g.org_id FROM group_messages m JOIN groups g ON g.id = m.group_id
	                       WHERE m.id = $1 AND m.deleted_at IS NULL`,
	ContentThread: `SELECT org_id FROM discussion_threads WHERE id = $1 AND deleted_at IS NULL`,
	ContentReply: `SELECT t.org_id FROM discussion_replies r JOIN discussion_threads t ON t.id = r.thread_id
	                WHERE r.id = $1 AND r.deleted_at IS NULL`,

	"mentor": `SELECT DISTINCT c.org_id FROM conversations c
	           WHERE c.assigned_to = $1 AND c.kind IN ('mentorship','direct')
	           LIMIT 1`,

	"user": `SELECT org_id FROM org_members WHERE user_id = $1 LIMIT 1`,
}

func (r *Repo) ContentOrgID(ctx context.Context, contentType, contentID string) (string, error) {
	query, ok := contentOrgQueries[contentType]
	if !ok {
		return "", ErrContentNotFound
	}
	var orgID string
	err := r.pool.QueryRow(ctx, query, contentID).Scan(&orgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrContentNotFound
		}
		return "", fmt.Errorf("moderation: content org lookup: %w", err)
	}
	return orgID, nil
}

var softDeleteQueries = map[string]string{
	ContentWikiPage:     `UPDATE wiki_pages SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL`,
	ContentCourseModule: `UPDATE course_modules SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL`,
	ContentGroupMessage: `UPDATE group_messages SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL`,
	ContentThread:       `UPDATE discussion_threads SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL`,
	ContentReply:        `UPDATE discussion_replies SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL`,
}

func (r *Repo) TakeDownContent(ctx context.Context, contentType, contentID string) error {
	query, ok := softDeleteQueries[contentType]
	if !ok {
		return ErrContentNotFound
	}
	if _, err := r.pool.Exec(ctx, query, contentID); err != nil {
		return fmt.Errorf("moderation: take down content: %w", err)
	}
	return nil
}

func (r *Repo) CreateReport(ctx context.Context, rp Report) (Report, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO content_reports (org_id, reporter_id, content_type, content_id, reason, description, status)
		 VALUES ($1,$2,$3,$4,$5,$6,'pending')
		 RETURNING `+reportColumns,
		rp.OrgID, rp.ReporterID, rp.ContentType, rp.ContentID, rp.Reason, rp.Description,
	)
	created, err := scanReport(row)
	if err != nil {
		return Report{}, fmt.Errorf("moderation: create report: %w", err)
	}
	return created, nil
}

func (r *Repo) GetReport(ctx context.Context, orgID, reportID string) (Report, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+reportColumns+` FROM content_reports WHERE id = $1 AND org_id = $2`, reportID, orgID)
	rp, err := scanReport(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Report{}, ErrNotFound
		}
		return Report{}, fmt.Errorf("moderation: get report: %w", err)
	}
	return rp, nil
}

const maxReportsListLimit = 200

func (r *Repo) ListReports(ctx context.Context, orgID string, status, contentType *string) ([]Report, error) {
	args := []any{orgID}
	where := "WHERE org_id = $1"
	n := 2
	if status != nil && *status != "" {
		where += fmt.Sprintf(" AND status = $%d", n)
		args = append(args, *status)
		n++
	}
	if contentType != nil && *contentType != "" {
		where += fmt.Sprintf(" AND content_type = $%d", n)
		args = append(args, *contentType)
		n++
	}
	args = append(args, maxReportsListLimit)
	rows, err := r.pool.Query(ctx, `SELECT `+reportColumns+` FROM content_reports `+where+fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d", n), args...)
	if err != nil {
		return nil, fmt.Errorf("moderation: list reports: %w", err)
	}
	defer rows.Close()
	out := []Report{}
	for rows.Next() {
		rp, err := scanReport(rows)
		if err != nil {
			return nil, fmt.Errorf("moderation: scan report: %w", err)
		}
		out = append(out, rp)
	}
	return out, rows.Err()
}

func (r *Repo) StatusCounts(ctx context.Context, orgID string) (map[string]int, error) {
	rows, err := r.pool.Query(ctx, `SELECT status, count(*)::int FROM content_reports WHERE org_id = $1 GROUP BY status`, orgID)
	if err != nil {
		return nil, fmt.Errorf("moderation: report counts: %w", err)
	}
	defer rows.Close()
	out := make(map[string]int, len(validStatuses))
	for s := range validStatuses {
		out[s] = 0
	}
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return nil, fmt.Errorf("moderation: scan report count: %w", err)
		}
		out[status] = n
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("moderation: report counts: %w", err)
	}
	return out, nil
}

func (r *Repo) Resolve(ctx context.Context, orgID, reportID, status, resolvedBy string, note *string) (Report, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE content_reports
		 SET status = $1, resolved_by = $2, resolution_note = $3, updated_at = now()
		 WHERE id = $4 AND org_id = $5
		 RETURNING `+reportColumns,
		status, resolvedBy, note, reportID, orgID)
	rp, err := scanReport(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Report{}, ErrNotFound
		}
		return Report{}, fmt.Errorf("moderation: resolve report: %w", err)
	}
	return rp, nil
}
